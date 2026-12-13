// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 alibaba/open-code-review Contributors

package main

import (
	"bytes"
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/alibaba/open-code-review/internal/llm/pibridge"
	"github.com/alibaba/open-code-review/internal/session"
)

func TestWorkbenchRendersEveryPage(t *testing.T) {
	m := testWorkbench(t)
	if content := m.View().Content; !strings.Contains(content, "OCR workbench") {
		t.Errorf("home view = %q", content)
	}
	m = openWorkbenchOp(t, m, "review")
	if content := m.View().Content; !strings.Contains(content, "Review changes") || !strings.Contains(content, "--repo") {
		t.Errorf("review view = %q", content)
	}
	m.form.target = wbTargetCommit
	if content := m.View().Content; !strings.Contains(content, "Commit") {
		t.Errorf("commit view = %q", content)
	}
	m.form.target = wbTargetRange
	if content := m.View().Content; !strings.Contains(content, "From") {
		t.Errorf("range view = %q", content)
	}
	m.form.advanced = true
	if content := m.View().Content; !strings.Contains(content, "--analysis") {
		t.Errorf("advanced view = %q", content)
	}
	if index := formRowForFlag(m.form, "provider"); index >= 0 {
		row := m.form.rows()[index]
		m.form.cursor = index
		m.form.editing = true
		m.form.editRow = index
		m.form.editingT = &m.form.flags[row.flagIdx].input
	}

	m.page = wbPageSearch
	m.search = newWBSearch(m.ops, wbPageHome, "Search")
	if content := m.View().Content; !strings.Contains(content, "Search") {
		t.Errorf("search view = %q", content)
	}
	m.search.query.SetValue("zzzz")
	m.search.refresh(m.ops)
	if content := m.View().Content; !strings.Contains(content, "No matching") {
		t.Errorf("empty search view = %q", content)
	}

	m.page = wbPageSessions
	m.sessions.loading = true
	if content := m.View().Content; !strings.Contains(content, "Loading") {
		t.Errorf("loading sessions = %q", content)
	}
	m.sessions.loading = false
	m.sessions.items = []session.Summary{{SessionID: "s1", GitBranch: "main", Model: "m"}}
	m.sessions.err = ""
	if content := m.View().Content; !strings.Contains(content, "s1") {
		t.Errorf("sessions list = %q", content)
	}
	m.sessions.items = nil
	if content := m.View().Content; !strings.Contains(content, "No sessions") {
		t.Errorf("empty sessions = %q", content)
	}
	m.sessions.err = "boom"
	if content := m.View().Content; !strings.Contains(content, "boom") {
		t.Errorf("sessions error = %q", content)
	}

	m.page = wbPageProviders
	if content := m.View().Content; !strings.Contains(content, "Providers & models") {
		t.Errorf("providers = %q", content)
	}

	m.page = wbPageReports
	if content := m.View().Content; !strings.Contains(content, "Reports") {
		t.Errorf("reports = %q", content)
	}
	m.artifacts = []wbArtifact{{path: "/tmp/a", label: "Review"}}
	m.reports = 0
	if content := m.View().Content; !strings.Contains(content, "Review") {
		t.Errorf("reports list = %q", content)
	}

	m.page = wbPageConfigSet
	m.configSet = newWBConfigSet()
	m.configSet.key.SetValue("providers.openai.api_key")
	if content := m.View().Content; !strings.Contains(content, "masked") {
		t.Errorf("config set = %q", content)
	}

	m.page = wbPageConfirm
	m.confirm = &wbConfirm{action: wbAction{label: "Delete", args: []string{"session", "rm", "s1"}}, message: "Delete it"}
	if content := m.View().Content; !strings.Contains(content, "Delete it") || !strings.Contains(content, "session rm s1") {
		t.Errorf("confirm = %q", content)
	}

	m.page = wbPageSave
	m.save = newWBSave(m.cwd, &wbArtifact{path: "/tmp/a", label: "Review"})
	if content := m.View().Content; !strings.Contains(content, "Save report as") {
		t.Errorf("save = %q", content)
	}
	m.save.confirm = true
	m.save.err = "boom"
	if content := m.View().Content; !strings.Contains(content, "Press y") || !strings.Contains(content, "boom") {
		t.Errorf("save confirm = %q", content)
	}

	m.page = wbPageOutput
	m.output = &wbOutput{title: "Report", content: "line1\nline2", path: "/tmp/x", returnPage: wbPageHome, truncated: true, artifact: &wbArtifact{path: "/tmp/x.html", format: "html"}}
	m.output.artifact.runErr = errors.New("failed")
	if content := m.View().Content; !strings.Contains(content, "line1") || !strings.Contains(content, "truncated") || !strings.Contains(content, "failed") {
		t.Errorf("output = %q", content)
	}
	m.output = nil
	_ = m.View()
	m.busy = true
	m.status = "note"
	if content := m.View().Content; !strings.Contains(content, "note") || !strings.Contains(content, "Running") {
		t.Errorf("status = %q", content)
	}
}

func TestWorkbenchModelKeys(t *testing.T) {
	m := testWorkbench(t)
	m.page = wbPageModels
	m.models = newWBModels()
	m.models.providers = []wbModelProvider{{provider: "openai", display: "OpenAI", models: []string{"a", "b"}}}
	m.models.sub = 1
	m, _ = wbSend(t, m, wbDown())
	m, _ = wbSend(t, m, wbUp())
	m, _ = wbSend(t, m, wbEnter())
	if m.models.sub != 2 {
		t.Fatalf("model list = %d", m.models.sub)
	}
	m, _ = wbSend(t, m, wbRune('a'))
	if m.models.filter.Value() != "a" {
		t.Errorf("filter = %q", m.models.filter.Value())
	}
	m, _ = wbSend(t, m, wbUp())
	m, _ = wbSend(t, m, wbDown())
	m, _ = wbSend(t, m, wbEnter())
	if m.models.sub != 4 || m.models.choice.model != "a" {
		t.Fatalf("choice = %d %+v", m.models.sub, m.models.choice)
	}
	m.models.sub = 4
	m.models.detailCursor = len(m.modelActions()) - 1
	m, _ = wbSend(t, m, wbEnter())
	if m.models.sub != 0 {
		t.Errorf("Back action = %d", m.models.sub)
	}

	m.models.sub = 2
	m.models.filter.SetValue("nope")
	m, _ = wbSend(t, m, wbEsc())
	if m.models.filter.Value() != "" || m.models.sub != 2 {
		t.Errorf("first Esc = %q/%d", m.models.filter.Value(), m.models.sub)
	}
	m, _ = wbSend(t, m, wbEsc())
	if m.models.sub != 1 {
		t.Errorf("second Esc = %d", m.models.sub)
	}
	m, _ = wbSend(t, m, wbEsc())
	if m.models.sub != 0 {
		t.Errorf("third Esc = %d", m.models.sub)
	}
	m, _ = wbSend(t, m, wbEsc())
	if m.page != wbPageProviders {
		t.Errorf("Esc page = %v", m.page)
	}
}

