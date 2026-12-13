// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 alibaba/open-code-review Contributors

package llm

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/alibaba/open-code-review/internal/llm/pibridge"
)

func TestResolveSavedModelEffortPerProviderAndModel(t *testing.T) {
	clearLLMEnv(t)
	path := piConfigFile(t, `{
		"provider":"openai",
		"providers":{"openai":{"api_key":"k","model":"same-model"}},
		"model_efforts":{
			"openai":{"same-model":"high"},
			"pi:openai":{"same-model":"low"}
		}
	}`)

	ep, err := ResolveEndpoint(path)
	if err != nil {
		t.Fatalf("ResolveEndpoint: %v", err)
	}
	if ep.ModelEffort != "high" {
		t.Errorf("openai effort = %q, want high", ep.ModelEffort)
	}

	ep, err = ResolveEndpointWithOptions(path, ResolveOptions{Provider: "pi:openai", Model: "same-model"})
	if err != nil {
		t.Fatalf("resolve Pi: %v", err)
	}
	if ep.Provider != "pi:openai" || ep.ModelEffort != "low" {
		t.Errorf("pi endpoint = %+v, want its own saved low", ep)
	}
}

func TestResolveModelEffortOverrideAndDefault(t *testing.T) {
	clearLLMEnv(t)
	path := piConfigFile(t, `{
		"provider":"openai",
		"providers":{"openai":{"api_key":"k","model":"m"}},
		"model_efforts":{"openai":{"m":"high"}}
	}`)

	ep, err := ResolveEndpointWithOptions(path, ResolveOptions{ModelEffort: "MAX"})
	if err != nil {
		t.Fatalf("resolve override: %v", err)
	}
	if ep.ModelEffort != "max" {
		t.Errorf("override effort = %q, want max", ep.ModelEffort)
	}

	ep, err = ResolveEndpointWithOptions(path, ResolveOptions{ModelEffort: "default"})
	if err != nil {
		t.Fatalf("resolve default: %v", err)
	}
	if ep.ModelEffort != "" {
		t.Errorf("explicit default kept saved effort %q", ep.ModelEffort)
	}
}

func TestResolveModelEffortRejectsInvalidSavedValue(t *testing.T) {
	clearLLMEnv(t)
	path := piConfigFile(t, `{
		"provider":"openai",
		"providers":{"openai":{"api_key":"k","model":"m"}},
		"model_efforts":{"openai":{"m":"turbo"}}
	}`)
	_, err := ResolveEndpoint(path)
	if err == nil || !strings.Contains(err.Error(), "invalid model effort") {
		t.Fatalf("error = %v, want an invalid effort error", err)
	}
}

func TestResolveSavedModelEffortUsesNormalizedNativeKey(t *testing.T) {
	clearLLMEnv(t)
	path := piConfigFile(t, `{
		"provider":"openai",
		"providers":{"openai":{"api_key":"k","model":"m[1m]"}},
		"model_efforts":{"openai":{"m":"high"}}
	}`)
	ep, err := ResolveEndpoint(path)
	if err != nil {
		t.Fatalf("ResolveEndpoint: %v", err)
	}
	if ep.ModelEffort != "high" {
		t.Errorf("effort = %q, want the saved high under the normalized key", ep.ModelEffort)
	}
	if ep.Model != "m" {
		t.Errorf("wire model = %q, want the suffix stripped", ep.Model)
	}

	path = piConfigFile(t, `{
		"provider":"pi:openai",
		"model":"m[1m]",
		"model_efforts":{"pi:openai":{"m[1m]":"low"}}
	}`)
	ep, err = ResolveEndpoint(path)
	if err != nil {
		t.Fatalf("resolve Pi: %v", err)
	}
	if ep.ModelEffort != "low" {
		t.Errorf("opaque Pi model effort = %q, want low", ep.ModelEffort)
	}
}

func TestResolveModelEffortIgnoresOtherModels(t *testing.T) {
	clearLLMEnv(t)
	path := piConfigFile(t, `{
		"provider":"openai",
		"providers":{"openai":{"api_key":"k","model":"m"}},
		"model_efforts":{"openai":{"other":"turbo"}}
	}`)
	ep, err := ResolveEndpoint(path)
	if err != nil {
		t.Fatalf("ResolveEndpoint: %v", err)
	}
	if ep.ModelEffort != "" {
		t.Errorf("effort = %q, want empty", ep.ModelEffort)
	}
}

