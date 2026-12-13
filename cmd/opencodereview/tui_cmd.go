// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 alibaba/open-code-review Contributors

package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"sort"
	"strings"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	xterm "github.com/charmbracelet/x/term"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"

	"github.com/alibaba/open-code-review/internal/llm"
	"github.com/alibaba/open-code-review/internal/llm/pibridge"
	"github.com/alibaba/open-code-review/internal/session"
	"github.com/alibaba/open-code-review/internal/viewer"
)

type wbPage int

const (
	wbPageHome wbPage = iota
	wbPageOp
	wbPageSearch
	wbPageSessions
	wbPageProviders
	wbPageModels
	wbPageOutput
	wbPageSave
	wbPageReports
	wbPageConfigSet
	wbPageConfirm
)

// wbAction is one predefined OCR invocation. No shell is involved: args go to
// the OCR executable verbatim.
type wbAction struct {
	label         string
	args          []string
	mode          wbRunMode
	report        bool
	reportPath    string
	tempReport    bool
	format        string
	stdoutPath    string
	prior         os.FileInfo
	captureStderr bool
	reloadConfig  bool
	showOutput    bool
	confirm       string
	yesFlag       bool
	returnPage    wbPage
}

type wbActionResultMsg struct {
	seq             int
	action          wbAction
	output          string
	stderr          string
	stdoutTruncated bool
	stderrTruncated bool
	err             error
	artifacts       []wbArtifact
}

type wbSessionsLoadedMsg struct {
	seq   int
	items []session.Summary
	err   error
}

type wbCatalogMsg struct {
	seq     int
	catalog []pibridge.CatalogEntry
	err     error
}

type wbConfirm struct {
	action     wbAction
	message    string
	returnPage wbPage
}

// --- Bounded capture ---

type wbLimitedBuffer struct {
	buf       bytes.Buffer
	limit     int
	truncated bool
}

func (b *wbLimitedBuffer) Write(p []byte) (int, error) {
	if b.limit <= 0 {
		b.limit = wbPreviewLimit
	}
	remaining := b.limit - b.buf.Len()
	if remaining >= len(p) {
		b.buf.Write(p)
		return len(p), nil
	}
	if remaining > 0 {
		b.buf.Write(p[:remaining])
	}
	b.truncated = true
	return len(p), nil
}

func (b *wbLimitedBuffer) String() string { return b.buf.String() }

// --- Operation form ---

type wbPosField struct {
	spec  wbArgSpec
	input textinput.Model
}

type wbFlagKind int

const (
	wbFlagText wbFlagKind = iota
	wbFlagBool
	wbFlagEnum
)

type wbFlagControl struct {
	name    string
	flag    *pflag.Flag
	kind    wbFlagKind
	choices []string
	set     bool
	value   string
	input   textinput.Model
}

type wbTargetMode int

const (
	wbTargetWorkspace wbTargetMode = iota
	wbTargetCommit
	wbTargetRange
)

type wbRowKind int

const (
	wbRowPos wbRowKind = iota
	wbRowItem
	wbRowAddPath
	wbRowTarget
	wbRowCommit
	wbRowFrom
	wbRowTo
	wbRowOutputMode
	wbRowOutputFile
	wbRowFlag
	wbRowMore
)

type wbRow struct {
	kind    wbRowKind
	label   string
	posIdx  int
	itemIdx int
	flagIdx int
}

type wbOpForm struct {
	op       wbOperation
	cwd      string
	pos      []wbPosField
	items    [][]string
	target   wbTargetMode
	commit   textinput.Model
	from     textinput.Model
	to       textinput.Model
	outMode  int
	outFile  textinput.Model
	flags    []wbFlagControl
	advanced bool
	cursor   int

	editing  bool
	editRow  int
	editingT *textinput.Model
}

var wbOutputModeLabels = []string{"Temporary file", "Choose file", "Capture command stdout"}
var wbTargetLabels = []string{"workspace", "commit", "range"}

func newWBInput(placeholder string, width int) textinput.Model {
	in := textinput.New()
	in.Prompt = ""
	in.Placeholder = placeholder
	in.SetWidth(width)
	return in
}

func newWBOpForm(op wbOperation, cwd string) *wbOpForm {
	f := &wbOpForm{
		op:      op,
		cwd:     cwd,
		items:   make([][]string, len(op.args)),
		commit:  newWBInput("commit hash or tag", 46),
		from:    newWBInput("start ref", 46),
		to:      newWBInput("end ref (blank = HEAD)", 46),
		outFile: newWBInput("report path", 46),
	}
	for _, spec := range op.args {
		f.pos = append(f.pos, wbPosField{spec: spec, input: newWBInput(spec.label, 46)})
	}
	for _, flag := range wbOperationFlags(op.cmd) {
		if op.mergedFlags[flag.Name] {
			continue
		}
		control := wbFlagControl{name: flag.Name, flag: flag, input: newWBInput("", 46)}
		choices := wbStaticChoices(flag)
		switch {
		case choices != nil && flag.Value.Type() != "bool":
			control.kind = wbFlagEnum
			control.choices = choices
		case flag.Value.Type() == "bool":
			control.kind = wbFlagBool
		default:
			control.kind = wbFlagText
		}
		f.flags = append(f.flags, control)
	}
	if f.flagControl("repo") != nil {
		f.setFlag("repo", cwd)
	}
	if colorMode != colorModeAuto {
		f.setFlag("color", colorMode)
	}
	return f
}

func (f *wbOpForm) flagControl(name string) *wbFlagControl {
	for i := range f.flags {
		if f.flags[i].name == name {
			return &f.flags[i]
		}
	}
	return nil
}

func (f *wbOpForm) setFlag(name, value string) {
	if control := f.flagControl(name); control != nil {
		control.set = true
		control.value = value
	}
	if !f.op.mainFlags[name] {
		f.advanced = true
	}
}

func (f *wbOpForm) clearFlag(name string) {
	if control := f.flagControl(name); control != nil {
		control.set = false
		control.value = ""
	}
}

func (f *wbOpForm) flagValue(name string) string {
	if control := f.flagControl(name); control != nil && control.set {
		return control.value
	}
	return ""
}

func (f *wbOpForm) setPositional(index int, value string) {
	if index < 0 || index >= len(f.pos) || f.pos[index].spec.repeat {
		return
	}
	f.pos[index].input.SetValue(value)
}

func (f *wbOpForm) positional(index int) string {
	if index < 0 || index >= len(f.pos) {
		return ""
	}
	return f.pos[index].input.Value()
}

func (f *wbOpForm) addPositional(index int, value string) {
	if index < 0 || index >= len(f.items) || strings.TrimSpace(value) == "" {
		return
	}
	f.items[index] = append(f.items[index], value)
}

func (f *wbOpForm) isReport() bool {
	return f.op.path == "review" || f.op.path == "scan" || f.op.path == "session export"
}

func (f *wbOpForm) rows() []wbRow {
	var rows []wbRow
	for i := range f.pos {
		spec := f.pos[i].spec
		if spec.repeat {
			for j := range f.items[i] {
				rows = append(rows, wbRow{kind: wbRowItem, label: spec.label, posIdx: i, itemIdx: j})
			}
			rows = append(rows, wbRow{kind: wbRowAddPath, label: "Add " + strings.ToLower(spec.label), posIdx: i})
			continue
		}
		rows = append(rows, wbRow{kind: wbRowPos, label: spec.label, posIdx: i})
	}
	if f.op.path == "review" {
		rows = append(rows, wbRow{kind: wbRowTarget, label: "Target"})
		switch f.target {
		case wbTargetCommit:
			rows = append(rows, wbRow{kind: wbRowCommit, label: "Commit"})
		case wbTargetRange:
			rows = append(rows, wbRow{kind: wbRowFrom, label: "From"}, wbRow{kind: wbRowTo, label: "To"})
		}
	}
	if f.isReport() {
		rows = append(rows, wbRow{kind: wbRowOutputMode, label: "Output"})
		if f.outMode == 1 {
			rows = append(rows, wbRow{kind: wbRowOutputFile, label: "Report path"})
		}
	}
	for i := range f.flags {
		if f.flagVisible(i) {
			rows = append(rows, wbRow{kind: wbRowFlag, label: "--" + f.flags[i].name, flagIdx: i})
		}
	}
	label := "More options..."
	if f.advanced {
		label = "Fewer options (keep values)"
	}
	rows = append(rows, wbRow{kind: wbRowMore, label: label})
	return rows
}

func (f *wbOpForm) flagVisible(index int) bool {
	control := &f.flags[index]
	if control.flag.Hidden {
		return false
	}
	if f.advanced || f.op.mainFlags[control.name] || control.set {
		return true
	}
	return false
}

func (f *wbOpForm) clampCursor(rows []wbRow) {
	if len(rows) == 0 {
		f.cursor = 0
		return
	}
	if f.cursor < 0 {
		f.cursor = 0
	}
	if f.cursor >= len(rows) {
		f.cursor = len(rows) - 1
	}
}

func (f *wbOpForm) cycleFlag(control *wbFlagControl, delta int) {
	if control.kind == wbFlagText {
		return
	}
	options := []string{""}
	if control.kind == wbFlagBool {
		options = []string{"", "true", "false"}
	} else {
		options = append(options, control.choices...)
	}
	current := 0
	if control.set {
		for i, option := range options {
			if option != "" && option == control.value {
				current = i
			}
		}
	}
	next := (current + delta + len(options)) % len(options)
	if options[next] == "" {
		control.set = false
		control.value = ""
		return
	}
	control.set = true
	control.value = options[next]
}

// isEditing reports whether input is the field the caret is in.
func (f *wbOpForm) isEditing(input *textinput.Model) bool {
	return f.editing && f.editingT == input
}

func (f *wbOpForm) textForRow(row wbRow) *textinput.Model {
	switch row.kind {
	case wbRowPos:
		return &f.pos[row.posIdx].input
	case wbRowAddPath:
		return &f.pos[row.posIdx].input
	case wbRowCommit:
		return &f.commit
	case wbRowFrom:
		return &f.from
	case wbRowTo:
		return &f.to
	case wbRowOutputFile:
		return &f.outFile
	case wbRowFlag:
		if f.flags[row.flagIdx].kind == wbFlagText {
			return &f.flags[row.flagIdx].input
		}
	}
	return nil
}

func (f *wbOpForm) startEdit(row wbRow) {
	input := f.textForRow(row)
	if input == nil {
		return
	}
	if row.kind == wbRowFlag {
		if f.flags[row.flagIdx].set {
			input.SetValue(f.flags[row.flagIdx].value)
		} else {
			input.SetValue("")
		}
	}
	if row.kind == wbRowPos && f.pos[row.posIdx].spec.repeat {
		input.SetValue("")
	}
	input.Focus()
	f.editing = true
	f.editRow = f.cursor
	f.editingT = input
}

func (f *wbOpForm) stopEdit() {
	if f.editingT != nil {
		f.editingT.Blur()
	}
	f.editing = false
	f.editingT = nil
}

func (f *wbOpForm) commitEdit() {
	if !f.editing {
		return
	}
	rows := f.rows()
	if f.editRow < 0 || f.editRow >= len(rows) {
		f.stopEdit()
		return
	}
	row := rows[f.editRow]
	value := ""
	if f.editingT != nil {
		value = f.editingT.Value()
	}
	switch row.kind {
	case wbRowPos:
		f.pos[row.posIdx].input.SetValue(value)
	case wbRowAddPath:
		f.addPositional(row.posIdx, value)
		f.pos[row.posIdx].input.SetValue("")
	case wbRowCommit:
		f.commit.SetValue(value)
	case wbRowFrom:
		f.from.SetValue(value)
	case wbRowTo:
		f.to.SetValue(value)
	case wbRowOutputFile:
		f.outFile.SetValue(value)
	case wbRowFlag:
		control := &f.flags[row.flagIdx]
		control.set = true
		control.value = value
	}
	f.stopEdit()
}

func (f *wbOpForm) updateText(msg tea.Msg) tea.Cmd {
	if !f.editing || f.editingT == nil {
		return nil
	}
	var cmd tea.Cmd
	*f.editingT, cmd = f.editingT.Update(msg)
	return cmd
}