func TestWorkbenchProviderMenu(t *testing.T) {
	m := testWorkbench(t)
	m.page = wbPageProviders
	for i := range wbProviderItems {
		m.providers.cursor = i
		m.page = wbPageProviders
		m, _ = wbSend(t, m, wbEnter())
		if m.busy {
			m.cancelAction()
		}
		if m.page == wbPageConfigSet {
			m.configSet = nil
			m.page = wbPageProviders
		}
	}
	m.providers.cursor = 0
	m.page = wbPageProviders
	m, _ = wbSend(t, m, wbDown())
	m, _ = wbSend(t, m, wbUp())
	if m.providers.cursor != 0 {
		t.Errorf("cursor = %d", m.providers.cursor)
	}
	// Pi and ChatGPT search pages filter by a seed query.
	m.providers.cursor = 6
	m, _ = wbSend(t, m, wbEnter())
	if m.page != wbPageSearch || !strings.Contains(strings.ToLower(m.search.query.Value()), "pi") {
		t.Errorf("Pi search page=%v query=%q", m.page, m.search.query.Value())
	}
	m.page = wbPageProviders
	m.providers.cursor = 7
	m, _ = wbSend(t, m, wbEnter())
	if m.page != wbPageSearch || m.search.query.Value() != "auth" {
		t.Errorf("auth search page=%v query=%q", m.page, m.search.query.Value())
	}
}

func TestWorkbenchOutputKeys(t *testing.T) {
	m := testWorkbench(t)
	path := filepath.Join(t.TempDir(), "report.txt")
	if err := os.WriteFile(path, []byte("a\nb\nc"), 0o600); err != nil {
		t.Fatal(err)
	}
	m.artifacts = []wbArtifact{{path: path, label: "Review", format: "text"}}
	m.openArtifact(&m.artifacts[0], wbPageReports)
	if m.page != wbPageOutput {
		t.Fatalf("page = %v", m.page)
	}
	for _, key := range []tea.KeyPressMsg{
		wbDown(), wbDown(), wbUp(), {Code: tea.KeyPgDown}, {Code: tea.KeyPgUp},
		wbRune('g'), wbRune('G'),
	} {
		m, _ = wbSend(t, m, key)
	}
	m, _ = wbSend(t, m, wbRune('s'))
	if m.page != wbPageSave {
		t.Fatalf("save page = %v", m.page)
	}
	m, _ = wbSend(t, m, wbEsc())
	if m.page != wbPageOutput {
		t.Errorf("save Esc page = %v", m.page)
	}
	m, _ = wbSend(t, m, wbEsc())
	if m.page != wbPageReports {
		t.Errorf("output Esc page = %v", m.page)
	}

	html := filepath.Join(t.TempDir(), "report.html")
	if err := os.WriteFile(html, []byte("<html>"), 0o600); err != nil {
		t.Fatal(err)
	}
	old := openReportInBrowser
	t.Cleanup(func() { openReportInBrowser = old })
	called := ""
	openReportInBrowser = func(path string) error {
		called = path
		return nil
	}
	m.artifacts = append(m.artifacts, wbArtifact{path: html, label: "Export", format: "html"})
	m.openArtifact(&m.artifacts[len(m.artifacts)-1], wbPageReports)
	m, _ = wbSend(t, m, wbRune('o'))
	if called != html || !strings.Contains(m.status, "Browser open requested") {
		t.Errorf("open = %q status=%q", called, m.status)
	}
	openReportInBrowser = func(string) error { return errors.New("no browser") }
	m, _ = wbSend(t, m, wbRune('o'))
	if !strings.Contains(m.status, "no browser") {
		t.Errorf("failure status = %q", m.status)
	}
	m.artifacts = nil
	m.openArtifact(&wbArtifact{path: filepath.Join(t.TempDir(), "missing")}, wbPageReports)
	if !strings.Contains(m.status, "open report") {
		t.Errorf("missing artifact status = %q", m.status)
	}
}

func TestWorkbenchPasteRouting(t *testing.T) {
	m := openWorkbenchOp(t, testWorkbench(t), "review")
	index := formRowForFlag(m.form, "repo")
	m.form.cursor = index
	m, _ = wbSend(t, m, wbEnter())
	m, _ = wbSend(t, m, tea.PasteMsg{Content: "paste"})
	m, _ = wbSend(t, m, wbEnter())
	if !strings.Contains(m.form.flagValue("repo"), "paste") {
		t.Errorf("repo = %q", m.form.flagValue("repo"))
	}

	m.page = wbPageSearch
	m.search = newWBSearch(m.ops, wbPageHome, "Search")
	m, _ = wbSend(t, m, tea.PasteMsg{Content: "pi"})
	if m.search.query.Value() != "pi" || len(m.search.results) == 0 {
		t.Errorf("search = %q results=%d", m.search.query.Value(), len(m.search.results))
	}

	m.page = wbPageSessions
	m.sessions.focus = 1
	m.sessions.focusInputs(m.sessions.inputs())
	m, _ = wbSend(t, m, tea.PasteMsg{Content: "repo"})
	if !strings.Contains(m.sessions.repo.Value(), "repo") {
		t.Errorf("repo = %q", m.sessions.repo.Value())
	}
	m.sessions.focus = 0

	m.page = wbPageConfigSet
	m.configSet = newWBConfigSet()
	m, _ = wbSend(t, m, tea.PasteMsg{Content: "key"})
	if !strings.Contains(m.configSet.key.Value(), "key") {
		t.Errorf("key = %q", m.configSet.key.Value())
	}

	m.page = wbPageSave
	m.save = newWBSave(m.cwd, &wbArtifact{path: "/tmp/a"})
	m, _ = wbSend(t, m, tea.PasteMsg{Content: "x"})
	if !strings.Contains(m.save.input.Value(), "x") {
		t.Errorf("save input = %q", m.save.input.Value())
	}
	m.save.confirm = true
	m, _ = wbSend(t, m, tea.PasteMsg{Content: "x"})
	if strings.HasSuffix(m.save.input.Value(), "xx") {
		t.Error("paste modified a confirming destination")
	}

	m.page = wbPageModels
	m.models = newWBModels()
	m.models.sub = 2
	m.models.providers = []wbModelProvider{{provider: "p", models: []string{"model"}}}
	m.models.filter.Focus()
	m, _ = wbSend(t, m, tea.PasteMsg{Content: "model"})
	if m.models.filter.Value() != "model" {
		t.Errorf("model filter = %q", m.models.filter.Value())
	}
}

