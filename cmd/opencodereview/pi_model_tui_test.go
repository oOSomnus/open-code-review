// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 alibaba/open-code-review Contributors

package main

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/alibaba/open-code-review/internal/llm/pibridge"
)

func testPiCatalog() []pibridge.CatalogEntry {
	return []pibridge.CatalogEntry{
		{Provider: pibridge.Provider{ID: "beta", Name: "Beta"}, Models: []pibridge.Model{{ID: "b1", Name: "B1"}}},
		{Provider: pibridge.Provider{ID: "alpha", Name: "Alpha"}, Models: []pibridge.Model{
			{ID: "m2", Name: "Model 2"},
			{ID: "m1", Name: "Model 1"},
		}},
	}
}

func updatePicker(t *testing.T, m piModelPicker, msg any) (piModelPicker, bool) {
	t.Helper()
	result, cmd := m.Update(msg)
	next, ok := result.(piModelPicker)
	if !ok {
		t.Fatalf("Update returned %T", result)
	}
	return next, cmd != nil
}

func TestPiModelPickerPreselectsCurrentModel(t *testing.T) {
	m := newPiModelPicker(testPiCatalog(), "pi:alpha", "m1")
	if m.step != piPickerModels {
		t.Fatalf("step = %v, want the model step", m.step)
	}
	if got := m.catalog[m.providerIdx].Provider.ID; got != "alpha" {
		t.Fatalf("provider = %q, want alpha", got)
	}
	if got := m.catalog[m.providerIdx].Models[m.modelIdx].ID; got != "m1" {
		t.Fatalf("model = %q, want m1 (models must be sorted)", got)
	}

	m, _ = updatePicker(t, m, enterKey())
	if !m.confirmed {
		t.Fatal("Enter on the preselected model did not confirm")
	}
	if m.provider != "pi:alpha" || m.model != "m1" {
		t.Errorf("selection = %q/%q, want pi:alpha/m1", m.provider, m.model)
	}
}

func TestPiModelPickerChangesProvider(t *testing.T) {
	m := newPiModelPicker(testPiCatalog(), "", "")
	if m.step != piPickerProviders {
		t.Fatalf("step = %v, want the provider step", m.step)
	}
	m, _ = updatePicker(t, m, enterKey())
	if m.step != piPickerModels {
		t.Fatalf("after provider Enter step = %v", m.step)
	}
	m, _ = updatePicker(t, m, escKey())
	if m.step != piPickerProviders {
		t.Fatalf("Esc from models went to %v, want providers", m.step)
	}
	m, _ = updatePicker(t, m, downKey())
	m, _ = updatePicker(t, m, enterKey())
	m, _ = updatePicker(t, m, enterKey())
	if !m.confirmed {
		t.Fatal("selection was not confirmed")
	}
	if m.provider != "pi:beta" || m.model != "b1" {
		t.Errorf("selection = %q/%q, want pi:beta/b1", m.provider, m.model)
	}
}

func TestPiModelPickerRefusesEmptyProvider(t *testing.T) {
	catalog := []pibridge.CatalogEntry{
		{Provider: pibridge.Provider{ID: "empty", Name: "Empty"}, Models: []pibridge.Model{}},
	}
	m := newPiModelPicker(catalog, "", "")
	m, _ = updatePicker(t, m, enterKey())
	if m.confirmed || m.step != piPickerProviders {
		t.Fatalf("empty provider advanced: step=%v confirmed=%v", m.step, m.confirmed)
	}
	if !strings.Contains(m.message, "no chat models") {
		t.Errorf("message = %q, want an explanation", m.message)
	}
	if !strings.Contains(m.View().Content, "no chat models") {
		t.Error("page does not explain that the provider has no chat models")
	}
}

func TestPiModelPickerCancel(t *testing.T) {
	m := newPiModelPicker(testPiCatalog(), "", "")
	result, cmd := m.Update(escKey())
	final := result.(piModelPicker)
	if !final.cancelled || final.confirmed {
		t.Fatalf("cancel state = %+v", final)
	}
	if cmd == nil {
		t.Error("Esc did not request program exit")
	}
}

func TestPiModelPickerRejectsFilteredProvider(t *testing.T) {
	m := newPiModelPicker(testPiCatalog(), "", "")
	m.filter.SetValue("no-such-provider")
	m.applyFilter()
	m, _ = updatePicker(t, m, enterKey())
	if m.step != piPickerProviders || m.confirmed {
		t.Fatalf("hidden provider opened: step=%v confirmed=%v", m.step, m.confirmed)
	}
}