func (f *wbOpForm) activateCurrent() tea.Cmd {
	rows := f.rows()
	f.clampCursor(rows)
	if len(rows) == 0 {
		return nil
	}
	row := rows[f.cursor]
	switch row.kind {
	case wbRowTarget:
		f.target = (f.target + 1) % 3
	case wbRowOutputMode:
		f.outMode = (f.outMode + 1) % 3
	case wbRowMore:
		f.advanced = !f.advanced
	case wbRowFlag:
		control := &f.flags[row.flagIdx]
		switch control.kind {
		case wbFlagText:
			f.startEdit(row)
		default:
			f.cycleFlag(control, 1)
		}
	default:
		f.startEdit(row)
	}
	return nil
}

func (f *wbOpForm) move(delta int) {
	rows := f.rows()
	f.clampCursor(rows)
	if len(rows) == 0 {
		return
	}
	f.cursor = (f.cursor + delta + len(rows)) % len(rows)
}

func (f *wbOpForm) resetCurrent() {
	rows := f.rows()
	f.clampCursor(rows)
	if len(rows) == 0 {
		return
	}
	row := rows[f.cursor]
	switch row.kind {
	case wbRowItem:
		items := f.items[row.posIdx]
		if row.itemIdx < len(items) {
			f.items[row.posIdx] = append(items[:row.itemIdx], items[row.itemIdx+1:]...)
		}
	case wbRowOutputFile:
		f.outFile.SetValue("")
	case wbRowFlag:
		control := &f.flags[row.flagIdx]
		control.set = false
		control.value = ""
		control.input.SetValue("")
	case wbRowPos:
		if !f.pos[row.posIdx].spec.repeat {
			f.pos[row.posIdx].input.SetValue("")
		}
	}
}

func (f *wbOpForm) invocation() (wbInvocation, error) {
	in := wbInvocation{flags: map[string]string{}}
	for i := range f.pos {
		spec := f.pos[i].spec
		if spec.repeat {
			if spec.required && len(f.items[i]) == 0 {
				return in, fmt.Errorf("at least one %s is required", strings.ToLower(spec.label))
			}
			in.positionals = append(in.positionals, f.items[i]...)
			continue
		}
		value := f.pos[i].input.Value()
		if spec.required && !spec.allowEmpty && strings.TrimSpace(value) == "" {
			return in, fmt.Errorf("%s is required", strings.ToLower(spec.label))
		}
		if spec.required || value != "" {
			if isPiIDArg(f.op.path, i) {
				value = strings.TrimPrefix(value, pibridge.ProviderPrefix)
			}
			in.positionals = append(in.positionals, value)
		}
	}
	for i := range f.flags {
		control := &f.flags[i]
		if control.set {
			in.flags[control.name] = control.value
		}
	}
	if f.op.path == "review" {
		delete(in.flags, "commit")
		delete(in.flags, "from")
		delete(in.flags, "to")
		switch f.target {
		case wbTargetCommit:
			if strings.TrimSpace(f.commit.Value()) == "" {
				return in, errors.New("a commit is required for the commit target")
			}
			in.flags["commit"] = f.commit.Value()
		case wbTargetRange:
			if strings.TrimSpace(f.from.Value()) == "" {
				return in, errors.New("a start ref is required for the range target")
			}
			in.flags["from"] = f.from.Value()
			if strings.TrimSpace(f.to.Value()) != "" {
				in.flags["to"] = f.to.Value()
			}
		}
	}
	if err := validateWorkbenchCombination(f.op.path, in.flags); err != nil {
		return in, err
	}
	return in, nil
}

func isPiIDArg(path string, index int) bool {
	switch path {
	case "pi login", "pi status", "pi logout":
		return index == 0
	}
	return false
}

func validateWorkbenchCombination(path string, flags map[string]string) error {
	if path != "review" && path != "scan" {
		return nil
	}
	preview := flags["preview"] == "true"
	resume := strings.TrimSpace(flags["resume"]) != ""
	format := strings.ToLower(flags["format"])
	analysis := path == "review" && flags["analysis"] == "true"
	if preview && resume {
		return errors.New("--preview and --resume cannot be used together")
	}
	if preview && format == "sarif" {
		return errors.New("--format sarif cannot be used with --preview")
	}
	if analysis && (preview || resume) {
		return errors.New("--analysis cannot be combined with --resume or --preview")
	}
	if analysis && format == "sarif" {
		return errors.New("--analysis supports only --format text or json")
	}
	return nil
}

func (f *wbOpForm) action() (wbAction, error) {
	in, err := f.invocation()
	if err != nil {
		return wbAction{}, err
	}
	format := ""
	action := wbAction{
		label:        f.op.label,
		mode:         f.op.mode,
		showOutput:   f.op.mode == wbCapture,
		reloadConfig: f.op.reloadConfig,
		confirm:      f.op.confirm,
		yesFlag:      f.op.yesFlag,
		returnPage:   0,
	}
	if f.isReport() {
		action.report = true
		format = strings.ToLower(f.flagValue("format"))
		if f.op.path == "session export" {
			format = "html"
		}
		if format == "" {
			format = "text"
		}
		action.format = format
		switch f.outMode {
		case 0:
			path, err := tempReportPath(format)
			if err != nil {
				return action, err
			}
			action.reportPath = path
			action.tempReport = true
			in.flags["output"] = path
		case 1:
			path, err := resolveWorkbenchDestination(f.cwd, f.outFile.Value())
			if err != nil {
				return action, err
			}
			action.reportPath = path
			action.prior = statWorkbenchPath(path)
			in.flags["output"] = path
		case 2:
			path, err := tempReportPath(format)
			if err != nil {
				return action, err
			}
			action.stdoutPath = path
			in.flags["output"] = "-"
		}
	}
	if f.op.path == "completion" {
		path, err := tempReportPath("text")
		if err != nil {
			return action, err
		}
		action.stdoutPath = path
	}
	if f.op.path == "review" || f.op.path == "scan" {
		action.captureStderr = true
	}
	action.args = in.argv(f.op)
	return action, nil
}

// --- Search ---

type wbSearch struct {
	query      textinput.Model
	results    []wbOperation
	cursor     int
	returnPage wbPage
	title      string
}

func newWBSearch(ops []wbOperation, returnPage wbPage, title string) *wbSearch {
	in := newWBInput("Search commands, e.g. export or pi login", 48)
	in.Focus()
	s := &wbSearch{query: in, returnPage: returnPage, title: title}
	s.results = ops
	return s
}

func (s *wbSearch) refresh(ops []wbOperation) {
	s.results = wbSearchOperations(ops, s.query.Value())
	if s.cursor >= len(s.results) {
		s.cursor = max(0, len(s.results)-1)
	}
}

// --- Sessions ---

type wbSessions struct {
	loading bool
	items   []session.Summary
	cursor  int
	err     string
	repo    textinput.Model
	branch  textinput.Model
	limit   textinput.Model
	id      textinput.Model
	compare textinput.Model
	focus   int // 0 list, 1 repo, 2 branch, 3 limit, 4 id, 5 compare
}

func newWBSessions(cwd string) wbSessions {
	repo := newWBInput("repository root", 40)
	repo.SetValue(cwd)
	limit := newWBInput("limit", 12)
	limit.SetValue("20")
	return wbSessions{
		repo:    repo,
		branch:  newWBInput("branch", 20),
		limit:   limit,
		id:      newWBInput("session id", 40),
		compare: newWBInput("compare-to session id", 40),
	}
}

func (s *wbSessions) selectedID() string {
	if typed := strings.TrimSpace(s.id.Value()); typed != "" {
		return typed
	}
	if s.cursor >= 0 && s.cursor < len(s.items) {
		return s.items[s.cursor].SessionID
	}
	return ""
}

func (s *wbSessions) selected() (session.Summary, bool) {
	if s.cursor >= 0 && s.cursor < len(s.items) {
		return s.items[s.cursor], true
	}
	return session.Summary{}, false
}

func (s *wbSessions) focusInputs(inputs []*textinput.Model) {
	for i := range inputs {
		if i+1 == s.focus {
			inputs[i].Focus()
		} else {
			inputs[i].Blur()
		}
	}
}

func (s *wbSessions) inputs() []*textinput.Model {
	return []*textinput.Model{&s.repo, &s.branch, &s.limit, &s.id, &s.compare}
}

// --- Providers and models ---

var wbProviderItems = []string{
	"Choose or test a model...",
	"Configure provider",
	"Select model (wizard)",
	"Set reasoning effort",
	"Set configuration value",
	"Remove configuration value",
	"Pi sign-in & status...",
	"ChatGPT sign-in...",
	"Back",
}

type wbProviders struct {
	cursor int
}

type wbModelProvider struct {
	provider string
	display  string
	models   []string
}

type wbModelChoice struct {
	provider    string
	model       string
	thinking    []string
	pi          bool
	piCatalogOK bool
}

type wbModels struct {
	sub            int // 0 source, 1 native providers, 2 native models, 3 Pi picker, 4 details, 5 effort
	sourceCursor   int
	providers      []wbModelProvider
	providerCursor int
	modelCursor    int
	filter         textinput.Model
	choice         wbModelChoice
	detailCursor   int
	effortCursor   int
	effortChoices  []string
	picker         *piModelPicker
	catalog        []pibridge.CatalogEntry
	loading        bool
	err            string
}

func newWBModels() wbModels {
	filter := newWBInput("filter by name or ID", 40)
	return wbModels{filter: filter}
}

func (m *wbModel) nativeProviders() []wbModelProvider {
	providers := make([]wbModelProvider, 0)
	if m.cfg == nil {
		return providers
	}
	for _, preset := range llm.ListProviders() {
		models := append([]string(nil), preset.Models...)
		entry := m.cfg.Providers[preset.Name]
		models = mergeModelLists(models, entry.Models)
		models = mergeModelLists(models, []string{activeModelForProvider(m.cfg, preset.Name, entry)})
		providers = append(providers, wbModelProvider{provider: preset.Name, display: preset.DisplayName, models: models})
	}
	for name, entry := range m.cfg.CustomProviders {
		if _, preset := llm.LookupProvider(name); preset {
			continue
		}
		models := mergeModelLists(entry.Models, []string{entry.Model})
		providers = append(providers, wbModelProvider{provider: name, display: name + " (custom)", models: models})
	}
	sort.Slice(providers, func(i, j int) bool { return providers[i].provider < providers[j].provider })
	return providers
}

func (m *wbModel) filteredModels() []string {
	if m.models.providerCursor < 0 || m.models.providerCursor >= len(m.models.providers) {
		return nil
	}
	all := m.models.providers[m.models.providerCursor].models
	query := strings.ToLower(strings.TrimSpace(m.models.filter.Value()))
	if query == "" {
		return all
	}
	var out []string
	for _, model := range all {
		if strings.Contains(strings.ToLower(model), query) {
			out = append(out, model)
		}
	}
	return out
}

// updateModelFilter keeps the native model cursor inside the filtered list.
func (m *wbModel) updateModelFilter(msg tea.Msg) tea.Cmd {
	var cmd tea.Cmd
	m.models.filter, cmd = m.models.filter.Update(msg)
	if matches := len(m.filteredModels()); m.models.modelCursor >= matches {
		m.models.modelCursor = max(0, matches-1)
	}
	return cmd
}

func (m *wbModel) savedEffortFor(provider, model string) string {
	if m.cfg == nil || m.cfg.ModelEfforts == nil {
		return ""
	}
	key := llm.ModelEffortKey(provider, modelEffortProtocol(m.cfg, provider), model)
	return strings.TrimSpace(m.cfg.ModelEfforts[provider][key])
}

func (m *wbModel) modelEffortLevels() []string {
	if m.models.choice.pi && m.models.choice.piCatalogOK {
		return llm.SupportedModelEfforts(m.models.choice.thinking)
	}
	protocol := ""
	if m.cfg != nil {
		protocol = modelEffortProtocol(m.cfg, m.models.choice.provider)
	}
	var levels []string
	for _, level := range llm.ModelEffortLevels {
		if llm.ValidateModelEffortForProtocol(protocol, level) == nil {
			levels = append(levels, level)
		}
	}
	if len(levels) == 0 {
		levels = append(levels, llm.ModelEffortLevels...)
	}
	return levels
}

