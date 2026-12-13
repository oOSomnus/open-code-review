// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 alibaba/open-code-review Contributors

package pibridge

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// bridgeSandbox installs the real bridge next to tiny ESM stand-ins for the two
// Pi packages, so a test can observe exactly what the bridge hands to the
// runtime without downloading the SDK.
func bridgeSandbox(t *testing.T, node string) string {
	t.Helper()
	dir := t.TempDir()
	assets, err := assetContents()
	if err != nil {
		t.Fatalf("read bundled assets: %v", err)
	}
	for name, content := range assets {
		target := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(target, content, 0o644); err != nil {
			t.Fatal(err)
		}
	}

	writeModule := func(module, packageJSON, source string) {
		t.Helper()
		root := filepath.Join(dir, "node_modules", "@earendil-works", module)
		if err := os.MkdirAll(root, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(root, "package.json"), []byte(packageJSON), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(root, "index.js"), []byte(source), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	writeModule("pi-ai", `{"name":"@earendil-works/pi-ai","type":"module","exports":"./index.js"}`, `
export function isContextOverflow() { return false; }
export function getSupportedThinkingLevels(model) {
  return Array.isArray(model.thinkingLevels) ? model.thinkingLevels : [];
}
`)
	writeModule("pi-coding-agent", `{"name":"@earendil-works/pi-coding-agent","type":"module","exports":"./index.js"}`, `
const MODELS = [{
  id: "model-a",
  name: "Model A",
  provider: "fake",
  api: "fake-api",
  maxTokens: 2048,
  contextWindow: 128000,
  thinkingLevels: ["low", "high"],
}];

export class ModelRuntime {
  static async create() { return new ModelRuntime(); }
  getProviders() { return [{ id: "fake", name: "Fake Provider" }]; }
  getProvider(id) { return id === "fake" ? { id: "fake", name: "Fake Provider" } : undefined; }
  getModels(id) { return id === "fake" ? MODELS : []; }
  getModel(id, modelId) { return this.getModels(id).find((model) => model.id === modelId); }
  async refresh() { return { errors: new Map() }; }
  async getAuth() { return { apiKey: "test-key" }; }
  async completeSimple(model, context, options) {
    return {
      role: "assistant",
      content: [{ type: "text", text: "reasoning=" + (options.reasoning ?? "none") }],
      provider: model.provider,
      api: model.api,
      model: model.id,
      usage: { input: 1, output: 2, totalTokens: 3 },
      stopReason: "stop",
      timestamp: 0,
    };
  }
  async settleCredentialWrites() {}
}
`)
	return dir
}

func runBridge(t *testing.T, node, dir string, request Request) Response {
	t.Helper()
	request.Version = ProbeVersion
	payload, err := json.Marshal(request)
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(node, filepath.Join(dir, "bridge.mjs"))
	cmd.Dir = dir
	cmd.Env = bridgeEnv(map[string]string{"PI_OFFLINE": "1"})
	cmd.Stdin = bytes.NewReader(payload)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		t.Fatalf("run bridge: %v\nstderr: %s", err, stderr.String())
	}
	var response Response
	if err := json.Unmarshal(stdout.Bytes(), &response); err != nil {
		t.Fatalf("decode bridge response %q: %v", stdout.String(), err)
	}
	return response
}

func TestBridgeAppliesModelReasoning(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the bridge test uses POSIX file layout assumptions")
	}
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node is not installed")
	}
	dir := bridgeSandbox(t, node)
	base := Request{
		Op:       OpComplete,
		Provider: "fake",
		Model:    "model-a",
		Messages: []Message{{Role: "user", Text: "hi"}},
	}

	base.Reasoning = "high"
	response := runBridge(t, node, dir, base)
	if response.Error != nil {
		t.Fatalf("high reasoning: %v", response.Error)
	}
	if response.Completion == nil || response.Completion.Text != "reasoning=high" {
		t.Fatalf("completion = %+v, want reasoning=high", response.Completion)
	}

	base.Reasoning = "xhigh"
	response = runBridge(t, node, dir, base)
	if response.Error == nil {
		t.Fatalf("unsupported level returned a completion: %+v", response.Completion)
	}
	if response.Error.Code != CodeInvalidRequest || !strings.Contains(response.Error.Message, "does not support reasoning level xhigh") {
		t.Errorf("error = %+v, want invalid_request naming the unsupported level", response.Error)
	}

	base.Reasoning = ""
	response = runBridge(t, node, dir, base)
	if response.Error != nil {
		t.Fatalf("default reasoning: %v", response.Error)
	}
	if response.Completion == nil || response.Completion.Text != "reasoning=none" {
		t.Fatalf("completion = %+v, want no reasoning option", response.Completion)
	}
}
