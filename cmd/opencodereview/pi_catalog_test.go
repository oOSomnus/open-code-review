// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 alibaba/open-code-review Contributors

package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/alibaba/open-code-review/internal/llm/pibridge"
)

const fakePiCatalogJSON = `{"version":1,"catalog":[
 {"provider":{"id":"beta","name":"Beta","apiKey":true},"models":[]},
 {"provider":{"id":"alpha","name":"Alpha","apiKey":true},"models":[
   {"id":"m2","name":"Model 2","thinkingLevels":["low","high"]},
   {"id":"m1","name":"Model 1","thinkingLevels":["medium"]}]}
]}`

const fakePiModelsJSON = `{"version":1,"models":[
 {"id":"m2","name":"Model 2","thinkingLevels":["low","high"]},
 {"id":"m1","name":"Model 1"}
]}`

const fakePiProvidersJSON = `{"version":1,"providers":[{"id":"alpha","name":"Alpha","apiKey":true},{"id":"beta","name":"Beta","apiKey":true}]}`

// installFakePiBridge installs the embedded bridge assets behind fake node and
// npm scripts, so a command test can exercise the real Go protocol without the
// SDK download.
func installFakePiBridge(t *testing.T, catalogJSON string) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("shell-script stand-ins are POSIX only")
	}
	dir := t.TempDir()
	writeResponse := func(name, body string) string {
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
		return path
	}
	providersFile := writeResponse("providers.json", fakePiProvidersJSON)
	modelsFile := writeResponse("models.json", fakePiModelsJSON)
	catalogFile := writeResponse("catalog.json", catalogJSON)

	node := `#!/bin/sh
if [ "$1" = "--version" ]; then echo v22.19.0; exit 0; fi
if [ "$2" = "auth" ]; then exit 0; fi
req=$(cat)
case "$req" in
  *'"op":"providers"'*) cat "` + providersFile + `" ;;
  *'"op":"models"'*)
    case "$req" in
      *'"provider":"missing"'*) printf '%s' '{"version":1,"error":{"code":"unknown_provider","message":""}}' ;;
      *) cat "` + modelsFile + `" ;;
    esac ;;
  *'"op":"catalog"'*) cat "` + catalogFile + `" ;;
  *) printf '%s' '{"version":1,"error":{"code":"invalid_request","message":"unexpected operation"}}' ;;
esac
`
	npm := `#!/bin/sh
mkdir -p node_modules/@earendil-works/pi-coding-agent/dist/bundle
printf '%s' '{"name":"@earendil-works/pi-coding-agent","bin":{"pi":"dist/bundle/cli.js"}}' > node_modules/@earendil-works/pi-coding-agent/package.json
printf '%s' 'console.log("cli")' > node_modules/@earendil-works/pi-coding-agent/dist/bundle/cli.js
`
	for name, body := range map[string]string{"node": node, "npm": npm} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("OCR_HOME", t.TempDir())
	piModelsCmd.SetContext(context.Background())
	t.Cleanup(func() { piModelsCmd.SetContext(nil) })
	if err := pibridge.Install(context.Background(), io.Discard); err != nil {
		t.Fatalf("install fake Pi bridge: %v", err)
	}
}

func withPiModelsJSON(t *testing.T, enabled bool) {
	t.Helper()
	previous := piModelsJSON
	piModelsJSON = enabled
	t.Cleanup(func() { piModelsJSON = previous })
}

func TestPiModelsCLICatalogJSON(t *testing.T) {
	installFakePiBridge(t, fakePiCatalogJSON)
	withPiModelsJSON(t, true)

	out := captureStdout(t, func() {
		if err := piModelsCmd.RunE(piModelsCmd, nil); err != nil {
			t.Fatalf("pi models: %v", err)
		}
	})
	var catalog []pibridge.CatalogEntry
	if err := json.Unmarshal([]byte(out), &catalog); err != nil {
		t.Fatalf("catalog is not JSON: %v\n%s", err, out)
	}
	if len(catalog) != 2 {
		t.Fatalf("catalog entries = %d, want 2", len(catalog))
	}
	if catalog[0].Provider.ID != "alpha" || catalog[1].Provider.ID != "beta" {
		t.Errorf("providers = %q, %q; want alpha, beta", catalog[0].Provider.ID, catalog[1].Provider.ID)
	}
	if len(catalog[0].Models) != 2 || catalog[0].Models[0].ID != "m1" || catalog[0].Models[1].ID != "m2" {
		t.Errorf("alpha models = %+v, want m1 then m2", catalog[0].Models)
	}
	if got := catalog[0].Models[1].ThinkingLevels; len(got) != 2 || got[0] != "low" {
		t.Errorf("thinking levels = %v", got)
	}
	if catalog[1].Models == nil {
		t.Error("an empty provider must still carry an empty models array, not null")
	}
}