func (m *wbModel) modelActions() []string {
	actions := []string{
		"Use in Review",
		"Use in Scan",
		"Fill connection test",
		"Test this model",
		"Set as default",
	}
	if !m.models.choice.piCatalogOK || len(m.modelEffortLevels()) > 0 {
		actions = append(actions, "Save reasoning effort...")
	}
	if m.savedEffortFor(m.models.choice.provider, m.models.choice.model) != "" {
		actions = append(actions, "Clear saved reasoning effort")
	}
	if m.models.choice.pi {
		actions = append(actions, "Credential status", "Sign in", "Sign out")
	}
	return append(actions, "Back")
}

// --- Config set ---

type wbConfigSet struct {
	key    textinput.Model
	value  textinput.Model
	focus  int
	secret bool
}

func newWBConfigSet() *wbConfigSet {
	key := newWBInput("key, e.g. provider or providers.openai.api_key", 48)
	key.Focus()
	value := newWBInput("value", 48)
	value.EchoMode = textinput.EchoPassword
	return &wbConfigSet{key: key, value: value, secret: true}
}

func configKeyIsPlain(key string) bool {
	switch strings.TrimSpace(key) {
	case "provider", "model", "llm.model", "max_tokens", "effort", "language":
		return true
	}
	return false
}

// updateInput routes typing and pasting through the same masking logic, so a
// pasted key changes the secret state exactly like typed text.
func (c *wbConfigSet) updateInput(msg tea.Msg) tea.Cmd {
	var cmd tea.Cmd
	if c.focus == 0 {
		previousSecret := c.secret
		c.key, cmd = c.key.Update(msg)
		c.secret = !configKeyIsPlain(c.key.Value())
		if c.secret {
			c.value.EchoMode = textinput.EchoPassword
		} else {
			c.value.EchoMode = textinput.EchoNormal
		}
		if previousSecret != c.secret {
			c.value.SetValue("")
		}
		return cmd
	}
	c.value, cmd = c.value.Update(msg)
	return cmd
}

// --- Workbench model ---

type wbModel struct {
	ctx context.Context
	exe string
	cwd string

	width  int
	height int

	page       wbPage
	homeCursor int
	status     string
	busy       bool
	cancelling bool
	seq        int
	cancel     context.CancelFunc

	cfg        *Config
	configPath string
	cfgErr     string

	ops       []wbOperation
	form      *wbOpForm
	search    *wbSearch
	sessions  wbSessions
	providers wbProviders
	models    wbModels
	configSet *wbConfigSet
	confirm   *wbConfirm
	reports   int

	output    *wbOutput
	save      *wbSave
	artifacts []wbArtifact
	pending   map[string]bool
}

func newWorkbench(ctx context.Context, exe, cwd string) *wbModel {
	ops := wbOperations()
	ops = append(ops, wbOperation{path: "help", label: "Help: all commands", mode: wbCapture})
	m := &wbModel{
		ctx:      ctx,
		exe:      exe,
		cwd:      cwd,
		width:    100,
		height:   32,
		ops:      ops,
		sessions: newWBSessions(cwd),
		models:   newWBModels(),
		pending:  map[string]bool{},
	}
	m.reloadConfig()
	return m
}

func (m *wbModel) reloadConfig() {
	path, err := defaultConfigPath()
	if err != nil {
		m.cfgErr = err.Error()
		return
	}
	m.configPath = path
	cfg, err := LoadAppConfig(path)
	if err != nil {
		m.cfgErr = err.Error()
		return
	}
	if cfg == nil {
		cfg = &Config{}
	}
	m.cfg = cfg
	m.cfgErr = ""
}

func (m *wbModel) Init() tea.Cmd { return nil }

func (m *wbModel) selectionSummary() string {
	if m.cfgErr != "" {
		return "unreadable config: " + m.cfgErr
	}
	if m.cfg == nil || m.cfg.Provider == "" {
		return "No provider configured. Choose Providers & models to set one."
	}
	model := m.cfg.Model
	if preset, ok := llm.LookupProvider(m.cfg.Provider); ok {
		model = activeModelForProvider(m.cfg, m.cfg.Provider, m.cfg.Providers[m.cfg.Provider])
		if model == "" && len(preset.Models) > 0 {
			model = preset.Models[0]
		}
	}
	if model == "" {
		model = "(no model)"
	}
	return fmt.Sprintf("Provider: %s    Model: %s", m.cfg.Provider, model)
}

func (m *wbModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		return m, nil
	case wbActionResultMsg:
		if msg.seq != m.seq {
			return m, nil
		}
		m.busy = false
		m.cancel = nil
		if m.cancelling {
			m.cancelling = false
			if msg.action.reloadConfig {
				m.reloadConfig()
			}
			m.settleAction(msg.action, nil)
			m.status = "Cancelled"
			return m, nil
		}
		m.handleActionResult(msg)
		return m, nil
	case wbSessionsLoadedMsg:
		if msg.seq != m.seq {
			return m, nil
		}
		m.busy = false
		m.cancel = nil
		m.sessions.loading = false
		if m.cancelling {
			m.cancelling = false
			m.status = "Cancelled"
			return m, nil
		}
		m.sessions.items = msg.items
		m.sessions.err = ""
		if msg.err != nil {
			m.sessions.err = msg.err.Error()
		}
		if m.sessions.cursor >= len(m.sessions.items) {
			m.sessions.cursor = max(0, len(m.sessions.items)-1)
		}
		return m, nil
	case wbCatalogMsg:
		if msg.seq != m.seq {
			return m, nil
		}
		m.busy = false
		m.cancel = nil
		m.models.loading = false
		if m.cancelling {
			m.cancelling = false
			m.status = "Cancelled"
			return m, nil
		}
		provider, model := "", ""
		if m.cfg != nil {
			provider, model = m.cfg.Provider, m.cfg.Model
		}
		if msg.err != nil {
			m.models.err = msg.err.Error()
			if len(m.models.catalog) == 0 {
				return m, nil
			}
		} else {
			m.models.err = ""
			if len(msg.catalog) > 0 {
				m.models.catalog = msg.catalog
			}
		}
		picker := newPiModelPicker(m.models.catalog, provider, model)
		picker.width, picker.height = m.width, m.height
		m.models.picker = &picker
		m.models.sub = 3
		return m, nil
	case tea.PasteMsg:
		if m.busy {
			return m, nil
		}
		return m.handlePaste(msg)
	case tea.KeyPressMsg:
		if m.busy {
			if msg.String() == "esc" || msg.String() == "ctrl+c" {
				m.cancelAction()
			}
			return m, nil
		}
		return m.handleKey(msg)
	}
	return m, nil
}

func (m *wbModel) handlePaste(msg tea.PasteMsg) (tea.Model, tea.Cmd) {
	switch m.page {
	case wbPageOp:
		return m, m.form.updateText(msg)
	case wbPageSearch:
		var cmd tea.Cmd
		m.search.query, cmd = m.search.query.Update(msg)
		m.search.refresh(m.ops)
		return m, cmd
	case wbPageSessions:
		if m.sessions.focus > 0 {
			input := m.sessions.inputs()[m.sessions.focus-1]
			var cmd tea.Cmd
			*input, cmd = input.Update(msg)
			return m, cmd
		}
	case wbPageConfigSet:
		return m, m.configSet.updateInput(msg)
	case wbPageSave:
		if m.save != nil && !m.save.confirm {
			var cmd tea.Cmd
			m.save.input, cmd = m.save.input.Update(msg)
			return m, cmd
		}
	case wbPageModels:
		if m.models.sub == 2 {
			return m, m.updateModelFilter(msg)
		}
	}
	return m, nil
}

func (m *wbModel) handleKey(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	key := msg.String()
	if key == "ctrl+k" {
		if m.page == wbPageSearch {
			return m, nil
		}
		if m.page == wbPageOp && m.form != nil {
			m.form.stopEdit()
		}
		m.search = newWBSearch(m.ops, m.page, "Search operations")
		m.page = wbPageSearch
		return m, nil
	}
	if key == "ctrl+c" {
		if m.cancel != nil {
			m.cancelAction()
			return m, nil
		}
		if m.page == wbPageHome {
			m.cleanupPending()
			return m, tea.Quit
		}
		return m.back()
	}
	switch m.page {
	case wbPageHome:
		return m.handleHomeKey(key)
	case wbPageOp:
		return m.handleFormKey(key, msg)
	case wbPageSearch:
		return m.handleSearchKey(key, msg)
	case wbPageSessions:
		return m.handleSessionsKey(key, msg)
	case wbPageProviders:
		return m.handleProvidersKey(key)
	case wbPageModels:
		return m.handleModelsKey(key, msg)
	case wbPageOutput:
		return m.handleOutputKey(key)
	case wbPageSave:
		return m.handleSaveKey(key, msg)
	case wbPageReports:
		return m.handleReportsKey(key)
	case wbPageConfigSet:
		return m.handleConfigSetKey(key, msg)
	case wbPageConfirm:
		return m.handleConfirmKey(key)
	}
	return m, nil
}

func (m *wbModel) back() (tea.Model, tea.Cmd) {
	switch m.page {
	case wbPageSearch:
		m.page = m.search.returnPage
	case wbPageOp:
		m.form.stopEdit()
		m.page = wbPageHome
	case wbPageSessions, wbPageProviders, wbPageReports, wbPageConfigSet:
		m.page = wbPageHome
	case wbPageModels:
		switch m.models.sub {
		case 0:
			m.page = wbPageProviders
		case 2:
			m.models.sub = 1
		case 5:
			m.models.sub = 4
		default:
			m.models.sub = 0
			m.models.picker = nil
		}
	case wbPageOutput:
		m.page = m.output.returnPage
	case wbPageSave:
		m.page = wbPageOutput
	case wbPageConfirm:
		if m.confirm != nil {
			m.page = m.confirm.returnPage
			m.confirm = nil
		} else {
			m.page = wbPageHome
		}
	case wbPageHome:
		m.cleanupPending()
		return m, tea.Quit
	}
	return m, nil
}

func (m *wbModel) handleHomeKey(key string) (tea.Model, tea.Cmd) {
	items := len(wbHomeItems)
	switch key {
	case "q":
		m.cleanupPending()
		return m, tea.Quit
	case "up", "k":
		m.homeCursor = (m.homeCursor - 1 + items) % items
	case "down", "j":
		m.homeCursor = (m.homeCursor + 1) % items
	case "enter", " ":
		m.status = ""
		switch m.homeCursor {
		case 0:
			return m.openOperationPath("review")
		case 1:
			return m.openOperationPath("scan")
		case 2:
			m.page = wbPageSessions
			return m, m.loadSessions()
		case 3:
			m.page = wbPageReports
		case 4:
			m.page = wbPageProviders
			m.providers.cursor = 0
		case 5:
			m.search = newWBSearch(m.ops, wbPageHome, "Other tools")
			m.page = wbPageSearch
		case 6:
			m.search = newWBSearch(m.ops, wbPageHome, "Search operations")
			m.page = wbPageSearch
		case 7:
			m.cleanupPending()
			return m, tea.Quit
		}
	}
	return m, nil
}

var wbHomeItems = []string{
	"Review changes",
	"Scan files",
	"Sessions",
	"Reports",
	"Providers & models",
	"Other tools",
	"Search operations",
	"Quit",
}

func (m *wbModel) openOperationPath(path string) (tea.Model, tea.Cmd) {
	op, ok := wbOperationByPath(m.ops, path)
	if !ok {
		m.status = "operation not available: " + path
		return m, nil
	}
	return m.openOperation(op)
}

func (m *wbModel) openOperation(op wbOperation) (tea.Model, tea.Cmd) {
	if op.path == "help" {
		return m, m.startAction(wbAction{label: "Help", args: []string{"--help"}, mode: wbCapture, showOutput: true, returnPage: m.page})
	}
	if op.path == "config set" {
		m.configSet = newWBConfigSet()
		m.page = wbPageConfigSet
		return m, nil
	}
	m.form = newWBOpForm(op, m.cwd)
	m.form.cursor = 0
	m.page = wbPageOp
	return m, nil
}

