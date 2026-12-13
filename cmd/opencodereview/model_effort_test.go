// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 alibaba/open-code-review Contributors

package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func effortTestHome(t *testing.T, body string) string {
	t.Helper()
	home := t.TempDir()
	t.Setenv("OCR_HOME", home)
	path := filepath.Join(home, "config.json")
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func readEffortConfig(t *testing.T, path string) map[string]any {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var cfg map[string]any
	if err := json.Unmarshal(raw, &cfg); err != nil {
		t.Fatalf("decode saved config: %v", err)
	}
	return cfg
}

func TestConfigModelEffortSetGetRemove(t *testing.T) {
	path := effortTestHome(t, `{"provider":"openai","model":"m","future_key":{"enabled":true}}`)

	out := captureStdout(t, func() {
		if err := runConfigModelEffort("pi:openai", "gpt-5.4", "HIGH"); err != nil {
			t.Fatalf("set: %v", err)
		}
	})
	if !strings.Contains(out, "high") {
		t.Errorf("set output = %q, want the normalized level", out)
	}

	cfg := readEffortConfig(t, path)
	efforts, _ := cfg["model_efforts"].(map[string]any)
	models, _ := efforts["pi:openai"].(map[string]any)
	if models["gpt-5.4"] != "high" {
		t.Errorf("saved efforts = %v, want pi:openai/gpt-5.4 = high", cfg["model_efforts"])
	}
	if cfg["provider"] != "openai" || cfg["model"] != "m" {
		t.Errorf("active selection changed: %v", cfg)
	}
	if _, ok := cfg["future_key"]; !ok {
		t.Errorf("unknown config fields were dropped: %v", cfg)
	}

	out = captureStdout(t, func() {
		if err := runConfigModelEffort("pi:openai", "gpt-5.4"); err != nil {
			t.Fatalf("get: %v", err)
		}
	})
	if !strings.Contains(out, "high") {
		t.Errorf("get output = %q, want high", out)
	}

	captureStdout(t, func() {
		if err := runConfigModelEffort("pi:openai", "gpt-5.4", "default"); err != nil {
			t.Fatalf("remove: %v", err)
		}
	})
	cfg = readEffortConfig(t, path)
	if _, ok := cfg["model_efforts"]; ok {
		t.Errorf("empty model_efforts was left behind: %v", cfg["model_efforts"])
	}

	out = captureStdout(t, func() {
		if err := runConfigModelEffort("pi:openai", "gpt-5.4"); err != nil {
			t.Fatalf("get after removal: %v", err)
		}
	})
	if !strings.Contains(out, "default") {
		t.Errorf("get output = %q, want default", out)
	}
}

func TestConfigModelEffortRemovesOnlyOneEntry(t *testing.T) {
	path := effortTestHome(t, `{
		"provider":"openai",
		"model":"m",
		"model_efforts":{
			"pi:openai":{"gpt-5.4":"high","keep":"low"},
			"openai":{"m":"max"}
		}
	}`)

	captureStdout(t, func() {
		if err := runConfigModelEffort("pi:openai", "gpt-5.4", "default"); err != nil {
			t.Fatalf("remove: %v", err)
		}
	})
	cfg := readEffortConfig(t, path)
	efforts := cfg["model_efforts"].(map[string]any)
	pi := efforts["pi:openai"].(map[string]any)
	if _, ok := pi["gpt-5.4"]; ok {
		t.Errorf("removed entry still present: %v", pi)
	}
	if pi["keep"] != "low" || efforts["openai"].(map[string]any)["m"] != "max" {
		t.Errorf("other entries changed: %v", efforts)
	}

	// Removing the last entry of a provider must drop that provider too, while
	// leaving its sibling untouched.
	captureStdout(t, func() {
		if err := runConfigModelEffort("pi:openai", "keep", "default"); err != nil {
			t.Fatalf("remove second entry: %v", err)
		}
	})
	cfg = readEffortConfig(t, path)
	efforts = cfg["model_efforts"].(map[string]any)
	if _, ok := efforts["pi:openai"]; ok {
		t.Errorf("provider map was left empty: %v", efforts)
	}
	if efforts["openai"].(map[string]any)["m"] != "max" {
		t.Errorf("sibling provider changed: %v", efforts)
	}
}

func TestConfigModelEffortRejectsInvalidInput(t *testing.T) {
	effortTestHome(t, `{"provider":"openai","providers":{"openai":{"api_key":"k","model":"m"}}}`)

	cases := []struct {
		name     string
		provider string
		model    string
		level    string
		want     string
	}{
		{"unknown provider", "not-a-provider", "m", "high", "not configured"},
		{"provider whitespace", " openai", "m", "high", "whitespace"},
		{"empty model", "openai", "", "high", "must not be empty"},
		{"model whitespace", "openai", " m", "high", "whitespace"},
		{"model control character", "openai", "m\nx", "high", "control"},
		{"unknown level", "openai", "m", "turbo", "invalid model effort"},
		{"anthropic minimal", "anthropic", "claude-test", "minimal", "not supported"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := runConfigModelEffort(tc.provider, tc.model, tc.level)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("error = %v, want %q", err, tc.want)
			}
		})
	}
}

func TestConfigModelEffortRejectsBuiltinProtocolOverride(t *testing.T) {
	effortTestHome(t, `{
		"provider":"openai",
		"providers":{"openai":{"protocol":"anthropic","api_key":"k","model":"m"}}
	}`)
	err := runConfigModelEffort("openai", "m", "minimal")
	if err == nil || !strings.Contains(err.Error(), "not supported by the anthropic protocol") {
		t.Fatalf("error = %v, want the protocol override rejection", err)
	}
}