func TestWorkbenchConfigSetErrors(t *testing.T) {
	m := testWorkbench(t)
	m.configSet = newWBConfigSet()
	m.page = wbPageConfigSet
	m, _ = wbSend(t, m, wbCtrl('s'))
	if !strings.Contains(m.status, "key is required") {
		t.Errorf("empty key status = %q", m.status)
	}
	m.configSet.key.SetValue("bogus.key")
	m.configSet.value.SetValue("secret")
	m, _ = wbSend(t, m, wbCtrl('s'))
	if !strings.Contains(m.status, "failed") || strings.Contains(m.status, "secret") {
		t.Errorf("failure status = %q", m.status)
	}
	if m.configSet.value.Value() != "" {
		t.Error("failed value was not cleared")
	}
	m, _ = wbSend(t, m, wbTab())
	m, _ = wbSend(t, m, wbTab())
	if m.configSet.focus != 0 {
		t.Errorf("focus = %d", m.configSet.focus)
	}
}

func TestWorkbenchSessionKeysAndFocus(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("uses a POSIX shell script")
	}
	m := testWorkbench(t)
	m.page = wbPageSessions
	m.sessions.items = []session.Summary{{SessionID: "s1", ReviewMode: "workspace"}, {SessionID: "s2", ReviewMode: "workspace"}}
	m.page = wbPageSessions
	m.sessions.cursor = 0
	for _, key := range []tea.KeyPressMsg{wbDown(), wbUp()} {
		m, _ = wbSend(t, m, key)
	}
	m, _ = wbSend(t, m, wbRune('R'))
	if m.page != wbPageOp || m.form.op.path != "review" {
		t.Errorf("resume page=%v op=%v", m.page, m.form.op.path)
	}

	m.page = wbPageSessions
	m.sessions.items = nil
	m, _ = wbSend(t, m, wbRune('s'))
	if !strings.Contains(m.status, "session id is required") {
		t.Errorf("show status = %q", m.status)
	}
	m.sessions.items = []session.Summary{{SessionID: "s1"}}
	m.sessions.compare.SetValue("")
	m, _ = wbSend(t, m, wbRune('d'))
	if !strings.Contains(m.status, "second session id") {
		t.Errorf("compare status = %q", m.status)
	}
	m.sessions.compare.SetValue("s2")
	m.exe = writeFakeExecutable(t, `printf '%s' "$*"`)
	m, cmd := wbSend(t, m, wbRune('d'))
	if cmd == nil {
		t.Fatal("compare produced no command")
	}
	msg := cmd().(wbActionResultMsg)
	if !strings.Contains(msg.output, "session compare s1 s2") {
		t.Errorf("compare output = %q", msg.output)
	}
	m, _ = wbSend(t, m, msg)
	m.page = wbPageSessions

	m.sessions.focus = 4
	m.sessions.focusInputs(m.sessions.inputs())
	m, _ = wbSend(t, m, wbEnter())
	if !m.busy {
		t.Error("Enter in the id field did not reload")
	}
	m.cancelAction()
	m.sessions.focus = 5
	m.sessions.focusInputs(m.sessions.inputs())
	m, _ = wbSend(t, m, wbRune('x'))
	if !strings.HasSuffix(m.sessions.compare.Value(), "x") {
		t.Errorf("compare = %q", m.sessions.compare.Value())
	}
}

func TestWorkbenchSaveKeyEditing(t *testing.T) {
	m := testWorkbench(t)
	path := filepath.Join(t.TempDir(), "report.txt")
	if err := os.WriteFile(path, []byte("body"), 0o600); err != nil {
		t.Fatal(err)
	}
	m.save = newWBSave(m.cwd, &wbArtifact{path: path})
	m.page = wbPageSave
	m.save.input.SetValue("")
	m, _ = wbSend(t, m, wbRune('a'))
	if m.save.input.Value() != "a" {
		t.Errorf("save input = %q", m.save.input.Value())
	}
	m, _ = wbSend(t, m, wbEsc())
	if m.save != nil || m.page != wbPageOutput {
		t.Errorf("save Esc = %v/%v", m.save, m.page)
	}
}

func TestWorkbenchActionResultBranches(t *testing.T) {
	m := testWorkbench(t)
	m.page = wbPageProviders
	m, _ = wbSend(t, m, wbActionResultMsg{seq: m.seq, action: wbAction{label: "Probe", mode: wbCapture}, output: ""})
	if !strings.Contains(m.status, "finished") {
		t.Errorf("empty success status = %q", m.status)
	}
	m.page = wbPageProviders
	m, _ = wbSend(t, m, wbActionResultMsg{seq: m.seq, action: wbAction{label: "Probe"}, err: errors.New("boom")})
	if m.page != wbPageOutput || !strings.Contains(m.output.content, "boom") {
		t.Errorf("error result = %v %+v", m.page, m.output)
	}
	m.page = wbPageProviders
	m, _ = wbSend(t, m, wbActionResultMsg{seq: m.seq, action: wbAction{label: "Probe", showOutput: true}, output: "out"})
	if m.output.returnPage != wbPageProviders {
		t.Errorf("return page = %v", m.output.returnPage)
	}
	m.page = wbPageHome
	m, _ = wbSend(t, m, wbActionResultMsg{seq: m.seq, action: wbAction{label: "Probe"}, output: ""})
	if m.page != wbPageHome {
		t.Errorf("home result page = %v", m.page)
	}
}

func TestWorkbenchStartActionFailures(t *testing.T) {
	m := testWorkbench(t)
	cmd := m.startAction(wbAction{label: "Spool", mode: wbCapture, stdoutPath: filepath.Join(t.TempDir(), "missing", "out")})
	if cmd != nil {
		msg := cmd().(wbActionResultMsg)
		if msg.err == nil {
			t.Errorf("missing spool dir produced no error: %+v", msg)
		}
	}
	m.busy = false
	m2 := testWorkbench(t)
	if cmd := m2.startAction(wbAction{label: "Terminal", mode: wbTerminal, stdoutPath: filepath.Join(t.TempDir(), "missing", "out")}); cmd != nil {
		t.Error("terminal spool failure returned a command")
	}
}