func (m *wbModel) openOperationWith(path string, flags map[string]string, positionals map[int]string) (tea.Model, tea.Cmd) {
	op, ok := wbOperationByPath(m.ops, path)
	if !ok {
		m.status = "operation not available: " + path
		return m, nil
	}
	if m.form == nil || m.form.op.path != path {
		m.form = newWBOpForm(op, m.cwd)
	}
	m.form.stopEdit()
	if path == "review" {
		if value := flags["commit"]; value != "" {
			m.form.target = wbTargetCommit
			m.form.commit.SetValue(value)
		} else if value := flags["from"]; value != "" {
			m.form.target = wbTargetRange
			m.form.from.SetValue(value)
			m.form.to.SetValue(flags["to"])
		}
		delete(flags, "commit")
		delete(flags, "from")
		delete(flags, "to")
	}
	for name, value := range flags {
		m.form.setFlag(name, value)
	}
	for index, value := range positionals {
		m.form.setPositional(index, value)
	}
	m.form.advanced = true
	m.page = wbPageOp
	return m, nil
}

func (m *wbModel) handleFormKey(key string, msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	if m.form == nil {
		m.page = wbPageHome
		return m, nil
	}
	if m.form.editing {
		switch key {
		case "esc":
			m.form.stopEdit()
			return m, nil
		case "enter":
			m.form.commitEdit()
			return m, nil
		}
		return m, m.form.updateText(msg)
	}
	switch key {
	case "esc":
		return m.back()
	case "up", "shift+tab":
		m.form.move(-1)
		return m, nil
	case "down", "tab":
		m.form.move(1)
		return m, nil
	case "left":
		rows := m.form.rows()
		m.form.clampCursor(rows)
		if len(rows) > 0 {
			row := rows[m.form.cursor]
			switch row.kind {
			case wbRowTarget:
				m.form.target = (m.form.target + 2) % 3
			case wbRowOutputMode:
				m.form.outMode = (m.form.outMode + 2) % 3
			case wbRowFlag:
				m.form.cycleFlag(&m.form.flags[row.flagIdx], -1)
			}
		}
		return m, nil
	case "right":
		rows := m.form.rows()
		m.form.clampCursor(rows)
		if len(rows) > 0 {
			row := rows[m.form.cursor]
			switch row.kind {
			case wbRowTarget:
				m.form.target = (m.form.target + 1) % 3
			case wbRowOutputMode:
				m.form.outMode = (m.form.outMode + 1) % 3
			case wbRowFlag:
				m.form.cycleFlag(&m.form.flags[row.flagIdx], 1)
			}
		}
		return m, nil
	case "enter", " ":
		return m, m.form.activateCurrent()
	case "x":
		m.form.resetCurrent()
		return m, nil
	case "a":
		m.form.advanced = !m.form.advanced
		return m, nil
	case "?":
		return m, m.helpAction()
	case "ctrl+s":
		return m.submitForm()
	}
	return m, nil
}

func (m *wbModel) helpAction() tea.Cmd {
	args := []string{"--help"}
	if m.form != nil && m.form.op.path != "" {
		args = append(strings.Fields(m.form.op.path), "--help")
	}
	action := wbAction{label: "Help", args: args, mode: wbCapture, showOutput: true, returnPage: m.page}
	return m.startAction(action)
}

func (m *wbModel) submitForm() (tea.Model, tea.Cmd) {
	action, err := m.form.action()
	if err != nil {
		m.status = err.Error()
		return m, nil
	}
	return m.submitAction(action)
}

func (m *wbModel) submitAction(action wbAction) (tea.Model, tea.Cmd) {
	action.returnPage = m.page
	if action.confirm != "" {
		m.confirm = &wbConfirm{action: action, message: action.confirm, returnPage: m.page}
		m.page = wbPageConfirm
		return m, nil
	}
	return m, m.startAction(action)
}

// queueOrStartAction asks for confirmation when the command declares one.
func (m *wbModel) queueOrStartAction(action wbAction) tea.Cmd {
	if action.confirm != "" {
		m.confirm = &wbConfirm{action: action, message: action.confirm, returnPage: m.page}
		m.page = wbPageConfirm
		return nil
	}
	return m.startAction(action)
}

func (m *wbModel) handleConfirmKey(key string) (tea.Model, tea.Cmd) {
	if m.confirm == nil {
		m.page = wbPageHome
		return m, nil
	}
	switch key {
	case "y", "Y", "enter":
		action := m.confirm.action
		returnPage := m.confirm.returnPage
		m.confirm = nil
		m.page = returnPage
		if action.yesFlag {
			action.args = insertFlagBeforeSeparator(action.args, "--yes")
		}
		return m, m.startAction(action)
	case "n", "N", "esc":
		m.page = m.confirm.returnPage
		m.confirm = nil
	}
	return m, nil
}

func (m *wbModel) handleSearchKey(key string, msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	if m.search == nil {
		m.page = wbPageHome
		return m, nil
	}
	switch key {
	case "esc":
		return m.back()
	case "up":
		if len(m.search.results) > 0 {
			m.search.cursor = (m.search.cursor - 1 + len(m.search.results)) % len(m.search.results)
		}
		return m, nil
	case "down":
		if len(m.search.results) > 0 {
			m.search.cursor = (m.search.cursor + 1) % len(m.search.results)
		}
		return m, nil
	case "enter":
		if len(m.search.results) == 0 {
			return m, nil
		}
		return m.openOperation(m.search.results[m.search.cursor])
	}
	var cmd tea.Cmd
	m.search.query, cmd = m.search.query.Update(msg)
	m.search.refresh(m.ops)
	return m, cmd
}

func (m *wbModel) handleProvidersKey(key string) (tea.Model, tea.Cmd) {
	switch key {
	case "esc":
		m.page = wbPageHome
	case "up", "k":
		m.providers.cursor = (m.providers.cursor - 1 + len(wbProviderItems)) % len(wbProviderItems)
	case "down", "j":
		m.providers.cursor = (m.providers.cursor + 1) % len(wbProviderItems)
	case "enter", " ":
		switch m.providers.cursor {
		case 0:
			m.models = newWBModels()
			m.models.sub = 0
			m.page = wbPageModels
		case 1:
			return m, m.runDirectOperation("config provider", nil, nil)
		case 2:
			return m, m.runDirectOperation("config model", nil, nil)
		case 3:
			return m.openOperationPath("config model-effort")
		case 4:
			m.configSet = newWBConfigSet()
			m.page = wbPageConfigSet
		case 5:
			return m.openOperationPath("config unset")
		case 6:
			m.search = newWBSearch(m.ops, wbPageProviders, "Pi")
			m.search.query.SetValue("pi")
			m.search.refresh(m.ops)
			m.page = wbPageSearch
		case 7:
			m.search = newWBSearch(m.ops, wbPageProviders, "ChatGPT sign-in")
			m.search.query.SetValue("auth")
			m.search.refresh(m.ops)
			m.page = wbPageSearch
		case 8:
			m.page = wbPageHome
		}
	}
	return m, nil
}

func (m *wbModel) runDirectOperation(path string, flags map[string]string, positionals []string) tea.Cmd {
	op, ok := wbOperationByPath(m.ops, path)
	if !ok {
		m.status = "operation not available: " + path
		return nil
	}
	inv := wbInvocation{flags: map[string]string{}, positionals: positionals}
	for name, value := range flags {
		inv.flags[name] = value
	}
	action := wbAction{
		label:        op.label,
		args:         inv.argv(op),
		mode:         op.mode,
		showOutput:   op.mode == wbCapture,
		reloadConfig: op.reloadConfig,
		confirm:      op.confirm,
		yesFlag:      op.yesFlag,
		returnPage:   m.page,
	}
	return m.queueOrStartAction(action)
}

func (m *wbModel) handleModelsKey(key string, msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	switch m.models.sub {
	case 0:
		sources := []string{"Native / custom providers", "Pi providers & models...", "Back"}
		switch key {
		case "esc":
			m.page = wbPageProviders
		case "up", "k":
			m.models.sourceCursor = (m.models.sourceCursor - 1 + len(sources)) % len(sources)
		case "down", "j":
			m.models.sourceCursor = (m.models.sourceCursor + 1) % len(sources)
		case "enter", " ":
			switch m.models.sourceCursor {
			case 0:
				m.models.providers = m.nativeProviders()
				m.models.providerCursor = 0
				m.models.sub = 1
			case 1:
				m.models.sub = 3
				return m, m.loadPiCatalog()
			case 2:
				m.page = wbPageProviders
			}
		}
		return m, nil
	case 1:
		switch key {
		case "esc":
			m.models.sub = 0
		case "up", "k":
			if len(m.models.providers) > 0 {
				m.models.providerCursor = (m.models.providerCursor - 1 + len(m.models.providers)) % len(m.models.providers)
			}
		case "down", "j":
			if len(m.models.providers) > 0 {
				m.models.providerCursor = (m.models.providerCursor + 1) % len(m.models.providers)
			}
		case "enter", " ":
			if len(m.models.providers) > 0 {
				m.models.modelCursor = 0
				m.models.filter.SetValue("")
				m.models.filter.Focus()
				m.models.sub = 2
			}
		}
		return m, nil
	case 2:
		models := m.filteredModels()
		switch key {
		case "esc":
			if strings.TrimSpace(m.models.filter.Value()) != "" {
				m.models.filter.SetValue("")
				m.models.filter.Focus()
				return m, nil
			}
			m.models.filter.Blur()
			m.models.sub = 1
		case "up":
			if len(models) > 0 {
				m.models.modelCursor = (m.models.modelCursor - 1 + len(models)) % len(models)
			}
			return m, nil
		case "down":
			if len(models) > 0 {
				m.models.modelCursor = (m.models.modelCursor + 1) % len(models)
			}
			return m, nil
		case "enter":
			if len(models) == 0 {
				return m, nil
			}
			provider := m.models.providers[m.models.providerCursor]
			m.models.choice = wbModelChoice{provider: provider.provider, model: models[m.models.modelCursor]}
			m.models.detailCursor = 0
			m.models.sub = 4
			return m, nil
		}
		return m, m.updateModelFilter(msg)
	case 3:
		if m.models.picker == nil {
			switch key {
			case "esc":
				m.models.sub = 0
			case "enter":
				return m, m.loadPiCatalog()
			}
			return m, nil
		}
		updated, _ := m.models.picker.Update(msg)
		picker := updated.(piModelPicker)
		m.models.picker = &picker
		if picker.cancelled {
			m.models.sub = 0
			m.models.picker = nil
			return m, nil
		}
		if picker.confirmed {
			provider := picker.provider
			model := picker.model
			thinking := m.piThinking(provider, model)
			m.models.choice = wbModelChoice{provider: provider, model: model, thinking: thinking, pi: true, piCatalogOK: true}
			m.models.detailCursor = 0
			m.models.sub = 4
			m.models.picker = nil
		}
		return m, nil
	case 4:
		actions := m.modelActions()
		if m.models.detailCursor >= len(actions) {
			m.models.detailCursor = len(actions) - 1
		}
		switch key {
		case "esc":
			m.models.sub = 0
		case "up", "k":
			m.models.detailCursor = (m.models.detailCursor - 1 + len(actions)) % len(actions)
		case "down", "j":
			m.models.detailCursor = (m.models.detailCursor + 1) % len(actions)
		case "enter", " ":
			return m.runModelAction(actions[m.models.detailCursor])
		}
		return m, nil
	case 5:
		levels := m.models.effortChoices
		switch key {
		case "esc":
			m.models.sub = 4
		case "up", "k":
			if len(levels) > 0 {
				m.models.effortCursor = (m.models.effortCursor - 1 + len(levels)) % len(levels)
			}
		case "down", "j":
			if len(levels) > 0 {
				m.models.effortCursor = (m.models.effortCursor + 1) % len(levels)
			}
		case "enter":
			if len(levels) == 0 {
				return m, nil
			}
			if err := m.piCatalogConflict(m.models.choice.provider); err != nil {
				m.status = err.Error()
				return m, nil
			}
			level := levels[m.models.effortCursor]
			args := []string{"config", "model-effort", m.models.choice.provider, m.models.choice.model, level}
			m.models.sub = 4
			return m, m.startAction(wbAction{label: "Set reasoning effort", args: args, mode: wbCapture, reloadConfig: true, showOutput: true, returnPage: wbPageModels})
		}
		return m, nil
	}
	return m, nil
}