func TestConfigModelEffortFollowsBuiltinOverrideOverShadow(t *testing.T) {
	// A same-name custom entry must not shadow the built-in provider's section;
	// resolution reads providers.<name> for a preset.
	effortTestHome(t, `{
		"provider":"openai",
		"providers":{"openai":{"protocol":"openai","api_key":"k","model":"m"}},
		"custom_providers":{"openai":{"url":"https://example.com/v1","protocol":"anthropic","api_key":"k","model":"m"}}
	}`)
	captureStdout(t, func() {
		if err := runConfigModelEffort("openai", "m", "minimal"); err != nil {
			t.Fatalf("built-in override with a shadowing custom entry: %v", err)
		}
	})

	// The override also wins over an Anthropic preset.
	effortTestHome(t, `{
		"provider":"anthropic",
		"providers":{"anthropic":{"protocol":"openai","api_key":"k","model":"m"}}
	}`)
	captureStdout(t, func() {
		if err := runConfigModelEffort("anthropic", "m", "minimal"); err != nil {
			t.Fatalf("openai override on an anthropic provider: %v", err)
		}
	})
}

func TestConfigModelEffortUsesNormalizedNativeKey(t *testing.T) {
	path := effortTestHome(t, `{"provider":"anthropic","providers":{"anthropic":{"api_key":"k","model":"claude-x[1m]"}}}`)

	captureStdout(t, func() {
		if err := runConfigModelEffort("anthropic", "claude-x[1m]", "HIGH"); err != nil {
			t.Fatalf("set: %v", err)
		}
	})
	cfg := readEffortConfig(t, path)
	models := cfg["model_efforts"].(map[string]any)["anthropic"].(map[string]any)
	if models["claude-x"] != "high" {
		t.Errorf("saved keys = %v, want the suffix-free key", models)
	}
	if _, ok := models["claude-x[1m]"]; ok {
		t.Error("suffix-bearing native key was stored")
	}

	out := captureStdout(t, func() {
		if err := runConfigModelEffort("anthropic", "claude-x[1m]"); err != nil {
			t.Fatalf("get: %v", err)
		}
	})
	if !strings.Contains(out, "high") {
		t.Errorf("get output = %q, want high", out)
	}

	captureStdout(t, func() {
		if err := runConfigModelEffort("anthropic", "claude-x[1m]", "default"); err != nil {
			t.Fatalf("remove: %v", err)
		}
	})
	cfg = readEffortConfig(t, path)
	if _, ok := cfg["model_efforts"]; ok {
		t.Errorf("model_efforts survived removal: %v", cfg["model_efforts"])
	}

	if err := runConfigModelEffort("anthropic", "[1m]", "high"); err == nil || !strings.Contains(err.Error(), "context-length suffix") {
		t.Fatalf("suffix-only model error = %v, want a suffix error", err)
	}
}

func TestConfigModelEffortKeepsOpaqueProviderKeys(t *testing.T) {
	path := effortTestHome(t, `{"provider":"chatgpt","model":"gpt-6[1m]"}`)
	captureStdout(t, func() {
		if err := runConfigModelEffort("chatgpt", "gpt-6[1m]", "minimal"); err != nil {
			t.Fatalf("set: %v", err)
		}
	})
	cfg := readEffortConfig(t, path)
	models := cfg["model_efforts"].(map[string]any)["chatgpt"].(map[string]any)
	if models["gpt-6[1m]"] != "minimal" {
		t.Errorf("saved keys = %v, want the opaque id verbatim", models)
	}
}

func TestConfigModelEffortAcceptsCustomProviders(t *testing.T) {
	effortTestHome(t, `{
		"provider":"local",
		"custom_providers":{"local":{"url":"https://example.com/v1","protocol":"openai","api_key":"k","model":"m"}}
	}`)

	captureStdout(t, func() {
		if err := runConfigModelEffort("local", "m", "medium"); err != nil {
			t.Fatalf("custom provider: %v", err)
		}
	})
	out := captureStdout(t, func() {
		if err := runConfigModelEffort("local", "m"); err != nil {
			t.Fatalf("get custom provider: %v", err)
		}
	})
	if !strings.Contains(out, "medium") {
		t.Errorf("output = %q, want medium", out)
	}
}

func TestConfigModelEffortRejectsCorruptSavedValue(t *testing.T) {
	effortTestHome(t, `{
		"provider":"pi:openai",
		"model":"m",
		"model_efforts":{"pi:openai":{"m":"turbo"}}
	}`)
	err := runConfigModelEffort("pi:openai", "m")
	if err == nil || !strings.Contains(err.Error(), "invalid model effort") {
		t.Fatalf("error = %v, want an invalid effort error", err)
	}
}

func TestModelEffortFlagValidation(t *testing.T) {
	if _, err := parseReviewFlags([]string{"--model-effort", "turbo"}); err == nil || !strings.Contains(err.Error(), "--model-effort") {
		t.Fatalf("review error = %v, want --model-effort", err)
	}
	if _, err := parseScanFlags([]string{"--model-effort", "turbo"}); err == nil || !strings.Contains(err.Error(), "--model-effort") {
		t.Fatalf("scan error = %v, want --model-effort", err)
	}

	opts, err := parseReviewFlags([]string{"--model-effort", "DEFAULT"})
	if err != nil {
		t.Fatalf("parse default: %v", err)
	}
	if opts.modelEffort != "DEFAULT" {
		t.Errorf("modelEffort = %q, want the raw accepted value", opts.modelEffort)
	}
}