func TestPiModelPickerCtrlCDuringFilter(t *testing.T) {
	m := newPiModelPicker(testPiCatalog(), "", "")
	m, _ = updatePicker(t, m, tea.KeyPressMsg{Code: '/'})
	if !m.filtering {
		t.Fatal("filter did not start")
	}
	m, _ = updatePicker(t, m, tea.KeyPressMsg{Code: 'z', Text: "z"})
	result, cmd := m.Update(tea.KeyPressMsg{Code: 'c', Mod: tea.ModCtrl})
	final := result.(piModelPicker)
	if !final.cancelled || cmd == nil {
		t.Fatalf("Ctrl+C during filtering did not cancel: %+v", final)
	}
}

func TestPiModelPickerKeepsSelectionVisible(t *testing.T) {
	catalog := []pibridge.CatalogEntry{{Provider: pibridge.Provider{ID: "alpha", Name: "Alpha"}}}
	for i := range 100 {
		catalog[0].Models = append(catalog[0].Models, pibridge.Model{ID: "m" + strconv.Itoa(i)})
	}
	m := newPiModelPicker(catalog, "pi:alpha", "m99")
	m.height = 12
	content := m.View().Content
	if !strings.Contains(content, "m99") {
		t.Errorf("selected model is outside the rendered window:\n%s", content)
	}
	if lines := strings.Count(content, "\n"); lines > 12 {
		t.Errorf("view = %d lines, want at most the terminal height", lines)
	}
}

func TestPiModelPickerEmptyCatalog(t *testing.T) {
	m := newPiModelPicker(nil, "", "")
	m, _ = updatePicker(t, m, enterKey())
	if m.confirmed || m.cancelled {
		t.Fatalf("empty catalog changed state: %+v", m)
	}
	if !strings.Contains(m.View().Content, "ocr pi install") {
		t.Error("empty catalog page does not point at the install command")
	}
}

func TestApplyPiModelSelectionPersistsBothFields(t *testing.T) {
	dir := t.TempDir()
	configPath := filepath.Join(dir, "config.json")
	original := `{"provider":"pi:openai","model":"old","future_key":{"keep":true}}`
	if err := os.WriteFile(configPath, []byte(original), 0o600); err != nil {
		t.Fatal(err)
	}
	cfg, err := loadOrCreateConfig(configPath)
	if err != nil {
		t.Fatal(err)
	}
	if err := applyPiModelSelection(cfg, configPath, "pi:other", "model/with.dot"); err != nil {
		t.Fatalf("applyPiModelSelection: %v", err)
	}

	reloaded, err := loadOrCreateConfig(configPath)
	if err != nil {
		t.Fatal(err)
	}
	if reloaded.Provider != "pi:other" || reloaded.Model != "model/with.dot" {
		t.Errorf("saved provider/model = %q/%q", reloaded.Provider, reloaded.Model)
	}
	if _, ok := reloaded.CustomProviders["pi:other"]; ok {
		t.Error("a Pi provider must not be persisted as a custom provider")
	}
	raw, err := os.ReadFile(configPath)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw), `"future_key"`) {
		t.Errorf("unknown config fields were dropped:\n%s", raw)
	}
}

func TestApplyPiModelSelectionRejectsCustomProviderCollision(t *testing.T) {
	dir := t.TempDir()
	configPath := filepath.Join(dir, "config.json")
	original := `{"provider":"custom","custom_providers":{"pi:openai":{"url":"https://example.com/v1","protocol":"openai","api_key":"secret","model":"keep"}}}`
	if err := os.WriteFile(configPath, []byte(original), 0o600); err != nil {
		t.Fatal(err)
	}
	cfg, err := loadOrCreateConfig(configPath)
	if err != nil {
		t.Fatal(err)
	}
	err = applyPiModelSelection(cfg, configPath, "pi:openai", "gpt-6")
	if err == nil || !strings.Contains(err.Error(), "custom provider") {
		t.Fatalf("error = %v, want the custom-provider collision", err)
	}
	raw, err := os.ReadFile(configPath)
	if err != nil {
		t.Fatal(err)
	}
	if string(raw) != original {
		t.Errorf("config changed on rejection:\n%s", raw)
	}
	if cfg.CustomProviders["pi:openai"].Model != "keep" {
		t.Errorf("custom entry changed in memory: %+v", cfg.CustomProviders["pi:openai"])
	}
}

