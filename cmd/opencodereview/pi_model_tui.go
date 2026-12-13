// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 alibaba/open-code-review Contributors

package main

import (
	"context"
	"fmt"
	"os"
	"sort"
	"strings"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"

	"github.com/alibaba/open-code-review/internal/llm"
	"github.com/alibaba/open-code-review/internal/llm/pibridge"
)

type piPickerStep int

const (
	piPickerProviders piPickerStep = iota
	piPickerModels
)

// piModelPicker selects a Pi provider and one of its chat models. It backs
// `ocr config model` and the workbench opens that command so the credential
// flow stays in one place.
type piModelPicker struct {
	catalog     []pibridge.CatalogEntry
	step        piPickerStep
	providerIdx int
	modelIdx    int
	width       int
	height      int
	message     string
	confirmed   bool
	cancelled   bool
	provider    string
	model       string
	filter      textinput.Model
	filtering   bool
}

func newPiModelPicker(catalog []pibridge.CatalogEntry, currentProvider, currentModel string) piModelPicker {
	filter := textinput.New()
	filter.Prompt = ""
	filter.Placeholder = "filter by name or ID"
	filter.SetWidth(40)
	m := piModelPicker{
		catalog: append([]pibridge.CatalogEntry(nil), catalog...),
		width:   80,
		height:  24,
		filter:  filter,
	}
	sort.Slice(m.catalog, func(i, j int) bool { return m.catalog[i].Provider.ID < m.catalog[j].Provider.ID })
	for i := range m.catalog {
		if m.catalog[i].Models == nil {
			m.catalog[i].Models = []pibridge.Model{}
		}
		sortModels(m.catalog[i].Models)
	}
	if currentProvider == "" {
		return m
	}
	for i := range m.catalog {
		if piProviderSelection(m.catalog[i].Provider.ID) != currentProvider {
			continue
		}
		m.providerIdx = i
		m.step = piPickerModels
		for j, model := range m.catalog[i].Models {
			if model.ID == currentModel {
				m.modelIdx = j
				break
			}
		}
		break
	}
	return m
}

func piProviderSelection(id string) string {
	return pibridge.ProviderPrefix + id
}

func (m piModelPicker) currentEntry() (pibridge.CatalogEntry, bool) {
	if m.providerIdx < 0 || m.providerIdx >= len(m.catalog) {
		return pibridge.CatalogEntry{}, false
	}
	return m.catalog[m.providerIdx], true
}

func (m piModelPicker) matches(text string) bool {
	query := strings.ToLower(strings.TrimSpace(m.filter.Value()))
	if query == "" {
		return true
	}
	return strings.Contains(strings.ToLower(text), query)
}

func (m piModelPicker) providerVisible(index int) bool {
	if index < 0 || index >= len(m.catalog) {
		return false
	}
	entry := m.catalog[index]
	return m.matches(piProviderSelection(entry.Provider.ID)) || m.matches(entry.Provider.Name)
}

func (m piModelPicker) modelVisible(index int) bool {
	entry, ok := m.currentEntry()
	if !ok || index < 0 || index >= len(entry.Models) {
		return false
	}
	model := entry.Models[index]
	return m.matches(model.ID) || m.matches(model.Name)
}

func (m piModelPicker) itemCount() int {
	count := 0
	if m.step == piPickerProviders {
		for i := range m.catalog {
			if m.providerVisible(i) {
				count++
			}
		}
		return count
	}
	entry, ok := m.currentEntry()
	if !ok {
		return 0
	}
	for i := range entry.Models {
		if m.modelVisible(i) {
			count++
		}
	}
	return count
}

func (m *piModelPicker) move(delta int) {
	if m.itemCount() == 0 {
		return
	}
	m.message = ""
	step := delta
	if step == 0 {
		step = 1
	}
	if m.step == piPickerProviders {
		for range len(m.catalog) {
			m.providerIdx = (m.providerIdx + step + len(m.catalog)) % len(m.catalog)
			if m.providerVisible(m.providerIdx) {
				return
			}
		}
		return
	}
	entry, ok := m.currentEntry()
	if !ok || len(entry.Models) == 0 {
		return
	}
	for range entry.Models {
		m.modelIdx = (m.modelIdx + step + len(entry.Models)) % len(entry.Models)
		if m.modelVisible(m.modelIdx) {
			return
		}
	}
}

// applyFilter resets the cursor to the first visible item after a filter edit.
func (m *piModelPicker) applyFilter() {
	if m.step == piPickerProviders {
		for i := range m.catalog {
			if m.providerVisible(i) {
				m.providerIdx = i
				return
			}
		}
		return
	}
	entry, ok := m.currentEntry()
	if !ok {
		return
	}
	for i := range entry.Models {
		if m.modelVisible(i) {
			m.modelIdx = i
			return
		}
	}
}