func (m *wbModel) piThinking(provider, model string) []string {
	for _, entry := range m.models.catalog {
		if piProviderSelection(entry.Provider.ID) != provider {
			continue
		}
		for _, item := range entry.Models {
			if item.ID == model {
				return append([]string(nil), item.ThinkingLevels...)
			}
		}
	}
	return nil
}

func (m *wbModel) runModelAction(action string) (tea.Model, tea.Cmd) {
	provider := m.models.choice.provider
	model := m.models.choice.model
	switch action {
	case "Use in Review", "Use in Scan", "Fill connection test", "Test this model", "Set as default", "Save reasoning effort...", "Clear saved reasoning effort":
		if err := m.piCatalogConflict(provider); err != nil {
			m.status = err.Error()
			return m, nil
		}
	}
	switch action {
	case "Use in Review":
		return m.openOperationWith("review", map[string]string{"provider": provider, "model": model}, nil)
	case "Use in Scan":
		return m.openOperationWith("scan", map[string]string{"provider": provider, "model": model}, nil)
	case "Fill connection test":
		return m.openOperationWith("llm test", map[string]string{"provider": provider, "model": model}, nil)
	case "Test this model":
		args := []string{"llm", "test", "--provider=" + provider, "--model=" + model}
		return m, m.startAction(wbAction{label: "Test this model", args: args, mode: wbCapture, showOutput: true, returnPage: wbPageModels})
	case "Set as default":
		if err := m.saveDefaultModel(provider, model); err != nil {
			m.status = err.Error()
			return m, nil
		}
		m.status = "Default provider/model set to " + provider + " / " + model
		return m, nil
	case "Save reasoning effort...":
		m.models.effortChoices = m.modelEffortLevels()
		m.models.effortCursor = 0
		m.models.sub = 5
		return m, nil
	case "Clear saved reasoning effort":
		args := []string{"config", "model-effort", provider, model, llm.ModelEffortDefault}
		return m, m.startAction(wbAction{label: "Clear reasoning effort", args: args, mode: wbCapture, reloadConfig: true, showOutput: true, returnPage: wbPageModels})
	case "Credential status":
		return m, m.runDirectOperation("pi status", nil, []string{strings.TrimPrefix(provider, pibridge.ProviderPrefix)})
	case "Sign in":
		return m.openOperationWith("pi login", nil, map[int]string{0: strings.TrimPrefix(provider, pibridge.ProviderPrefix)})
	case "Sign out":
		return m, m.runDirectOperation("pi logout", nil, []string{strings.TrimPrefix(provider, pibridge.ProviderPrefix)})
	case "Back":
		m.models.sub = 0
	}
	return m, nil
}

// piCatalogConflict reports a custom provider that would shadow a Pi catalog
// selection. Endpoint resolution gives such an entry precedence, so acting on
// the Pi choice would silently use the custom endpoint instead.
func (m *wbModel) piCatalogConflict(provider string) error {
	if !m.models.choice.pi {
		return nil
	}
	path := m.configPath
	if path == "" {
		p, err := defaultConfigPath()
		if err != nil {
			return err
		}
		path = p
	}
	cfg, err := loadOrCreateConfig(path)
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}
	if _, exists := cfg.CustomProviders[provider]; exists {
		return fmt.Errorf("provider %q is already configured as a custom provider; rename or remove that entry before selecting it from Pi", provider)
	}
	return nil
}

func (m *wbModel) saveDefaultModel(provider, model string) error {
	path := m.configPath
	if path == "" {
		p, err := defaultConfigPath()
		if err != nil {
			return err
		}
		path = p
	}
	cfg, err := loadOrCreateConfig(path)
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}
	if m.models.choice.pi {
		if err := applyPiModelSelection(cfg, path, provider, model); err != nil {
			return err
		}
	} else {
		if _, preset := llm.LookupProvider(provider); preset {
			if _, configured := cfg.Providers[provider]; !configured {
				return fmt.Errorf("provider %q has no saved configuration; run Configure provider first", provider)
			}
		}
		if err := setConfigValue(cfg, "provider", provider); err != nil {
			return err
		}
		if err := setConfigValue(cfg, "model", model); err != nil {
			return err
		}
		if err := saveConfig(path, cfg); err != nil {
			return err
		}
	}
	m.reloadConfig()
	return nil
}

func (m *wbModel) loadPiCatalog() tea.Cmd {
	m.seq++
	seq := m.seq
	m.busy = true
	m.models.loading = true
	m.models.err = ""
	ctx, cancel := context.WithCancel(m.ctx)
	m.cancel = cancel
	return func() tea.Msg {
		defer cancel()
		catalog, err := listPiCatalogForWorkbench(ctx)
		return wbCatalogMsg{seq: seq, catalog: catalog, err: err}
	}
}

// --- Config set ---

func (m *wbModel) handleConfigSetKey(key string, msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	if key == "esc" {
		m.configSet.value.SetValue("")
		m.page = wbPageHome
		return m, nil
	}
	if key == "tab" || key == "shift+tab" {
		if m.configSet.focus == 0 {
			m.configSet.focus = 1
			m.configSet.key.Blur()
			m.configSet.value.Focus()
		} else {
			m.configSet.focus = 0
			m.configSet.value.Blur()
			m.configSet.key.Focus()
		}
		return m, nil
	}
	if key == "ctrl+s" {
		keyValue := strings.TrimSpace(m.configSet.key.Value())
		if keyValue == "" {
			m.status = "a configuration key is required"
			return m, nil
		}
		warning, err := applyConfigSetting(keyValue, m.configSet.value.Value())
		m.configSet.value.SetValue("")
		if err != nil {
			m.status = fmt.Sprintf("set %s failed", keyValue)
			return m, nil
		}
		m.reloadConfig()
		m.status = "Set " + keyValue
		if warning != "" {
			m.status += " (warning: another provider is active)"
		}
		return m, nil
	}
	return m, m.configSet.updateInput(msg)
}

// --- Sessions behaviour ---

func (m *wbModel) loadSessions() tea.Cmd {
	m.seq++
	seq := m.seq
	m.sessions.loading = true
	m.busy = true
	ctx, cancel := context.WithCancel(m.ctx)
	m.cancel = cancel
	args := []string{"session", "list", "--json"}
	if repo := strings.TrimSpace(m.sessions.repo.Value()); repo != "" {
		args = append(args, "--repo", repo)
	}
	if branch := strings.TrimSpace(m.sessions.branch.Value()); branch != "" {
		args = append(args, "--branch", branch)
	}
	if limit := strings.TrimSpace(m.sessions.limit.Value()); limit != "" {
		args = append(args, "--limit", limit)
	}
	exe, cwd := m.exe, m.cwd
	return func() tea.Msg {
		defer cancel()
		cmd := exec.CommandContext(ctx, exe, args...)
		cmd.Dir = cwd
		cmd.Env = os.Environ()
		stdout, err := cmd.StdoutPipe()
		if err != nil {
			return wbSessionsLoadedMsg{seq: seq, err: fmt.Errorf("read sessions: %w", err)}
		}
		var stderr wbLimitedBuffer
		cmd.Stderr = &stderr
		if err := cmd.Start(); err != nil {
			_ = stdout.Close()
			return wbSessionsLoadedMsg{seq: seq, err: err}
		}
		items, decodeErr := decodeSessionList(stdout)
		if decodeErr != nil {
			_, _ = io.Copy(io.Discard, stdout)
		}
		waitErr := cmd.Wait()
		if waitErr != nil {
			message := strings.TrimSpace(stderr.String())
			if message == "" {
				message = waitErr.Error()
			}
			return wbSessionsLoadedMsg{seq: seq, err: errors.New(message)}
		}
		if decodeErr != nil {
			return wbSessionsLoadedMsg{seq: seq, err: fmt.Errorf("decode sessions: %w", decodeErr)}
		}
		return wbSessionsLoadedMsg{seq: seq, items: items}
	}
}

// decodeSessionList streams the JSON array `ocr session list --json` emits. It
// avoids the preview buffer, whose 2 MiB cap would corrupt a large list.
func decodeSessionList(r io.Reader) ([]session.Summary, error) {
	decoder := json.NewDecoder(r)
	var items []session.Summary
	if err := decoder.Decode(&items); err != nil {
		return nil, err
	}
	if _, err := decoder.Token(); !errors.Is(err, io.EOF) {
		if err == nil {
			return nil, errors.New("trailing data after the session list")
		}
		return nil, err
	}
	return items, nil
}

// insertFlagBeforeSeparator places flag before the "--" that starts positional
// arguments, so it is parsed as a flag rather than a second positional.
func insertFlagBeforeSeparator(args []string, flag string) []string {
	if index := slices.Index(args, "--"); index >= 0 {
		return slices.Insert(args, index, flag)
	}
	return append(args, flag)
}

func (m *wbModel) handleSessionsKey(key string, msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	if key == "esc" {
		if m.sessions.focus > 0 {
			m.sessions.focus = 0
			m.sessions.focusInputs(m.sessions.inputs())
			return m, nil
		}
		m.page = wbPageHome
		return m, nil
	}
	if key == "tab" {
		m.sessions.focus = (m.sessions.focus + 1) % 6
		m.sessions.focusInputs(m.sessions.inputs())
		return m, nil
	}
	if m.sessions.focus > 0 {
		input := m.sessions.inputs()[m.sessions.focus-1]
		switch key {
		case "enter":
			return m, m.loadSessions()
		case "up":
			return m, nil
		}
		var cmd tea.Cmd
		*input, cmd = input.Update(msg)
		return m, cmd
	}
	switch key {
	case "up", "k":
		if len(m.sessions.items) > 0 {
			m.sessions.cursor = (m.sessions.cursor - 1 + len(m.sessions.items)) % len(m.sessions.items)
		}
	case "down", "j":
		if len(m.sessions.items) > 0 {
			m.sessions.cursor = (m.sessions.cursor + 1) % len(m.sessions.items)
		}
	case "enter", "s":
		return m.runSession("show")
	case "c":
		return m.runSession("comments")
	case "x", "e":
		return m.runSession("export")
	case "d":
		return m.runSession("compare")
	case "r":
		return m.runSession("rm")
	case "R":
		return m.resumeSession()
	case "ctrl+r":
		return m, m.loadSessions()
	}
	return m, nil
}

func (m *wbModel) runSession(verb string) (tea.Model, tea.Cmd) {
	id := m.sessions.selectedID()
	if id == "" {
		m.status = "a session id is required"
		return m, nil
	}
	args := []string{"session", verb}
	switch verb {
	case "show", "comments", "export", "rm":
		args = append(args, id)
	case "compare":
		compare := strings.TrimSpace(m.sessions.compare.Value())
		if compare == "" {
			m.status = "a second session id is required for compare"
			return m, nil
		}
		args = append(args, id, compare)
	default:
		m.status = "unknown session action " + verb
		return m, nil
	}
	if repo := strings.TrimSpace(m.sessions.repo.Value()); repo != "" {
		args = append(args, "--repo", repo)
	}
	action := wbAction{label: "Session " + verb, args: args, mode: wbCapture, showOutput: true, returnPage: wbPageSessions}
	if verb == "export" {
		path, err := tempReportPath("html")
		if err != nil {
			m.status = err.Error()
			return m, nil
		}
		action.report = true
		action.format = "html"
		action.reportPath = path
		action.tempReport = true
		action.args = append(action.args, "--output", path)
	}
	if verb == "rm" {
		action.confirm = "Delete session " + id
		action.yesFlag = true
	}
	return m.submitAction(action)
}

func (m *wbModel) resumeSession() (tea.Model, tea.Cmd) {
	summary, ok := m.sessions.selected()
	if !ok {
		m.status = "select a session first"
		return m, nil
	}
	path := "review"
	if summary.ReviewMode == session.ReviewModeFullScan {
		path = "scan"
	}
	flags := map[string]string{"resume": summary.SessionID}
	if repo := strings.TrimSpace(m.sessions.repo.Value()); repo != "" {
		flags["repo"] = repo
	}
	if summary.DiffCommit != "" {
		flags["commit"] = summary.DiffCommit
	} else if summary.DiffFrom != "" {
		flags["from"] = summary.DiffFrom
		if summary.DiffTo != "" {
			flags["to"] = summary.DiffTo
		}
	}
	updated, cmd := m.openOperationWith(path, flags, nil)
	model := updated.(*wbModel)
	if model.form != nil && path == "review" {
		model.form.target = wbTargetWorkspace
		switch {
		case summary.DiffCommit != "":
			model.form.target = wbTargetCommit
		case summary.DiffFrom != "":
			model.form.target = wbTargetRange
		}
	}
	return model, cmd
}