func TestWorkbenchBackNavigation(t *testing.T) {
	m := testWorkbench(t)
	m.output = &wbOutput{returnPage: wbPageReports}
	m.page = wbPageOutput
	m, _ = wbSend(t, m, wbEsc())
	if m.page != wbPageReports {
		t.Errorf("output back = %v", m.page)
	}
	m.page = wbPageSave
	m.save = newWBSave(m.cwd, &wbArtifact{path: "/tmp/a"})
	m, _ = wbSend(t, m, wbEsc())
	if m.page != wbPageOutput {
		t.Errorf("save back = %v", m.page)
	}
	m.confirm = &wbConfirm{returnPage: wbPageSessions}
	m.page = wbPageConfirm
	m, _ = wbSend(t, m, wbEsc())
	if m.page != wbPageSessions {
		t.Errorf("confirm back = %v", m.page)
	}
	m.confirm = nil
	m.page = wbPageConfirm
	m, _ = wbSend(t, m, wbEsc())
	if m.page != wbPageHome {
		t.Errorf("nil confirm back = %v", m.page)
	}
	m.page = wbPageConfirm
	m, _ = wbSend(t, m, wbRune('y'))
	if m.page != wbPageHome {
		t.Errorf("nil confirm y = %v", m.page)
	}
	m.page = wbPageSave
	m.save = nil
	_ = m.View()
	m, _ = wbSend(t, m, wbRune('x'))
	if m.page != wbPageOutput {
		t.Errorf("nil save = %v", m.page)
	}
	m.page = wbPageModels
	m.models = newWBModels()
	m.models.sub = 0
	m, _ = wbSend(t, m, wbEsc())
	if m.page != wbPageProviders {
		t.Errorf("model back = %v", m.page)
	}
	m.page = wbPageHome
	m, cmd := wbSend(t, m, wbCtrl('c'))
	if cmd == nil {
		t.Error("Ctrl+C at home did not quit")
	}
}

func TestWorkbenchCancelAndCleanup(t *testing.T) {
	m := testWorkbench(t)
	path, err := tempReportPath("json")
	if err != nil {
		t.Fatal(err)
	}
	m.pending[path] = true
	m.cleanupPending()
	if _, err := os.Stat(filepath.Dir(path)); !os.IsNotExist(err) {
		t.Errorf("temp dir survived: %v", err)
	}
	_, cancel := context.WithCancel(context.Background())
	m.cancel = cancel
	m.busy = true
	m.sessions.loading = true
	m.models.loading = true
	m.cancelAction()
	if m.busy || m.sessions.loading || m.models.loading {
		t.Error("cancel did not clear loading state")
	}
	if !strings.Contains(m.status, "Cancelled") {
		t.Errorf("status = %q", m.status)
	}
}

func TestWorkbenchCatalogLoadingKeys(t *testing.T) {
	m := testWorkbench(t)
	m.page = wbPageModels
	m.models.sub = 3
	m.models.loading = true
	m, _ = wbSend(t, m, wbEsc())
	if m.busy {
		t.Error("Esc did not cancel the catalog load")
	}
	m.models.loading = false
	m.models.picker = nil
	m, cmd := wbSend(t, m, wbEsc())
	if m.models.sub != 0 || cmd != nil {
		t.Errorf("picker nil Esc = %d", m.models.sub)
	}
	m.models.sub = 3
	m.busy = true
	m2 := testWorkbench(t)
	m2.models = newWBModels()
	m2.models.sub = 3
	m2.busy = true
	msg := wbCatalogMsg{seq: m2.seq, catalog: []pibridge.CatalogEntry{{Provider: pibridge.Provider{ID: "p"}, Models: []pibridge.Model{{ID: "m"}}}}}
	m2, _ = wbSend(t, m2, msg)
	if m2.models.sub != 3 || m2.models.picker == nil {
		t.Errorf("catalog install = %d/%v", m2.models.sub, m2.models.picker)
	}
}

func TestWorkbenchSearchEmptyAndNonKey(t *testing.T) {
	m := testWorkbench(t)
	m.page = wbPageSearch
	m.search = newWBSearch(m.ops, wbPageHome, "Search")
	m.search.results = nil
	m, _ = wbSend(t, m, wbEnter())
	if m.page != wbPageSearch {
		t.Errorf("empty Enter page = %v", m.page)
	}
	m, _ = wbSend(t, m, wbUp())
	m, _ = wbSend(t, m, wbDown())
	m, _ = wbSend(t, m, tea.WindowSizeMsg{Width: 60, Height: 18})
	if m.width != 60 || m.height != 18 {
		t.Errorf("size = %dx%d", m.width, m.height)
	}
}

func TestWorkbenchSessionSummaryAndSelection(t *testing.T) {
	m := testWorkbench(t)
	m.sessions.items = []session.Summary{{SessionID: "s1"}}
	m.sessions.cursor = 0
	if got := m.sessions.selectedID(); got != "s1" {
		t.Errorf("selected ID = %q", got)
	}
	if _, ok := m.sessions.selected(); !ok {
		t.Error("selected summary missing")
	}
	m.sessions.cursor = 9
	if got := m.sessions.selectedID(); got != "" {
		t.Errorf("out-of-range ID = %q", got)
	}
	if _, ok := m.sessions.selected(); ok {
		t.Error("out-of-range summary reported")
	}
}

func TestWorkbenchFormViewAndHelpers(t *testing.T) {
	m := testWorkbench(t)
	form := newWBOpForm(mustOperation(t, "review"), "/repo")
	m.form = form
	form.setFlag("provider", "p")
	form.setFlag("commit", "abc")
	form.clearFlag("commit")
	form.setFlag("model-effort", "high")
	form.setPositional(99, "x")
	_ = form.positional(99)
	form.addPositional(99, "x")
	form.startEdit(wbRow{kind: wbRowTarget})
	form.commitEdit()
	form.stopEdit()
	form.updateText(tea.PasteMsg{Content: "x"})
	form.resetCurrent()
	_ = form.flagControl("missing")
	form.clearFlag("missing")
	_ = form.flagVisible(0)
	_ = form.textForRow(wbRow{kind: wbRowFlag, flagIdx: 0})
	_ = form.textForRow(wbRow{kind: wbRowOutputFile})
	_ = form.textForRow(wbRow{kind: wbRowCommit})
	_ = form.textForRow(wbRow{kind: wbRowFrom})
	_ = form.textForRow(wbRow{kind: wbRowTo})
	repeat := newWBOpForm(mustOperation(t, "delegate rule"), "/repo")
	_ = repeat.textForRow(wbRow{kind: wbRowPos, posIdx: 0})
	_ = repeat.textForRow(wbRow{kind: wbRowAddPath, posIdx: 0})
	_ = m.formLine(wbRow{kind: wbRowMore})
	_ = m.formLine(wbRow{kind: wbRowFlag, flagIdx: 0})
	if form.cwd != "/repo" || form.op.path != "review" {
		t.Error("form metadata lost")
	}

	// Output-specific defaults.
	m = openWorkbenchOp(t, testWorkbench(t), "session export")
	m.form.outMode = 1
	m.form.outFile.SetValue("/tmp/no/such/dir/report.html")
	if _, err := m.form.action(); err == nil {
		t.Error("missing output directory was accepted")
	}
	m.form.outMode = 0
	action, err := m.form.action()
	if err != nil {
		t.Fatal(err)
	}
	if !action.tempReport || action.format != "html" {
		t.Errorf("export action = %+v", action)
	}
}