func (m *piModelPicker) clearFilter() {
	m.filter.SetValue("")
	m.filtering = false
	m.filter.Blur()
	m.applyFilter()
}

func (m piModelPicker) selectCurrent() (tea.Model, tea.Cmd) {
	switch m.step {
	case piPickerProviders:
		entry, ok := m.currentEntry()
		if !ok || !m.providerVisible(m.providerIdx) {
			return m, nil
		}
		if len(entry.Models) == 0 {
			m.message = "This provider exposes no chat models. Choose another provider."
			return m, nil
		}
		m.step = piPickerModels
		m.modelIdx = 0
		m.filter.SetValue("")
		m.applyFilter()
		return m, nil
	case piPickerModels:
		entry, ok := m.currentEntry()
		if !ok || len(entry.Models) == 0 || m.modelIdx >= len(entry.Models) || !m.modelVisible(m.modelIdx) {
			return m, nil
		}
		m.provider = piProviderSelection(entry.Provider.ID)
		m.model = entry.Models[m.modelIdx].ID
		m.confirmed = true
		return m, tea.Quit
	}
	return m, nil
}

func (m piModelPicker) Init() tea.Cmd {
	return nil
}

func (m piModelPicker) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		return m, nil
	case tea.KeyPressMsg:
		if msg.String() == "ctrl+c" {
			m.cancelled = true
			return m, tea.Quit
		}
		if m.filtering {
			switch msg.String() {
			case "esc":
				m.clearFilter()
				return m, nil
			case "enter":
				m.filtering = false
				m.filter.Blur()
				return m, nil
			}
			var cmd tea.Cmd
			m.filter, cmd = m.filter.Update(msg)
			m.applyFilter()
			return m, cmd
		}
		switch msg.String() {
		case "esc":
			if strings.TrimSpace(m.filter.Value()) != "" {
				m.clearFilter()
				return m, nil
			}
			if m.step == piPickerModels {
				m.step = piPickerProviders
				m.message = ""
				return m, nil
			}
			m.cancelled = true
			return m, tea.Quit
		case "/":
			m.filtering = true
			m.filter.Focus()
			return m, nil
		case "up", "k":
			m.move(-1)
			return m, nil
		case "down", "j":
			m.move(1)
			return m, nil
		case "enter":
			return m.selectCurrent()
		}
	}
	return m, nil
}

func (m piModelPicker) View() tea.View {
	var s strings.Builder
	s.WriteString("\n")
	if m.step == piPickerProviders {
		s.WriteString(tuiTitleStyle.Render("  Select a Pi provider"))
	} else if entry, ok := m.currentEntry(); ok {
		s.WriteString(tuiTitleStyle.Render(fmt.Sprintf("  Select a model (%s)", entry.Provider.Name)))
	}
	s.WriteString("\n")
	s.WriteString("  Filter: " + m.filter.View() + "\n\n")

	reserved := 8
	if m.message != "" {
		reserved += 3
	}
	if m.step == piPickerModels {
		if entry, ok := m.currentEntry(); ok && entry.RefreshFailed {
			reserved += 3
		}
	}
	rows := max(1, m.height-reserved)

	if len(m.catalog) == 0 {
		s.WriteString(tuiDimStyle.Render("  No Pi providers are available. Run 'ocr pi install' first."))
		s.WriteString("\n")
	} else if m.step == piPickerProviders {
		positions := make([]int, 0, len(m.catalog))
		for i := range m.catalog {
			if m.providerVisible(i) {
				positions = append(positions, i)
			}
		}
		if len(positions) == 0 {
			s.WriteString(tuiDimStyle.Render("  No providers match the filter.") + "\n")
		}
		start, end := visibleWindow(positions, m.providerIdx, rows)
		for _, i := range positions[start:end] {
			entry := m.catalog[i]
			isCursor := i == m.providerIdx
			s.WriteString(listCursorPrefix(isCursor))
			s.WriteString(renderListName(fmt.Sprintf("%s  %s", piProviderSelection(entry.Provider.ID), entry.Provider.Name), isCursor))
			s.WriteString("  " + tuiDimStyle.Render(fmt.Sprintf("(%d models)", len(entry.Models))))
			if entry.RefreshFailed {
				s.WriteString("  " + tuiErrorStyle.Render("catalog refresh failed"))
			}
			s.WriteString("\n")
		}
	} else if entry, ok := m.currentEntry(); ok {
		if len(entry.Models) == 0 {
			s.WriteString(tuiDimStyle.Render("  This provider exposes no chat models."))
			s.WriteString("\n")
		}
		positions := make([]int, 0, len(entry.Models))
		for i := range entry.Models {
			if m.modelVisible(i) {
				positions = append(positions, i)
			}
		}
		if len(positions) == 0 && len(entry.Models) > 0 {
			s.WriteString(tuiDimStyle.Render("  No models match the filter.") + "\n")
		}
		start, end := visibleWindow(positions, m.modelIdx, rows)
		for _, i := range positions[start:end] {
			model := entry.Models[i]
			isCursor := i == m.modelIdx
			s.WriteString(listCursorPrefix(isCursor))
			s.WriteString(renderListName(model.ID, isCursor))
			if model.Name != "" && model.Name != model.ID {
				s.WriteString("  " + tuiDimStyle.Render(model.Name))
			}
			if levels := llm.SupportedModelEfforts(model.ThinkingLevels); len(levels) > 0 {
				s.WriteString("  " + tuiDimStyle.Render("effort: "+strings.Join(levels, ", ")))
			}
			s.WriteString("\n")
		}
		if entry.RefreshFailed {
			s.WriteString("\n")
			s.WriteString(tuiDimStyle.Render("  Catalog refresh failed; showing cached models."))
			s.WriteString("\n")
		}
	}

	if m.message != "" {
		s.WriteString("\n")
		s.WriteString(tuiErrorStyle.Render("  " + m.message))
		s.WriteString("\n")
	}
	s.WriteString("\n")
	if m.step == piPickerModels {
		s.WriteString(tuiHelpStyle.Render("  Enter Select · / Filter · Esc Back · Arrow Keys Move"))
	} else {
		s.WriteString(tuiHelpStyle.Render("  Enter Select · / Filter · Esc Cancel · Arrow Keys Move"))
	}
	s.WriteString("\n")

	v := tea.NewView(s.String())
	v.AltScreen = true
	return v
}