// --- Reports ---

func (m *wbModel) handleReportsKey(key string) (tea.Model, tea.Cmd) {
	entries := len(m.artifacts) + 1
	cursor := m.reports
	if cursor >= entries {
		cursor = entries - 1
	}
	switch key {
	case "esc":
		m.page = wbPageHome
	case "up", "k":
		m.reports = (cursor - 1 + entries) % entries
	case "down", "j":
		m.reports = (cursor + 1) % entries
	case "enter", " ":
		m.reports = cursor
		if m.reports < len(m.artifacts) {
			artifact := &m.artifacts[m.reports]
			m.openArtifact(artifact, wbPageReports)
			return m, nil
		}
		return m.openOperationPath("session export")
	}
	return m, nil
}

// --- Actions ---

// openReportInBrowser is a variable so tests can observe the manual action
// without starting a real browser.
var openReportInBrowser = viewer.OpenLocalReport

// listPiCatalogForWorkbench is a variable so tests can supply a catalog
// without starting the Pi bridge.
var listPiCatalogForWorkbench = listPiCatalog

func createWorkbenchSpool(path string) (*os.File, error) {
	return os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
}

// actionOwnedPaths lists the temporary paths the workbench created for an
// action. A user-chosen report path is never owned.
func actionOwnedPaths(action wbAction) []string {
	var paths []string
	if action.stdoutPath != "" {
		paths = append(paths, action.stdoutPath)
	}
	if action.tempReport && action.reportPath != "" {
		paths = append(paths, action.reportPath)
	}
	return paths
}

func (m *wbModel) startAction(action wbAction) tea.Cmd {
	if m.busy {
		m.status = "Wait for the running command to finish"
		return nil
	}
	m.seq++
	seq := m.seq
	m.busy = true
	m.status = ""
	if action.returnPage == 0 && m.page != wbPageHome {
		action.returnPage = m.page
	}
	for _, path := range actionOwnedPaths(action) {
		m.pending[path] = true
	}
	exe, cwd := m.exe, m.cwd
	switch action.mode {
	case wbTerminal:
		cmd := exec.CommandContext(m.ctx, exe, action.args...)
		cmd.Dir = cwd
		cmd.Env = os.Environ()
		var stderrBuf *wbLimitedBuffer
		if action.captureStderr {
			stderrBuf = &wbLimitedBuffer{limit: 32 << 10}
			cmd.Stderr = io.MultiWriter(os.Stderr, stderrBuf)
		}
		var outFile *os.File
		if action.stdoutPath != "" {
			f, err := createWorkbenchSpool(action.stdoutPath)
			if err != nil {
				for _, path := range actionOwnedPaths(action) {
					delete(m.pending, path)
				}
				_ = os.Remove(filepath.Dir(action.stdoutPath))
				m.busy = false
				m.status = err.Error()
				return nil
			}
			outFile = f
			cmd.Stdout = f
		}
		return tea.ExecProcess(cmd, func(err error) tea.Msg {
			if outFile != nil {
				_ = outFile.Close()
			}
			msg := wbActionResultMsg{seq: seq, action: action, err: err, artifacts: m.finishAction(action)}
			if stderrBuf != nil {
				msg.stderr = stderrBuf.String()
				msg.stderrTruncated = stderrBuf.truncated
			}
			return msg
		})
	case wbCapture:
		ctx, cancel := context.WithCancel(m.ctx)
		m.cancel = cancel
		return func() tea.Msg {
			defer cancel()
			var stdout, stderr wbLimitedBuffer
			var outFile *os.File
			if action.stdoutPath != "" {
				f, err := createWorkbenchSpool(action.stdoutPath)
				if err != nil {
					return wbActionResultMsg{seq: seq, action: action, err: err}
				}
				outFile = f
				defer outFile.Close()
			}
			cmd := exec.CommandContext(ctx, exe, action.args...)
			cmd.Dir = cwd
			cmd.Env = os.Environ()
			if outFile != nil {
				cmd.Stdout = outFile
			} else {
				cmd.Stdout = &stdout
			}
			cmd.Stderr = &stderr
			err := cmd.Run()
			return wbActionResultMsg{
				seq:             seq,
				action:          action,
				output:          stdout.String(),
				stderr:          stderr.String(),
				stdoutTruncated: stdout.truncated,
				stderrTruncated: stderr.truncated,
				err:             err,
				artifacts:       m.finishAction(action),
			}
		}
	case wbLocal:
		m.busy = false
		m.status = "this operation runs inside the workbench"
		return nil
	}
	return nil
}

// finishAction publishes artifact metadata after the child exits. It runs
// before the result message is delivered, so cleanup does not depend on the UI
// accepting it.
func (m *wbModel) finishAction(action wbAction) []wbArtifact {
	var artifacts []wbArtifact
	if action.report {
		if action.reportPath != "" {
			if info := publishedArtifact(action.reportPath, action.prior); info != nil {
				artifacts = append(artifacts, wbArtifact{path: action.reportPath, format: action.format, label: action.label, info: info})
			} else if action.tempReport {
				cleanupTempReport(action.reportPath)
			}
		}
		if action.stdoutPath != "" {
			if info, err := os.Stat(action.stdoutPath); err == nil && info.Size() > 0 {
				artifacts = append(artifacts, wbArtifact{path: action.stdoutPath, format: action.format, label: action.label, raw: true, info: info})
			} else {
				_ = os.Remove(action.stdoutPath)
				_ = os.Remove(filepath.Dir(action.stdoutPath))
			}
		}
	} else if action.stdoutPath != "" {
		if info, err := os.Stat(action.stdoutPath); err == nil && info.Size() > 0 {
			format := "shell"
			if action.label == "Help" {
				format = "text"
			}
			artifacts = append(artifacts, wbArtifact{path: action.stdoutPath, format: format, label: action.label, raw: true, info: info})
		} else {
			_ = os.Remove(action.stdoutPath)
			_ = os.Remove(filepath.Dir(action.stdoutPath))
		}
	}
	return artifacts
}

func (m *wbModel) cancelAction() {
	if !m.busy || m.cancelling || m.cancel == nil {
		return
	}
	m.cancel()
	m.cancel = nil
	m.cancelling = true
	m.status = "Cancelling..."
}

// settleAction forgets the paths an action owned once its writer has closed.
// Paths no published artifact references are discarded; user-chosen files are
// never in that set.
func (m *wbModel) settleAction(action wbAction, artifacts []wbArtifact) {
	published := make(map[string]bool, len(artifacts))
	for _, artifact := range artifacts {
		published[artifact.path] = true
	}
	for _, path := range actionOwnedPaths(action) {
		delete(m.pending, path)
		if published[path] {
			continue
		}
		_ = os.Remove(path)
		_ = os.Remove(filepath.Dir(path))
	}
}

// truncationNotices names each stream the workbench had to clip.
func (msg wbActionResultMsg) truncationNotices() []string {
	var notices []string
	if msg.stdoutTruncated {
		notices = append(notices, "Standard output was truncated.")
	}
	if msg.stderrTruncated {
		notices = append(notices, "Standard error was truncated.")
	}
	return notices
}

func (m *wbModel) handleActionResult(msg wbActionResultMsg) {
	if msg.action.reloadConfig {
		m.reloadConfig()
	}
	m.settleAction(msg.action, msg.artifacts)
	if len(msg.artifacts) > 0 {
		for i := range msg.artifacts {
			msg.artifacts[i].runErr = msg.err
		}
		m.artifacts = append(msg.artifacts, m.artifacts...)
		m.openArtifact(&m.artifacts[0], msg.action.returnPage)
		if m.output != nil && m.output.artifact == &m.artifacts[0] {
			m.output.notices = msg.truncationNotices()
		}
		if msg.err != nil {
			m.status = "Command failed — report available"
		}
		return
	}
	content := msg.output
	if msg.stderr != "" {
		if content != "" && !strings.HasSuffix(content, "\n") {
			content += "\n"
		}
		content += msg.stderr
	}
	if msg.err != nil {
		if content != "" && !strings.HasSuffix(content, "\n") {
			content += "\n"
		}
		content += msg.err.Error()
	}
	for _, notice := range msg.truncationNotices() {
		if content != "" && !strings.HasSuffix(content, "\n") {
			content += "\n"
		}
		content += notice
	}
	if strings.TrimSpace(content) != "" && (msg.action.showOutput || msg.err != nil || msg.stderr != "") {
		m.openOutput(msg.action.label, content, "", msg.action)
		return
	}
	if msg.err != nil {
		m.openOutput(msg.action.label+" failed", msg.err.Error(), "", msg.action)
		return
	}
	m.status = msg.action.label + " finished"
}

func (m *wbModel) openOutput(title, content, path string, action wbAction) {
	returnPage := action.returnPage
	if returnPage == 0 && m.page != wbPageHome {
		returnPage = m.page
	}
	m.output = &wbOutput{title: title, content: content, path: path, returnPage: returnPage}
	m.page = wbPageOutput
}

func (m *wbModel) openArtifact(artifact *wbArtifact, returnPage wbPage) {
	content, truncated, err := readWorkbenchArtifact(artifact)
	if err != nil {
		m.status = err.Error()
		return
	}
	if returnPage == 0 {
		returnPage = wbPageHome
	}
	m.output = &wbOutput{
		title:      "Report: " + artifact.label,
		content:    content,
		path:       artifact.path,
		returnPage: returnPage,
		artifact:   artifact,
		truncated:  truncated,
	}
	m.page = wbPageOutput
}

func (m *wbModel) cleanupPending() {
	for path := range m.pending {
		_ = os.Remove(path)
		_ = os.Remove(filepath.Dir(path))
	}
	m.pending = map[string]bool{}
}

// --- Output and save keys ---

func (m *wbModel) handleOutputKey(key string) (tea.Model, tea.Cmd) {
	if m.output == nil {
		m.page = wbPageHome
		return m, nil
	}
	lines := strings.Split(m.output.content, "\n")
	switch key {
	case "esc", "q":
		m.page = m.output.returnPage
	case "up", "k":
		if m.output.offset > 0 {
			m.output.offset--
		}
	case "down", "j":
		if m.output.offset < len(lines)-1 {
			m.output.offset++
		}
	case "pgup":
		m.output.offset = max(0, m.output.offset-10)
	case "pgdown":
		m.output.offset = min(len(lines)-1, m.output.offset+10)
	case "g":
		m.output.offset = 0
	case "G":
		m.output.offset = max(0, len(lines)-1)
	case "s":
		if m.output.artifact != nil {
			m.save = newWBSave(m.cwd, m.output.artifact)
			m.page = wbPageSave
		}
	case "o":
		if m.output.artifact != nil && m.output.artifact.isHTML() {
			file, err := m.output.artifact.open()
			if err != nil {
				m.status = err.Error()
				return m, nil
			}
			_ = file.Close()
			if err := openReportInBrowser(m.output.artifact.path); err != nil {
				m.status = err.Error()
			} else {
				m.status = "Browser open requested"
			}
		}
	}
	return m, nil
}