func TestApplyPiModelSelectionRejectsEmptySelection(t *testing.T) {
	cfg := &Config{}
	if err := applyPiModelSelection(cfg, filepath.Join(t.TempDir(), "config.json"), "pi:openai", ""); err == nil {
		t.Fatal("an empty model was accepted")
	}
}

func TestPiModelPickerUpdateAndViewStates(t *testing.T) {
	m := newPiModelPicker(nil, "", "")
	if m.Init() != nil {
		t.Error("Init returned a command")
	}
	m, _ = updatePicker(t, m, tea.WindowSizeMsg{Width: 120, Height: 40})
	if m.width != 120 || m.height != 40 {
		t.Errorf("size = %d/%d", m.width, m.height)
	}
	if !strings.Contains(m.View().Content, "No Pi providers are available") {
		t.Error("empty catalog view missing hint")
	}

	catalog := []pibridge.CatalogEntry{
		{Provider: pibridge.Provider{ID: "alpha", Name: "Alpha"}, RefreshFailed: true, Models: []pibridge.Model{
			{ID: "a1", Name: "A One", ThinkingLevels: []string{"low", "high"}},
			{ID: "a2"},
		}},
		{Provider: pibridge.Provider{ID: "beta", Name: "Beta"}, Models: nil},
	}
	m = newPiModelPicker(catalog, "", "")
	if content := m.View().Content; !strings.Contains(content, "Select a Pi provider") || !strings.Contains(content, "catalog refresh failed") {
		t.Errorf("provider view = %q", content)
	}
	m, _ = updatePicker(t, m, tea.KeyPressMsg{Code: tea.KeyEnter})
	if m.step != piPickerModels || m.itemCount() != 2 {
		t.Fatalf("model step = %v count=%d", m.step, m.itemCount())
	}
	content := m.View().Content
	for _, want := range []string{"Select a model", "effort: low, high", "A One"} {
		if !strings.Contains(content, want) {
			t.Errorf("model view missing %q in %q", want, content)
		}
	}
	m, _ = updatePicker(t, m, tea.KeyPressMsg{Code: '/'})
	if !m.filtering || !m.filter.Focused() {
		t.Error("filter did not start")
	}
	m, _ = updatePicker(t, m, tea.KeyPressMsg{Code: 'z', Text: "z"})
	if m.itemCount() != 0 {
		t.Errorf("filtered count = %d", m.itemCount())
	}
	m.move(0)
	m.move(1)
	m, _ = updatePicker(t, m, tea.KeyPressMsg{Code: tea.KeyEscape})
	if m.filter.Value() != "" || m.filtering {
		t.Errorf("clear filter = %q/%v", m.filter.Value(), m.filtering)
	}
	m, _ = updatePicker(t, m, tea.KeyPressMsg{Code: tea.KeyEscape})
	if m.step != piPickerProviders {
		t.Errorf("models esc = %v", m.step)
	}
	m, _ = updatePicker(t, m, tea.KeyPressMsg{Code: tea.KeyEscape})
	if !m.cancelled {
		t.Error("providers esc did not cancel")
	}

	m = newPiModelPicker(catalog, "", "")
	m, _ = updatePicker(t, m, tea.KeyPressMsg{Code: tea.KeyEnter})
	m, _ = updatePicker(t, m, tea.KeyPressMsg{Code: tea.KeyEnter})
	if !m.confirmed || m.provider != "pi:alpha" || m.model != "a1" {
		t.Errorf("confirmed = %v %q/%q", m.confirmed, m.provider, m.model)
	}

	m = newPiModelPicker(catalog, "", "")
	m.step = piPickerModels
	m.providerIdx = 1
	if !strings.Contains(m.View().Content, "no chat models") {
		t.Error("empty model view missing hint")
	}
	m = newPiModelPicker(catalog, "", "")
	m.providerIdx = 1
	m, _ = updatePicker(t, m, tea.KeyPressMsg{Code: tea.KeyEnter})
	if m.confirmed || m.message == "" || m.step != piPickerProviders {
		t.Errorf("empty provider = %v/%q/%v", m.confirmed, m.message, m.step)
	}
	m, _ = updatePicker(t, m, tea.KeyPressMsg{Code: 'c', Mod: tea.ModCtrl})
	if !m.cancelled {
		t.Error("ctrl+c did not cancel")
	}
}