func TestWorkbenchProviderTestConnection(t *testing.T) {
	m := testWorkbench(t)
	if !strings.Contains(m.selectionSummary(), "No provider configured") {
		t.Errorf("summary = %q", m.selectionSummary())
	}
	m.cfg = &Config{Provider: "openai", Model: "gpt-4o", Providers: map[string]ProviderEntry{"openai": {Model: "gpt-4o"}}}
	if got := m.selectionSummary(); !strings.Contains(got, "openai") {
		t.Errorf("summary = %q", got)
	}
	m.cfg = &Config{Provider: "pi:openai", Model: "gpt-5.4"}
	if got := m.selectionSummary(); !strings.Contains(got, "pi:openai") {
		t.Errorf("summary = %q", got)
	}
	m.cfg.Provider = "openai"
	m.cfg.Model = ""
	m.cfg.Providers = map[string]ProviderEntry{"openai": {}}
	if got := m.selectionSummary(); !strings.Contains(got, "openai") {
		t.Errorf("summary = %q", got)
	}
	m.cfgErr = "bad file"
	if got := m.selectionSummary(); !strings.Contains(got, "bad file") {
		t.Errorf("summary = %q", got)
	}
	m.cfg = nil
	if providers := m.nativeProviders(); len(providers) != 0 {
		t.Errorf("nil config providers = %+v", providers)
	}
}

func TestReadWorkbenchReportStripsTerminalControls(t *testing.T) {
	path := filepath.Join(t.TempDir(), "report.txt")
	raw := "\x1b[31mred\x1b[0m\nline\t2\x00\x07\n\x1b]0;title\x07after"
	if err := os.WriteFile(path, []byte(raw), 0o600); err != nil {
		t.Fatal(err)
	}
	got, err := readWorkbenchReport(path)
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	if strings.ContainsRune(got, 0x1b) || strings.ContainsRune(got, 0x00) || strings.ContainsRune(got, 0x07) {
		t.Errorf("control characters survived: %q", got)
	}
	for _, want := range []string{"red", "line\t2", "after"} {
		if !strings.Contains(got, want) {
			t.Errorf("report = %q, missing %q", got, want)
		}
	}
	if _, _, err := readWorkbenchArtifact(nil); err == nil {
		t.Error("nil artifact reported no error")
	}
	if _, _, err := readWorkbenchArtifact(&wbArtifact{path: filepath.Join(t.TempDir(), "missing")}); err == nil {
		t.Error("missing artifact reported no error")
	}
}

func TestResolveWorkbenchDestination(t *testing.T) {
	dir := t.TempDir()
	if _, err := resolveWorkbenchDestination(dir, ""); err == nil {
		t.Error("empty path accepted")
	}
	if _, err := resolveWorkbenchDestination(dir, dir); err == nil {
		t.Error("directory accepted")
	}
	if _, err := resolveWorkbenchDestination(dir, filepath.Join(dir, "missing", "out")); err == nil {
		t.Error("missing parent accepted")
	}
	file := filepath.Join(dir, "out")
	if err := os.WriteFile(file, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	got, err := resolveWorkbenchDestination(dir, "out")
	if err != nil || got != file {
		t.Errorf("resolve = %q, %v", got, err)
	}
	if !publishedArtifact(file, nil) {
		t.Error("existing regular file not recognized")
	}
	if publishedArtifact(dir, nil) {
		t.Error("directory recognized as a published file")
	}
	if err := saveWorkbenchArtifact(filepath.Join(dir, "nope"), file); err == nil {
		t.Error("missing source copied")
	}
}

func TestBareRootWithoutTTYShowsHelp(t *testing.T) {
	rootCmd.SetArgs(nil)
	t.Cleanup(func() { rootCmd.SetArgs(nil) })
	out := captureStdout(t, func() {
		if err := rootCmd.Execute(); err != nil {
			t.Fatalf("root: %v", err)
		}
	})
	if strings.Contains(out, "Review changes") {
		t.Error("bare ocr opened the workbench without a terminal")
	}
	if !strings.Contains(out, "Usage:") {
		t.Errorf("bare ocr output is not help:\n%s", out)
	}
}

func TestTuiRejectsRedirectedTerminal(t *testing.T) {
	tuiCmd.SetIn(strings.NewReader(""))
	tuiCmd.SetOut(&bytes.Buffer{})
	t.Cleanup(func() {
		tuiCmd.SetIn(nil)
		tuiCmd.SetOut(nil)
	})
	err := tuiCmd.RunE(tuiCmd, nil)
	if err == nil || !strings.Contains(err.Error(), "interactive terminal") {
		t.Fatalf("error = %v, want an interactive-terminal error", err)
	}
}

func TestWorkbenchRunWithCanceledContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_ = runWorkbench(ctx, strings.NewReader(""), io.Discard)
}

func TestWorkbenchTerminalSpoolCreatesFile(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("uses a POSIX shell script")
	}
	path := filepath.Join(t.TempDir(), "spool")
	f, err := createWorkbenchSpool(path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.WriteString("x"); err != nil {
		t.Fatal(err)
	}
	_ = f.Close()
	if data, _ := os.ReadFile(path); string(data) != "x" {
		t.Errorf("spool = %q", data)
	}
}

func formRowKind(form *wbOpForm, kind wbRowKind) int {
	for i, row := range form.rows() {
		if row.kind == kind {
			return i
		}
	}
	return -1
}