func (m *wbModel) handleSaveKey(key string, msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	if m.save == nil {
		m.page = wbPageOutput
		return m, nil
	}
	if m.save.confirm {
		switch key {
		case "y", "Y":
			if info := statWorkbenchPath(m.save.input.Value()); info != nil && m.save.existing != nil && !os.SameFile(m.save.existing, info) {
				m.save.confirm = false
				m.save.err = "destination changed; review and confirm again"
				return m, nil
			}
			if err := saveWorkbenchArtifact(m.save.artifact, m.save.input.Value()); err != nil {
				m.save.err = err.Error()
				m.save.confirm = false
				return m, nil
			}
			m.status = "Saved to " + m.save.input.Value()
			m.save = nil
			m.page = wbPageOutput
		case "n", "N", "esc":
			m.save.confirm = false
		}
		return m, nil
	}
	switch key {
	case "esc":
		m.save = nil
		m.page = wbPageOutput
		return m, nil
	case "enter":
		dst, err := resolveWorkbenchDestination(m.cwd, m.save.input.Value())
		if err != nil {
			m.save.err = err.Error()
			return m, nil
		}
		if filepath.Clean(dst) == filepath.Clean(m.save.artifact.path) {
			m.save.err = "Already saved there"
			return m, nil
		}
		m.save.input.SetValue(dst)
		if info := statWorkbenchPath(dst); info != nil {
			m.save.confirm = true
			m.save.existing = info
			m.save.err = ""
			return m, nil
		}
		if err := saveWorkbenchArtifact(m.save.artifact, dst); err != nil {
			m.save.err = err.Error()
			return m, nil
		}
		m.status = "Saved to " + dst
		m.save = nil
		m.page = wbPageOutput
		return m, nil
	}
	var cmd tea.Cmd
	m.save.input, cmd = m.save.input.Update(msg)
	return m, cmd
}

// --- Views ---

func (m *wbModel) View() tea.View {
	var s strings.Builder
	switch m.page {
	case wbPageHome:
		s.WriteString(m.viewHome())
	case wbPageOp:
		s.WriteString(m.viewForm())
	case wbPageSearch:
		s.WriteString(m.viewSearch())
	case wbPageSessions:
		s.WriteString(m.viewSessions())
	case wbPageProviders:
		s.WriteString(m.viewProviders())
	case wbPageModels:
		s.WriteString(m.viewModels())
	case wbPageOutput:
		s.WriteString(m.viewOutput())
	case wbPageSave:
		s.WriteString(m.viewSave())
	case wbPageReports:
		s.WriteString(m.viewReports())
	case wbPageConfigSet:
		s.WriteString(m.viewConfigSet())
	case wbPageConfirm:
		s.WriteString(m.viewConfirm())
	}
	if m.status != "" {
		s.WriteString("\n" + tuiDimStyle.Render("  "+m.status) + "\n")
	}
	if m.busy {
		hint := "Running... Esc cancels"
		if m.cancelling {
			hint = "Cancelling..."
		}
		s.WriteString(tuiDimStyle.Render("  "+hint) + "\n")
	}
	v := tea.NewView(s.String())
	v.AltScreen = true
	return v
}

func (m *wbModel) viewHome() string {
	var b strings.Builder
	b.WriteString("\n")
	b.WriteString(tuiTitleStyle.Render("  OCR workbench") + "\n")
	b.WriteString(tuiDimStyle.Render("  "+m.cwd) + "\n")
	b.WriteString(tuiDimStyle.Render("  "+m.selectionSummary()) + "\n\n")
	for i, item := range wbHomeItems {
		if i == m.homeCursor {
			b.WriteString(tuiCursorStyle.Render("  "+tuiCursor) + " " + tuiSelectedItemStyle.Render(item) + "\n")
		} else {
			b.WriteString("    " + tuiItemStyle.Render(item) + "\n")
		}
	}
	b.WriteString("\n" + tuiHelpStyle.Render("  ↑/↓ Select  Enter Open  Ctrl+K Search  q Quit") + "\n")
	return b.String()
}

func (m *wbModel) formLine(row wbRow) string {
	var value string
	switch row.kind {
	case wbRowPos:
		spec := m.form.pos[row.posIdx].spec
		input := m.form.pos[row.posIdx].input
		if m.form.isEditing(&m.form.pos[row.posIdx].input) {
			value = input.View()
		} else if input.Value() != "" {
			value = input.Value()
		} else {
			value = tuiDimStyle.Render("(" + spec.label + ")")
		}
	case wbRowItem:
		value = m.form.items[row.posIdx][row.itemIdx]
	case wbRowAddPath:
		input := m.form.pos[row.posIdx].input
		if m.form.isEditing(&m.form.pos[row.posIdx].input) {
			value = input.View()
		} else {
			value = tuiDimStyle.Render("Enter to add")
		}
	case wbRowTarget:
		value = wbTargetLabels[m.form.target]
	case wbRowCommit:
		value = m.form.inputValue(&m.form.commit, m.form.isEditing(&m.form.commit), "commit hash or tag")
	case wbRowFrom:
		value = m.form.inputValue(&m.form.from, m.form.isEditing(&m.form.from), "start ref")
	case wbRowTo:
		value = m.form.inputValue(&m.form.to, m.form.isEditing(&m.form.to), "blank = HEAD")
	case wbRowOutputMode:
		value = wbOutputModeLabels[m.form.outMode]
	case wbRowOutputFile:
		value = m.form.inputValue(&m.form.outFile, m.form.isEditing(&m.form.outFile), "report path")
	case wbRowFlag:
		control := &m.form.flags[row.flagIdx]
		if m.form.isEditing(&control.input) {
			value = control.input.View()
		} else if control.set {
			if control.value == "" {
				value = tuiDimStyle.Render("(empty)")
			} else {
				value = control.value
			}
		} else {
			value = tuiDimStyle.Render("Use CLI default")
		}
		if control.kind == wbFlagBool {
			value += tuiDimStyle.Render(" (bool)")
		}
	case wbRowMore:
		value = ""
	}
	label := row.label
	if row.kind == wbRowFlag {
		label = controlLabel(m.form.flags[row.flagIdx].flag)
	}
	return "  " + label + ": " + value
}

func controlLabel(flag *pflag.Flag) string {
	name := "--" + flag.Name
	if flag.Value.Type() != "bool" {
		name += " <" + flag.Value.Type() + ">"
	}
	return name
}

func (f *wbOpForm) inputValue(input *textinput.Model, editing bool, placeholder string) string {
	if editing {
		return input.View()
	}
	if input.Value() != "" {
		return input.Value()
	}
	return tuiDimStyle.Render("(" + placeholder + ")")
}

func (m *wbModel) viewForm() string {
	if m.form == nil {
		return ""
	}
	var b strings.Builder
	b.WriteString("\n" + tuiTitleStyle.Render("  "+m.form.op.label) + "\n")
	if m.form.op.cmd != nil && m.form.op.cmd.Short != "" {
		b.WriteString(tuiDimStyle.Render("  "+m.form.op.cmd.Short) + "\n")
	}
	b.WriteString("\n")
	rows := m.form.rows()
	m.form.clampCursor(rows)
	height := max(5, m.height-9)
	start := 0
	if m.form.cursor >= height {
		start = m.form.cursor - height + 1
	}
	end := min(len(rows), start+height)
	for i := start; i < end; i++ {
		line := m.formLine(rows[i])
		if i == m.form.cursor {
			b.WriteString(tuiCursorStyle.Render("  "+tuiCursor) + " " + tuiSelectedItemStyle.Render(strings.TrimPrefix(line, "  ")) + "\n")
		} else {
			b.WriteString("    " + line + "\n")
		}
	}
	if end < len(rows) {
		b.WriteString(tuiDimStyle.Render(fmt.Sprintf("    ... %d more", len(rows)-end)) + "\n")
	}
	b.WriteString("\n" + tuiHelpStyle.Render("  Tab Move  Enter Edit/Open  ←/→ Change  x Reset  a More  Ctrl+S Run  ? Help  Esc Back") + "\n")
	return b.String()
}

func (m *wbModel) viewSearch() string {
	if m.search == nil {
		return ""
	}
	var b strings.Builder
	b.WriteString("\n" + tuiTitleStyle.Render("  "+m.search.title) + "\n")
	b.WriteString("  Search: " + m.search.query.View() + "\n\n")
	if len(m.search.results) == 0 {
		b.WriteString(tuiDimStyle.Render("  No matching command. Clear the search or press Esc.") + "\n")
	} else {
		height := max(5, m.height-10)
		start := 0
		if m.search.cursor >= height {
			start = m.search.cursor - height + 1
		}
		end := min(len(m.search.results), start+height)
		for i := start; i < end; i++ {
			op := m.search.results[i]
			line := op.label + tuiDimStyle.Render("  ocr "+op.path)
			if i == m.search.cursor {
				b.WriteString(tuiCursorStyle.Render("  "+tuiCursor) + " " + tuiSelectedItemStyle.Render(op.label) + tuiDimStyle.Render("  ocr "+op.path) + "\n")
			} else {
				b.WriteString("    " + line + "\n")
			}
		}
		if end < len(m.search.results) {
			b.WriteString(tuiDimStyle.Render(fmt.Sprintf("    ... %d more", len(m.search.results)-end)) + "\n")
		}
	}
	b.WriteString("\n" + tuiHelpStyle.Render("  Type to filter  ↑/↓ Select  Enter Open  Esc Back") + "\n")
	return b.String()
}

func (m *wbModel) viewSessions() string {
	var b strings.Builder
	b.WriteString("\n" + tuiTitleStyle.Render("  Sessions") + "\n\n")
	b.WriteString("  Repo:    " + m.sessions.repo.View() + "\n")
	b.WriteString("  Branch:  " + m.sessions.branch.View() + "\n")
	b.WriteString("  Limit:   " + m.sessions.limit.View() + "\n\n")
	if m.sessions.loading {
		b.WriteString(tuiDimStyle.Render("  Loading sessions...") + "\n")
	} else if m.sessions.err != "" {
		b.WriteString(tuiErrorStyle.Render("  "+m.sessions.err) + "\n")
	} else if len(m.sessions.items) == 0 {
		b.WriteString(tuiDimStyle.Render("  No sessions yet. Start one from Review or Scan.") + "\n")
	} else {
		height := max(1, m.height-16)
		start := 0
		if m.sessions.cursor >= height {
			start = m.sessions.cursor - height + 1
		}
		end := min(len(m.sessions.items), start+height)
		for i := start; i < end; i++ {
			item := m.sessions.items[i]
			line := fmt.Sprintf("%s  %s  %s", item.SessionID, item.GitBranch, item.Model)
			if i == m.sessions.cursor && m.sessions.focus == 0 {
				b.WriteString(tuiCursorStyle.Render("  "+tuiCursor) + " " + tuiSelectedItemStyle.Render(line) + "\n")
			} else {
				b.WriteString("    " + line + "\n")
			}
		}
		if end < len(m.sessions.items) {
			b.WriteString(tuiDimStyle.Render(fmt.Sprintf("    ... %d more", len(m.sessions.items)-end)) + "\n")
		}
	}
	b.WriteString("\n")
	b.WriteString("  ID:      " + m.sessions.id.View() + "\n")
	b.WriteString("  Compare: " + m.sessions.compare.View() + "\n")
	b.WriteString("\n" + tuiHelpStyle.Render("  ↑/↓ Select  Enter Show  c Comments  x Export  d Compare  r Delete  R Resume  Tab Edit  Ctrl+R Reload  Esc Back") + "\n")
	return b.String()
}

func (m *wbModel) viewProviders() string {
	var b strings.Builder
	b.WriteString("\n" + tuiTitleStyle.Render("  Providers & models") + "\n")
	b.WriteString(tuiDimStyle.Render("  "+m.selectionSummary()) + "\n\n")
	for i, item := range wbProviderItems {
		if i == m.providers.cursor {
			b.WriteString(tuiCursorStyle.Render("  "+tuiCursor) + " " + tuiSelectedItemStyle.Render(item) + "\n")
		} else {
			b.WriteString("    " + item + "\n")
		}
	}
	b.WriteString("\n" + tuiHelpStyle.Render("  ↑/↓ Select  Enter Open  Esc Back") + "\n")
	return b.String()
}

// embeddedPickerView renders the picker within the workbench's remaining height;
// overhead is the number of surrounding header and footer lines.
func (m *wbModel) embeddedPickerView(overhead int) string {
	picker := *m.models.picker
	picker.height = max(6, m.height-overhead)
	return picker.View().Content
}