func TestPiModelsCLIProviderArgument(t *testing.T) {
	installFakePiBridge(t, fakePiCatalogJSON)
	withPiModelsJSON(t, true)

	for _, arg := range []string{"alpha", "pi:alpha"} {
		out := captureStdout(t, func() {
			if err := piModelsCmd.RunE(piModelsCmd, []string{arg}); err != nil {
				t.Fatalf("pi models %s: %v", arg, err)
			}
		})
		var models []pibridge.Model
		if err := json.Unmarshal([]byte(out), &models); err != nil {
			t.Fatalf("%s: models is not JSON: %v\n%s", arg, err, out)
		}
		if len(models) != 2 || models[0].ID != "m1" || models[1].ID != "m2" {
			t.Errorf("%s: models = %+v, want sorted m1, m2", arg, models)
		}
	}
}

func TestPiModelsCLITextCatalog(t *testing.T) {
	installFakePiBridge(t, strings.Replace(fakePiCatalogJSON, `"models":[]`, `"models":[],"refreshFailed":true`, 1))
	withPiModelsJSON(t, false)

	stdout := captureStdout(t, func() {
		captureStderr(t, func() {
			if err := piModelsCmd.RunE(piModelsCmd, nil); err != nil {
				t.Fatalf("pi models: %v", err)
			}
		})
	})
	for _, want := range []string{"alpha", "Alpha", "m1", "beta", "(no chat models)", "catalog refresh failed", "effort: low, high"} {
		if !strings.Contains(stdout, want) {
			t.Errorf("catalog text missing %q:\n%s", want, stdout)
		}
	}
}

func TestPrintPiCatalogFiltersUnsupportedEffortLevels(t *testing.T) {
	catalog := []pibridge.CatalogEntry{{
		Provider: pibridge.Provider{ID: "alpha", Name: "Alpha"},
		Models:   []pibridge.Model{{ID: "m", Name: "M", ThinkingLevels: []string{"off", "low"}}},
	}}
	var out, errOut bytes.Buffer
	if err := printPiCatalog(&out, &errOut, catalog); err != nil {
		t.Fatalf("printPiCatalog: %v", err)
	}
	if !strings.Contains(out.String(), "effort: low") {
		t.Errorf("supported level missing:\n%s", out.String())
	}
	if strings.Contains(out.String(), "off") {
		t.Errorf("unsupported level advertised:\n%s", out.String())
	}
}

type piCatalogFailingWriter struct{}

func (piCatalogFailingWriter) Write([]byte) (int, error) { return 0, errors.New("write failed") }

func TestPrintPiCatalogReturnsWriteErrors(t *testing.T) {
	catalog := []pibridge.CatalogEntry{{Provider: pibridge.Provider{ID: "empty", Name: "Empty"}}}
	if err := printPiCatalog(piCatalogFailingWriter{}, io.Discard, catalog); err == nil {
		t.Error("empty group write error was discarded")
	}
	if err := printPiCatalog(io.Discard, piCatalogFailingWriter{}, nil); err == nil {
		t.Error("empty catalog diagnostic write error was discarded")
	}
}

func TestPiModelsCLIUnknownProvider(t *testing.T) {
	installFakePiBridge(t, fakePiCatalogJSON)
	err := piModelsCmd.RunE(piModelsCmd, []string{"missing"})
	if err == nil || !strings.Contains(err.Error(), "unknown_provider") {
		t.Fatalf("error = %v, want unknown_provider", err)
	}
}

func TestPiModelsCLIRejectsInvalidProvider(t *testing.T) {
	err := piModelsCmd.RunE(piModelsCmd, []string{"-x"})
	if err == nil || !strings.Contains(err.Error(), "must not start") {
		t.Fatalf("error = %v, want an invalid-id error", err)
	}
}