func TestWorkbenchViewModelStates(t *testing.T) {
	m := testWorkbench(t)
	m.page = wbPageModels
	m.height = 12
	catalog := []pibridge.CatalogEntry{
		{Provider: pibridge.Provider{ID: "openai", Name: "OpenAI", APIKey: true}, Models: []pibridge.Model{
			{ID: "gpt-5", Name: "GPT 5", ThinkingLevels: []string{"low", "high"}},
			{ID: "o3", Name: "o3"},
		}},
	}
	m.models = newWBModels()
	for sub := 0; sub <= 5; sub++ {
		m.models.sub = sub
		m.models.providers = []wbModelProvider{
			{provider: "openai", display: "OpenAI", models: []string{"gpt-5", "o3"}},
			{provider: "custom", display: "Custom", models: []string{"c1"}},
		}
		m.models.providerCursor = 0
		m.models.filter.SetValue("")
		m.models.err = ""
		m.models.loading = false
		m.models.choice = wbModelChoice{provider: "openai", model: "gpt-5"}
		m.models.effortChoices = []string{"default", "high"}
		m.models.catalog = catalog
		switch sub {
		case 1:
			m.models.providers = nil
			if !strings.Contains(m.viewModels(), "No native") {
				t.Error("empty provider state missing")
			}
			m.models.providers = []wbModelProvider{{provider: "p", display: "P", models: nil}}
			for i := 0; i < 20; i++ {
				m.models.providers = append(m.models.providers, wbModelProvider{provider: "p", display: "P", models: nil})
			}
			m.models.providerCursor = 19
		case 2:
			m.models.filter.SetValue("zzz")
			if !strings.Contains(m.viewModels(), "No models match") {
				t.Error("empty filter state missing")
			}
			m.models.filter.SetValue("")
			m.models.err = "catalog stale"
		case 3:
			m.models.loading = true
			if !strings.Contains(m.viewModels(), "Loading Pi catalog") {
				t.Error("loading state missing")
			}
			m.models.loading = false
			m.models.err = "offline"
			if !strings.Contains(m.viewModels(), "offline") {
				t.Error("error state missing")
			}
			picker := newPiModelPicker(catalog, "", "")
			m.models.picker = &picker
			if !strings.Contains(m.viewModels(), "previously loaded catalog") {
				t.Error("cached catalog hint missing")
			}
		case 4:
			m.models.choice = wbModelChoice{provider: "openai", model: "gpt-5", pi: true, thinking: []string{"low"}}
			if !strings.Contains(m.viewModels(), "Thinking levels: low") {
				t.Error("thinking levels missing")
			}
			m.models.choice.thinking = nil
			m.models.choice.piCatalogOK = true
			if !strings.Contains(m.viewModels(), "none declared") {
				t.Error("no thinking levels state missing")
			}
			m.models.choice.piCatalogOK = false
			if !strings.Contains(m.viewModels(), "unverified") {
				t.Error("unverified thinking state missing")
			}
			m.cfg.ModelEfforts = map[string]map[string]string{"openai": {"gpt-5": "high"}}
			content := m.viewModels()
			if !strings.Contains(content, "Saved effort: high") || !strings.Contains(content, "Clear saved reasoning effort") {
				t.Errorf("saved effort state = %q", content)
			}
		}
		if content := m.View().Content; !strings.Contains(content, "Choose a model") {
			t.Errorf("sub %d view = %q", sub, content)
		}
	}
}

func TestWorkbenchBackEveryPage(t *testing.T) {
	m := testWorkbench(t)
	m.search = newWBSearch(m.ops, wbPageProviders, "Search")
	m.page = wbPageSearch
	m, _ = wbSend(t, m, wbEsc())
	if m.page != wbPageProviders {
		t.Errorf("search back = %v", m.page)
	}
	m.page = wbPageOp
	m.form = newWBOpForm(mustOperation(t, "review"), m.cwd)
	m, _ = wbSend(t, m, wbEsc())
	if m.page != wbPageHome {
		t.Errorf("op back = %v", m.page)
	}
	for _, page := range []wbPage{wbPageSessions, wbPageProviders, wbPageReports, wbPageConfigSet} {
		m.page = page
		if page == wbPageConfigSet {
			m.configSet = newWBConfigSet()
		}
		m, _ = wbSend(t, m, wbEsc())
		if m.page != wbPageHome {
			t.Errorf("page %v back = %v", page, m.page)
		}
	}
	m.models = newWBModels()
	m.models.sub = 2
	m.page = wbPageModels
	m, _ = wbSend(t, m, wbEsc())
	if m.models.sub != 1 || m.page != wbPageModels {
		t.Errorf("models back = %v/%v", m.page, m.models.sub)
	}
	m.page = wbPageOutput
	m.output = &wbOutput{returnPage: wbPageReports}
	m, _ = wbSend(t, m, wbEsc())
	if m.page != wbPageReports {
		t.Errorf("output back = %v", m.page)
	}
	m.page = wbPageSave
	m.save = newWBSave(m.cwd, &wbArtifact{path: "/tmp/a"})
	m, _ = wbSend(t, m, wbEsc())
	if m.page != wbPageOutput {
		t.Errorf("save back = %v", m.page)
	}
	m.page = wbPageConfirm
	m.confirm = &wbConfirm{returnPage: wbPageSessions}
	m, _ = wbSend(t, m, wbEsc())
	if m.page != wbPageSessions || m.confirm != nil {
		t.Errorf("confirm back = %v", m.page)
	}
	m.page = wbPageConfirm
	m.confirm = nil
	m, _ = wbSend(t, m, wbEsc())
	if m.page != wbPageHome {
		t.Errorf("empty confirm back = %v", m.page)
	}
	m.page = wbPageHome
	_, cmd := m.back()
	if cmd == nil {
		t.Error("home back did not quit")
	}
}

func TestWorkbenchSearchNavigation(t *testing.T) {
	m := testWorkbench(t)
	m.page = wbPageSearch
	m.search = newWBSearch(m.ops, wbPageHome, "Search")
	m.search.query.SetValue("review")
	m.search.refresh(m.ops)
	if len(m.search.results) == 0 {
		t.Fatal("review search returned no results")
	}
	m, _ = wbSend(t, m, wbDown())
	m, _ = wbSend(t, m, wbUp())
	m, _ = wbSend(t, m, wbEnter())
	if m.page != wbPageOp {
		t.Errorf("search enter page = %v", m.page)
	}
	m.search = newWBSearch(m.ops, wbPageHome, "Search")
	m.search.query.SetValue("zzzz-no-such-operation")
	m.search.refresh(m.ops)
	m.page = wbPageSearch
	m, cmd := wbSend(t, m, wbEnter())
	if cmd != nil || m.page != wbPageSearch {
		t.Errorf("empty search enter = %v/%v", cmd, m.page)
	}
	m, _ = wbSend(t, m, wbRune('p'))
	if !strings.Contains(m.search.query.Value(), "p") {
		t.Errorf("query = %q", m.search.query.Value())
	}
	m.page = wbPageHome
	m.search = nil
	m, _ = wbSend(t, m, wbRune('x'))
	if m.page != wbPageHome {
		t.Errorf("nil search page = %v", m.page)
	}
	m.page = wbPageSearch
	m.search = newWBSearch(m.ops, wbPageProviders, "Search")
	m, _ = wbSend(t, m, wbEsc())
	if m.page != wbPageProviders {
		t.Errorf("search esc = %v", m.page)
	}
}