func (m *wbModel) viewModels() string {
	var b strings.Builder
	b.WriteString("\n" + tuiTitleStyle.Render("  Choose a model") + "\n")
	b.WriteString(tuiDimStyle.Render("  "+m.selectionSummary()) + "\n\n")
	switch m.models.sub {
	case 0:
		sources := []string{"Native / custom providers", "Pi providers & models...", "Back"}
		for i, item := range sources {
			if i == m.models.sourceCursor {
				b.WriteString(tuiCursorStyle.Render("  "+tuiCursor) + " " + tuiSelectedItemStyle.Render(item) + "\n")
			} else {
				b.WriteString("    " + item + "\n")
			}
		}
	case 1:
		if len(m.models.providers) == 0 {
			b.WriteString(tuiDimStyle.Render("  No native or custom providers configured.") + "\n")
		}
		height := max(3, m.height-10)
		start := max(0, m.models.providerCursor-height+1)
		end := min(len(m.models.providers), start+height)
		for i := start; i < end; i++ {
			provider := m.models.providers[i]
			line := fmt.Sprintf("%s  (%d models)", provider.display, len(provider.models))
			if i == m.models.providerCursor {
				b.WriteString(tuiCursorStyle.Render("  "+tuiCursor) + " " + tuiSelectedItemStyle.Render(line) + "\n")
			} else {
				b.WriteString("    " + line + "\n")
			}
		}
	case 2:
		provider := m.models.providers[m.models.providerCursor]
		b.WriteString(tuiDimStyle.Render("  "+provider.provider) + "\n")
		b.WriteString("  Filter: " + m.models.filter.View() + "\n\n")
		models := m.filteredModels()
		if len(models) == 0 {
			b.WriteString(tuiDimStyle.Render("  No models match. Type to change the filter, or Esc.") + "\n")
		}
		height := max(3, m.height-13)
		start := max(0, m.models.modelCursor-height+1)
		end := min(len(models), start+height)
		for i := start; i < end; i++ {
			if i == m.models.modelCursor {
				b.WriteString(tuiCursorStyle.Render("  "+tuiCursor) + " " + tuiSelectedItemStyle.Render(models[i]) + "\n")
			} else {
				b.WriteString("    " + models[i] + "\n")
			}
		}
	case 3:
		if m.models.loading {
			b.WriteString(tuiDimStyle.Render("  Loading Pi catalog...") + "\n")
		} else if m.models.err != "" {
			b.WriteString(tuiErrorStyle.Render("  "+m.models.err) + "\n")
			if m.models.picker != nil {
				b.WriteString(tuiDimStyle.Render("  Showing the previously loaded catalog.") + "\n\n")
				b.WriteString(m.models.picker.View().Content)
				b.WriteString("\n" + tuiHelpStyle.Render("  Enter Retry  Esc Back") + "\n")
				return b.String()
			}
			b.WriteString("\n" + tuiHelpStyle.Render("  Enter Retry  Esc Back") + "\n")
			return b.String()
		} else if m.models.picker != nil {
			b.WriteString(m.embeddedPickerView(6))
		}
	case 4:
		b.WriteString("  Provider: " + m.models.choice.provider + "\n")
		b.WriteString("  Model:    " + m.models.choice.model + "\n")
		if saved := m.savedEffortFor(m.models.choice.provider, m.models.choice.model); saved != "" {
			b.WriteString("  Saved effort: " + saved + "\n")
		} else {
			b.WriteString(tuiDimStyle.Render("  Saved effort: provider default") + "\n")
		}
		if m.models.choice.pi {
			if levels := llm.SupportedModelEfforts(m.models.choice.thinking); len(levels) > 0 {
				b.WriteString("  Thinking levels: " + strings.Join(levels, ", ") + "\n")
			} else if m.models.choice.piCatalogOK {
				b.WriteString(tuiDimStyle.Render("  Thinking levels: none declared") + "\n")
			} else {
				b.WriteString(tuiDimStyle.Render("  Thinking levels: unverified (manual model ID)") + "\n")
			}
		}
		b.WriteString("\n")
		for i, action := range m.modelActions() {
			if i == m.models.detailCursor {
				b.WriteString(tuiCursorStyle.Render("  "+tuiCursor) + " " + tuiSelectedItemStyle.Render(action) + "\n")
			} else {
				b.WriteString("    " + action + "\n")
			}
		}
	case 5:
		b.WriteString("  " + m.models.choice.provider + " / " + m.models.choice.model + "\n\n")
		for i, level := range m.models.effortChoices {
			if i == m.models.effortCursor {
				b.WriteString(tuiCursorStyle.Render("  "+tuiCursor) + " " + tuiSelectedItemStyle.Render(level) + "\n")
			} else {
				b.WriteString("    " + level + "\n")
			}
		}
		b.WriteString("\n" + tuiHelpStyle.Render("  ↑/↓ Select  Enter Save  Esc Back") + "\n")
		return b.String()
	}
	switch m.models.sub {
	case 0:
		b.WriteString("\n" + tuiHelpStyle.Render("  ↑/↓ Select  Enter Open  Esc Back") + "\n")
	case 1:
		b.WriteString("\n" + tuiHelpStyle.Render("  ↑/↓ Select  Enter Open  Esc Back") + "\n")
	case 2:
		if m.models.err != "" {
			b.WriteString(tuiErrorStyle.Render("  "+m.models.err) + "\n")
		}
		b.WriteString("\n" + tuiHelpStyle.Render("  Type to filter  ↑/↓ Select  Enter Choose  Esc Back") + "\n")
	case 3:
		b.WriteString("\n" + tuiHelpStyle.Render("  ↑/↓ Select  Enter Open  Esc Back") + "\n")
	case 4:
		b.WriteString("\n" + tuiHelpStyle.Render("  ↑/↓ Select  Enter Run  Esc Back  (Test/Save never change the default unless chosen)") + "\n")
	}
	return b.String()
}

func (m *wbModel) viewOutput() string {
	if m.output == nil {
		return ""
	}
	var b strings.Builder
	b.WriteString("\n" + tuiTitleStyle.Render("  "+m.output.title) + "\n")
	if m.output.path != "" {
		b.WriteString(tuiDimStyle.Render("  "+m.output.path) + "\n")
	}
	if m.output.artifact != nil && m.output.artifact.runErr != nil {
		b.WriteString(tuiErrorStyle.Render("  Command failed; this file was still published.") + "\n")
	}
	if m.output.truncated {
		b.WriteString(tuiDimStyle.Render("  Preview truncated — Save as saves the full file.") + "\n")
	}
	for _, notice := range m.output.notices {
		b.WriteString(tuiDimStyle.Render("  "+notice) + "\n")
	}
	b.WriteString("\n")
	lines := strings.Split(m.output.content, "\n")
	height := max(5, m.height-10)
	start := m.output.offset
	if start > len(lines)-1 {
		start = max(0, len(lines)-1)
	}
	end := min(len(lines), start+height)
	for _, line := range lines[start:end] {
		b.WriteString("  " + line + "\n")
	}
	if end < len(lines) {
		b.WriteString(tuiDimStyle.Render(fmt.Sprintf("  ... %d more line(s)", len(lines)-end)) + "\n")
	}
	help := "  ↑/↓ PgUp/PgDn Scroll  g/G Top/Bottom  Esc Back"
	if m.output.artifact != nil {
		help += "  s Save as"
		if m.output.artifact.isHTML() {
			help += "  o Open in browser"
		}
	}
	b.WriteString("\n" + tuiHelpStyle.Render(help) + "\n")
	return b.String()
}

func (m *wbModel) viewSave() string {
	if m.save == nil {
		return ""
	}
	var b strings.Builder
	b.WriteString("\n" + tuiTitleStyle.Render("  Save report as") + "\n")
	b.WriteString(tuiDimStyle.Render("  Source: "+m.save.artifact.path) + "\n\n")
	b.WriteString("  Destination: " + m.save.input.View() + "\n")
	if m.save.confirm {
		b.WriteString(tuiErrorStyle.Render("  The destination exists. Press y to replace it, n or Esc to go back.") + "\n")
	}
	if m.save.err != "" {
		b.WriteString(tuiErrorStyle.Render("  "+m.save.err) + "\n")
	}
	b.WriteString("\n" + tuiHelpStyle.Render("  Enter Save  Esc Back") + "\n")
	return b.String()
}

func (m *wbModel) viewReports() string {
	var b strings.Builder
	b.WriteString("\n" + tuiTitleStyle.Render("  Reports") + "\n\n")
	if len(m.artifacts) == 0 {
		b.WriteString(tuiDimStyle.Render("  Nothing produced in this workbench session yet.") + "\n")
	} else {
		b.WriteString(tuiDimStyle.Render("  This run (newest first)") + "\n")
		for i, artifact := range m.artifacts {
			line := artifact.label + "  " + artifact.path
			if i == m.reports {
				b.WriteString(tuiCursorStyle.Render("  "+tuiCursor) + " " + tuiSelectedItemStyle.Render(line) + "\n")
			} else {
				b.WriteString("    " + line + "\n")
			}
		}
	}
	entry := len(m.artifacts)
	if entry == m.reports {
		b.WriteString(tuiCursorStyle.Render("  "+tuiCursor) + " " + tuiSelectedItemStyle.Render("Export saved session...") + "\n")
	} else {
		b.WriteString("    Export saved session...\n")
	}
	b.WriteString("\n" + tuiHelpStyle.Render("  ↑/↓ Select  Enter Open  Esc Back") + "\n")
	return b.String()
}

func (m *wbModel) viewConfigSet() string {
	if m.configSet == nil {
		return ""
	}
	var b strings.Builder
	b.WriteString("\n" + tuiTitleStyle.Render("  Set configuration value") + "\n\n")
	b.WriteString("  Key:   " + m.configSet.key.View() + "\n")
	b.WriteString("  Value: " + m.configSet.value.View() + "\n")
	if m.configSet.secret {
		b.WriteString(tuiDimStyle.Render("  This value is masked; it is saved in-process and never passed to a child process.") + "\n")
	}
	b.WriteString("\n" + tuiHelpStyle.Render("  Tab Move  Ctrl+S Save  Esc Back") + "\n")
	return b.String()
}

func (m *wbModel) viewConfirm() string {
	var b strings.Builder
	b.WriteString("\n" + tuiTitleStyle.Render("  Confirm") + "\n\n")
	if m.confirm != nil {
		b.WriteString("  " + m.confirm.message + "\n")
		b.WriteString(tuiDimStyle.Render("  ocr "+strings.Join(m.confirm.action.args, " ")) + "\n")
	}
	b.WriteString("\n" + tuiHelpStyle.Render("  y Confirm  n/Esc Cancel (default)") + "\n")
	return b.String()
}

// --- TUI entry points ---

func isInteractiveTerminal(in io.Reader, out io.Writer) bool {
	if strings.EqualFold(os.Getenv("TERM"), "dumb") {
		return false
	}
	inFile, ok := in.(*os.File)
	if !ok || !xterm.IsTerminal(inFile.Fd()) {
		return false
	}
	outFile, ok := out.(*os.File)
	return ok && xterm.IsTerminal(outFile.Fd())
}

// runWorkbenchForCommand validates the terminal before starting the UI, so
// redirected stdin or stdout keeps every command script-safe.
func runWorkbenchForCommand(cmd *cobra.Command) error {
	in, out := cmd.InOrStdin(), cmd.OutOrStdout()
	if !isInteractiveTerminal(in, out) {
		return errors.New("tui requires an interactive terminal")
	}
	parent := cmd.Context()
	if parent == nil {
		parent = context.Background()
	}
	return runWorkbench(parent, in, out)
}

func runWorkbench(ctx context.Context, in io.Reader, out io.Writer) error {
	exe, err := os.Executable()
	if err != nil {
		return fmt.Errorf("locate the ocr executable: %w", err)
	}
	cwd, err := os.Getwd()
	if err != nil {
		return fmt.Errorf("determine the working directory: %w", err)
	}
	program := tea.NewProgram(newWorkbench(ctx, exe, cwd),
		tea.WithContext(ctx), tea.WithInput(in), tea.WithOutput(out))
	_, err = program.Run()
	return err
}

var tuiCmd = &cobra.Command{
	Use:   "tui",
	Short: "Open the interactive OCR workbench",
	Long: `Open the interactive workbench: review, scan, sessions, model setup,
connectivity tests, and reports in one terminal screen.

Commands keep working exactly as before; the workbench runs the same OCR
operations in a subprocess and never uses a shell.`,
	Args: cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		return runWorkbenchForCommand(cmd)
	},
}

func init() {
	rootCmd.AddCommand(tuiCmd)
}