func TestResolveModelEffortRejectsProtocolLevel(t *testing.T) {
	clearLLMEnv(t)
	path := piConfigFile(t, `{
		"provider":"anthropic",
		"providers":{"anthropic":{"api_key":"k","model":"claude-test"}},
		"model_efforts":{"anthropic":{"claude-test":"minimal"}}
	}`)
	_, err := ResolveEndpoint(path)
	if err == nil || !strings.Contains(err.Error(), "not supported by the anthropic protocol") {
		t.Fatalf("error = %v, want a protocol-level rejection", err)
	}
}

func TestResolveModelEffortUsesTheFinalModelID(t *testing.T) {
	clearLLMEnv(t)
	// Native model ids lose a terminal "[1m]"; Pi ids keep it.
	path := piConfigFile(t, `{
		"provider":"openai",
		"providers":{"openai":{"api_key":"k","model":"gpt-5.4[1m]"}},
		"model_efforts":{"openai":{"gpt-5.4":"high"}}
	}`)
	ep, err := ResolveEndpoint(path)
	if err != nil {
		t.Fatalf("ResolveEndpoint: %v", err)
	}
	if ep.Model != "gpt-5.4" || ep.ModelEffort != "high" {
		t.Errorf("endpoint = %+v, want the stripped model with its saved effort", ep)
	}

	path = piConfigFile(t, `{
		"provider":"pi:openai",
		"model":"gpt-5.4[1m]",
		"model_efforts":{"pi:openai":{"gpt-5.4":"high"}}
	}`)
	ep, err = ResolveEndpoint(path)
	if err != nil {
		t.Fatalf("ResolveEndpoint Pi: %v", err)
	}
	if ep.Model != "gpt-5.4[1m]" || ep.ModelEffort != "" {
		t.Errorf("pi endpoint = %+v, want the opaque id without a mismatched effort", ep)
	}

	path = piConfigFile(t, `{
		"provider":"pi:openai",
		"model":"gpt-5.4[1m]",
		"model_efforts":{"pi:openai":{"gpt-5.4[1m]":"low"}}
	}`)
	ep, err = ResolveEndpoint(path)
	if err != nil {
		t.Fatalf("ResolveEndpoint Pi: %v", err)
	}
	if ep.ModelEffort != "low" {
		t.Errorf("pi effort = %q, want low", ep.ModelEffort)
	}
}

func TestResolveModelEffortIgnoresLegacyLlmConfig(t *testing.T) {
	clearLLMEnv(t)
	path := piConfigFile(t, `{
		"llm":{"url":"https://example.com/v1","auth_token":"k","model":"m"},
		"model_efforts":{"openai":{"m":"high"}}
	}`)
	ep, err := ResolveEndpoint(path)
	if err != nil {
		t.Fatalf("ResolveEndpoint: %v", err)
	}
	if ep.Provider != "" || ep.ModelEffort != "" {
		t.Errorf("legacy endpoint = %+v, want no provider-scoped effort", ep)
	}
}

func TestResolveModelEffortValidatesBeforeCredentialCommands(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("uses a POSIX shell command")
	}
	clearLLMEnv(t)
	marker := filepath.Join(t.TempDir(), "ran")
	path := piConfigFile(t, `{
		"provider":"openai",
		"providers":{"openai":{"api_key_cmd":"touch `+marker+`","model":"m"}}
	}`)
	_, err := ResolveEndpointWithOptions(path, ResolveOptions{ModelEffort: "bogus"})
	if err == nil || !strings.Contains(err.Error(), "invalid model effort") {
		t.Fatalf("error = %v, want the effort validation error", err)
	}
	if _, statErr := os.Stat(marker); !os.IsNotExist(statErr) {
		t.Error("api_key_cmd ran before the effort value was validated")
	}
}

func TestResolvedModelID(t *testing.T) {
	cases := []struct {
		ep   ResolvedEndpoint
		want string
	}{
		{ResolvedEndpoint{Model: "m[1m]"}, "m"},
		{ResolvedEndpoint{Model: "m[1m]", Protocol: pibridge.Protocol}, "m[1m]"},
		{ResolvedEndpoint{Model: "m[1m]", ChatGPTPlan: true}, "m[1m]"},
	}
	for _, tc := range cases {
		if got := resolvedModelID(tc.ep); got != tc.want {
			t.Errorf("resolvedModelID(%+v) = %q, want %q", tc.ep, got, tc.want)
		}
	}
}