// visibleWindow returns the slice bounds that keep the selected position
// inside a list of at most rows entries.
func visibleWindow(positions []int, selected, rows int) (start, end int) {
	if len(positions) == 0 {
		return 0, 0
	}
	position := 0
	for i, value := range positions {
		if value == selected {
			position = i
			break
		}
	}
	if position >= rows {
		start = position - rows + 1
	}
	if maxStart := len(positions) - rows; start > maxStart {
		start = max(0, maxStart)
	}
	end = min(len(positions), start+rows)
	return start, end
}

// runPiPicker runs the shared picker over an already loaded catalog. An empty
// selection means the user cancelled.
func runPiPicker(catalog []pibridge.CatalogEntry, initialProvider, initialModel string) (provider, model string, err error) {
	p := tea.NewProgram(newPiModelPicker(catalog, initialProvider, initialModel))
	finalModel, err := p.Run()
	if err != nil {
		return "", "", fmt.Errorf("TUI error: %w", err)
	}
	final := finalModel.(piModelPicker)
	if !final.confirmed {
		return "", "", nil
	}
	return final.provider, final.model, nil
}

// runPiConfigModel replaces the old "Pi providers are not supported here"
// error with the same catalog picker the workbench uses.
func runPiConfigModel(cfg *Config, configPath string) error {
	catalog, err := listPiCatalog(context.Background())
	if err != nil {
		return err
	}
	if len(catalog) == 0 {
		fmt.Fprintln(os.Stderr, "The installed Pi SDK exposes no providers.")
		return nil
	}
	provider, model, err := runPiPicker(catalog, cfg.Provider, cfg.Model)
	if err != nil {
		return err
	}
	if provider == "" || model == "" {
		printWizardCancelled(false, "Configuration changes")
		return nil
	}
	if err := applyPiModelSelection(cfg, configPath, provider, model); err != nil {
		return err
	}
	fmt.Printf("\nProvider set to: %s\nModel: %s\n", provider, model)
	fmt.Println("\nTip: run 'ocr config model' to switch model later.")
	return nil
}

// applyPiModelSelection changes the active provider and model in memory, then
// persists them with one save so a failure cannot leave half a selection.
func applyPiModelSelection(cfg *Config, configPath, provider, model string) error {
	if provider == "" || model == "" {
		return fmt.Errorf("a Pi provider and model are required")
	}
	if _, exists := cfg.CustomProviders[provider]; exists {
		return fmt.Errorf("provider %q is already configured as a custom provider; rename or remove that entry before selecting it from Pi", provider)
	}
	if err := setConfigValue(cfg, "provider", provider); err != nil {
		return err
	}
	if err := setConfigValue(cfg, "model", model); err != nil {
		return err
	}
	return saveConfig(configPath, cfg)
}