func TestWorkbenchFormKeyCoverage(t *testing.T) {
	m := openWorkbenchOp(t, testWorkbench(t), "review")
	form := m.form
	form.cursor = 0
	m, _ = wbSend(t, m, tea.KeyPressMsg{Code: tea.KeyLeft})
	if form.target != wbTargetRange {
		t.Errorf("left target = %v", form.target)
	}
	m, _ = wbSend(t, m, wbRight())
	if form.target != wbTargetWorkspace {
		t.Errorf("right target = %v", form.target)
	}
	form.cursor = 1
	m, _ = wbSend(t, m, tea.KeyPressMsg{Code: tea.KeyLeft})
	if form.outMode != 2 {
		t.Errorf("left output = %v", form.outMode)
	}
	m, _ = wbSend(t, m, wbRight())
	if form.outMode != 0 {
		t.Errorf("right output = %v", form.outMode)
	}

	if index := formRowForFlag(form, "preview"); index >= 0 {
		form.cursor = index
		m, _ = wbSend(t, m, wbRight())
		if control := form.flagControl("preview"); control == nil || control.value != "true" {
			t.Errorf("bool cycle = %+v", control)
		}
		m, _ = wbSend(t, m, tea.KeyPressMsg{Code: tea.KeyLeft})
		if control := form.flagControl("preview"); control == nil || control.set {
			t.Errorf("bool cycle back = %+v", control)
		}
	}
	if index := formRowForFlag(form, "format"); index >= 0 {
		form.cursor = index
		m, _ = wbSend(t, m, wbRight())
		if control := form.flagControl("format"); control == nil || !control.set {
			t.Errorf("static cycle = %+v", control)
		}
	}

	if index := formRowForFlag(form, "provider"); index >= 0 {
		form.cursor = index
		m, _ = wbSend(t, m, wbEnter())
		m, _ = wbSend(t, m, wbRune('X'))
		m, _ = wbSend(t, m, wbEsc())
		if form.editing {
			t.Error("Esc left the editor open")
		}
		m, _ = wbSend(t, m, wbEnter())
		m, _ = wbSend(t, m, wbRune('Y'))
		m, _ = wbSend(t, m, wbEnter())
		if form.flagValue("provider") != "Y" {
			t.Errorf("provider = %q", form.flagValue("provider"))
		}
	}

	form.target = wbTargetCommit
	if index := formRowKind(form, wbRowCommit); index >= 0 {
		form.cursor = index
		m, _ = wbSend(t, m, wbEnter())
		m, _ = wbSend(t, m, wbRune('a'))
		m, _ = wbSend(t, m, wbEnter())
		if form.commit.Value() != "a" {
			t.Errorf("commit = %q", form.commit.Value())
		}
	}
	form.target = wbTargetRange
	for _, kind := range []wbRowKind{wbRowFrom, wbRowTo} {
		index := formRowKind(form, kind)
		if index < 0 {
			continue
		}
		form.cursor = index
		m, _ = wbSend(t, m, wbEnter())
		m, _ = wbSend(t, m, wbRune('b'))
		m, _ = wbSend(t, m, wbEnter())
	}
	if form.from.Value() != "b" || form.to.Value() != "b" {
		t.Errorf("from/to = %q/%q", form.from.Value(), form.to.Value())
	}
	form.outMode = 1
	if index := formRowKind(form, wbRowOutputFile); index >= 0 {
		form.cursor = index
		m, _ = wbSend(t, m, wbEnter())
		m, _ = wbSend(t, m, wbRune('r'))
		m, _ = wbSend(t, m, wbEnter())
		if form.outFile.Value() != "r" {
			t.Errorf("out file = %q", form.outFile.Value())
		}
	}

	m, _ = wbSend(t, m, wbRune('a'))
	if !form.advanced {
		t.Error("advanced did not toggle")
	}
	m.exe = writeFakeExecutable(t, "printf 'help'\n")
	m, cmd := wbSend(t, m, wbRune('?'))
	if cmd == nil || !m.busy {
		t.Errorf("help action cmd=%v busy=%v", cmd, m.busy)
	}
	m.cancelAction()
	m.page = wbPageOp
	form.target = wbTargetCommit
	form.commit.SetValue("")
	m, _ = wbSend(t, m, wbCtrl('s'))
	if m.status == "" {
		t.Error("invalid commit produced no status")
	}

	m.page = wbPageOp
	m.form = newWBOpForm(mustOperation(t, "delegate rule"), m.cwd)
	m, _ = wbSend(t, m, wbEnter())
	if !m.form.editing {
		t.Fatal("path row did not open the editor")
	}
	m, _ = wbSend(t, m, wbRune('a'))
	m, _ = wbSend(t, m, wbEnter())
	if len(m.form.items) != 1 || len(m.form.items[0]) != 1 || m.form.items[0][0] == "" {
		t.Errorf("added path = %+v", m.form.items)
	}

	m.page = wbPageOp
	m.form = newWBOpForm(mustOperation(t, "review"), m.cwd)
	m, _ = wbSend(t, m, wbDown())
	m, _ = wbSend(t, m, tea.KeyPressMsg{Code: tea.KeyUp})
	m, _ = wbSend(t, m, tea.KeyPressMsg{Code: tea.KeyTab, Mod: tea.ModShift})
	m, _ = wbSend(t, m, wbTab())
	m.form.editing = false
	m, _ = wbSend(t, m, wbEsc())
	if m.page != wbPageHome {
		t.Errorf("form esc = %v", m.page)
	}
}

func TestWorkbenchModelKeyCoverage(t *testing.T) {
	m := testWorkbench(t)
	m.page = wbPageModels
	m.models = newWBModels()
	m, _ = wbSend(t, m, tea.KeyPressMsg{Code: tea.KeyUp})
	m, _ = wbSend(t, m, tea.KeyPressMsg{Code: tea.KeyDown})
	m.models.sourceCursor = 2
	m, _ = wbSend(t, m, wbEnter())
	if m.page != wbPageProviders {
		t.Errorf("source back = %v", m.page)
	}
	m.page = wbPageModels
	m.models.sub = 0
	m, _ = wbSend(t, m, wbEsc())
	if m.page != wbPageProviders {
		t.Errorf("models esc = %v", m.page)
	}

	m.page = wbPageModels
	m.models.sub = 1
	m.models.providers = nil
	m, _ = wbSend(t, m, wbEnter())
	if m.models.sub != 1 {
		t.Errorf("empty provider enter = %d", m.models.sub)
	}
	m.models.providers = []wbModelProvider{{provider: "p", display: "P", models: []string{"m"}}}
	m, _ = wbSend(t, m, wbDown())
	m, _ = wbSend(t, m, wbEnter())
	if m.models.sub != 2 {
		t.Errorf("model list = %d", m.models.sub)
	}
	m.models.filter.SetValue("x")
	m, _ = wbSend(t, m, wbEsc())
	if m.models.filter.Value() != "" {
		t.Error("filter was not cleared")
	}
	m.models.providers[0].models = nil
	m.models.modelCursor = 0
	m, _ = wbSend(t, m, wbEnter())
	if m.models.sub != 2 {
		t.Errorf("empty models enter = %d", m.models.sub)
	}
	m, _ = wbSend(t, m, wbEsc())
	if m.models.sub != 1 {
		t.Errorf("filter esc = %d", m.models.sub)
	}

	m.models.sub = 3
	m.models.loading = true
	m, _ = wbSend(t, m, wbEsc())
	if m.models.loading {
		t.Error("loading esc did not cancel")
	}
	m.models.loading = false
	m.models.picker = nil
	m, _ = wbSend(t, m, wbEsc())
	if m.models.sub != 0 {
		t.Errorf("missing picker esc = %d", m.models.sub)
	}
	m.models.sub = 3
	m, cmd := wbSend(t, m, wbEnter())
	if cmd == nil {
		t.Error("retry produced no command")
	}
	m.cancelAction()

	catalog := []pibridge.CatalogEntry{
		{Provider: pibridge.Provider{ID: "a-empty", Name: "Empty"}, Models: nil},
		{Provider: pibridge.Provider{ID: "b-openai", Name: "OpenAI"}, Models: []pibridge.Model{{ID: "m"}}},
	}
	picker := newPiModelPicker(catalog, "", "")
	m.models.picker = &picker
	m.models.sub = 3
	m, _ = wbSend(t, m, wbEnter())
	if m.models.picker.message == "" {
		t.Error("empty provider produced no message")
	}
	m, _ = wbSend(t, m, wbDown())
	m, _ = wbSend(t, m, wbEnter())
	if m.models.picker.step != piPickerModels {
		t.Errorf("picker step = %v", m.models.picker.step)
	}
	m, _ = wbSend(t, m, wbRune('/'))
	m, _ = wbSend(t, m, wbRune('z'))
	m, _ = wbSend(t, m, wbEsc())
	if m.models.picker.filter.Value() != "" {
		t.Error("picker filter not cleared")
	}
	m, _ = wbSend(t, m, wbEsc())
	if m.models.picker.step != piPickerProviders {
		t.Errorf("picker back = %v", m.models.picker.step)
	}
	m, _ = wbSend(t, m, wbEsc())
	if m.models.sub != 0 || m.models.picker != nil {
		t.Errorf("picker cancel = %d/%v", m.models.sub, m.models.picker)
	}

	m.models.picker = nil
	m.models.sub = 4
	m.models.choice = wbModelChoice{provider: "openai", model: "gpt"}
	m.models.detailCursor = 0
	m, _ = wbSend(t, m, wbDown())
	m, _ = wbSend(t, m, tea.KeyPressMsg{Code: tea.KeyUp})
	m, _ = wbSend(t, m, wbEsc())
	if m.models.sub != 0 {
		t.Errorf("detail esc = %d", m.models.sub)
	}
	m.models.sub = 4
	m.models.detailCursor = 0
	m, _ = wbSend(t, m, wbEnter())
	if m.page != wbPageOp || m.form.op.path != "review" {
		t.Errorf("use in review = %v/%v", m.page, m.form.op.path)
	}

	m.page = wbPageModels
	m.models.sub = 5
	m.models.effortChoices = []string{"default", "high"}
	m.models.effortCursor = 0
	m, _ = wbSend(t, m, wbDown())
	m, _ = wbSend(t, m, tea.KeyPressMsg{Code: tea.KeyUp})
	m.models.effortCursor = 1
	m.exe = writeFakeExecutable(t, "printf 'saved'\n")
	m, cmd = wbSend(t, m, wbEnter())
	if cmd == nil {
		t.Error("effort save produced no command")
	}
	m.cancelAction()
	m.models.sub = 5
	m, _ = wbSend(t, m, wbEsc())
	if m.models.sub != 4 {
		t.Errorf("effort esc = %d", m.models.sub)
	}
}

func TestWorkbenchPiCatalogLoading(t *testing.T) {
	old := listPiCatalogForWorkbench
	defer func() { listPiCatalogForWorkbench = old }()
	catalog := []pibridge.CatalogEntry{{Provider: pibridge.Provider{ID: "openai"}, Models: []pibridge.Model{{ID: "m"}}}}
	listPiCatalogForWorkbench = func(context.Context) ([]pibridge.CatalogEntry, error) {
		return catalog, nil
	}
	m := testWorkbench(t)
	m.models = newWBModels()
	m.page = wbPageModels
	m.models.sub = 3
	cmd := m.loadPiCatalog()
	if cmd == nil || !m.busy || !m.models.loading {
		t.Fatalf("loading state = %v/%v/%v", cmd, m.busy, m.models.loading)
	}
	msg := cmd().(wbCatalogMsg)
	if msg.err != nil || len(msg.catalog) != 1 {
		t.Fatalf("catalog msg = %+v", msg)
	}
	m, _ = wbSend(t, m, msg)
	if m.models.sub != 3 || m.models.picker == nil {
		t.Errorf("catalog not installed = %d/%v", m.models.sub, m.models.picker)
	}

	listPiCatalogForWorkbench = func(context.Context) ([]pibridge.CatalogEntry, error) {
		return nil, errors.New("bridge failed")
	}
	msg = m.loadPiCatalog()().(wbCatalogMsg)
	if msg.err == nil || !strings.Contains(msg.err.Error(), "bridge failed") {
		t.Errorf("catalog error = %v", msg.err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	m.ctx = ctx
	listPiCatalogForWorkbench = func(ctx context.Context) ([]pibridge.CatalogEntry, error) {
		cancel()
		return nil, ctx.Err()
	}
	msg = m.loadPiCatalog()().(wbCatalogMsg)
	if !errors.Is(msg.err, context.Canceled) {
		t.Errorf("canceled catalog = %v", msg.err)
	}
}

func TestWorkbenchReportHelperCoverage(t *testing.T) {
	cases := map[string]string{"a.json": "json", "a.sarif": "sarif", "a.html": "html", "a.txt": "text", "a": "text"}
	for path, want := range cases {
		if got := reportFormatForPath(path); got != want {
			t.Errorf("format %q = %q, want %q", path, got, want)
		}
	}
	if err := saveWorkbenchArtifact(filepath.Join(t.TempDir(), "missing"), filepath.Join(t.TempDir(), "out")); err == nil {
		t.Error("missing source produced no error")
	}
	src := filepath.Join(t.TempDir(), "src.txt")
	if err := os.WriteFile(src, []byte("data"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := saveWorkbenchArtifact(src, t.TempDir()); err == nil {
		t.Error("directory destination produced no error")
	}
	if err := saveWorkbenchArtifact(t.TempDir(), filepath.Join(t.TempDir(), "out")); err == nil {
		t.Error("directory source produced no error")
	}
	if got, truncated, err := readWorkbenchArtifact(&wbArtifact{path: "/tmp/x.html", format: "html"}); err != nil || truncated || !strings.Contains(got, "HTML report") {
		t.Errorf("html preview = %q/%v/%v", got, truncated, err)
	}
}
