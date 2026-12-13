// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 alibaba/open-code-review Contributors

package main

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/alibaba/open-code-review/internal/llm/pibridge"
	"github.com/alibaba/open-code-review/internal/session"
)

func testWorkbench(t *testing.T) *wbModel {
	t.Helper()
	t.Setenv("OCR_HOME", t.TempDir())
	return newWorkbench(context.Background(), "/usr/bin/ocr", t.TempDir())
}

// settleTestAction completes an in-flight operation without running its
// command, mirroring the state cleared when the result message arrives.
func settleTestAction(m *wbModel) {
	m.busy = false
	m.cancelling = false
	m.cancel = nil
	m.sessions.loading = false
	m.models.loading = false
}

func wbSend(t *testing.T, m *wbModel, msg tea.Msg) (*wbModel, tea.Cmd) {
	t.Helper()
	updated, cmd := m.Update(msg)
	next, ok := updated.(*wbModel)
	if !ok {
		t.Fatalf("updated model is %T", updated)
	}
	return next, cmd
}

func wbEnter() tea.KeyPressMsg { return tea.KeyPressMsg{Code: tea.KeyEnter} }
func wbEsc() tea.KeyPressMsg   { return tea.KeyPressMsg{Code: tea.KeyEscape} }
func wbTab() tea.KeyPressMsg   { return tea.KeyPressMsg{Code: tea.KeyTab} }
func wbDown() tea.KeyPressMsg  { return tea.KeyPressMsg{Code: tea.KeyDown} }
func wbUp() tea.KeyPressMsg    { return tea.KeyPressMsg{Code: tea.KeyUp} }
func wbRight() tea.KeyPressMsg { return tea.KeyPressMsg{Code: tea.KeyRight} }
func wbRune(r rune) tea.KeyPressMsg {
	return tea.KeyPressMsg{Code: r, Text: string(r)}
}
func wbCtrl(r rune) tea.KeyPressMsg { return tea.KeyPressMsg{Code: r, Mod: tea.ModCtrl} }

func openWorkbenchOp(t *testing.T, m *wbModel, path string) *wbModel {
	t.Helper()
	updated, _ := m.openOperationPath(path)
	return updated.(*wbModel)
}

func writeFakeExecutable(t *testing.T, body string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "ocr-fake")
	if err := os.WriteFile(path, []byte("#!/bin/sh\n"+body), 0o755); err != nil {
		t.Fatal(err)
	}
	return path
}

func formRowForFlag(form *wbOpForm, name string) int {
	for i, row := range form.rows() {
		if row.kind == wbRowFlag && form.flags[row.flagIdx].name == name {
			return i
		}
	}
	return -1
}

func TestWorkbenchOperationCoverage(t *testing.T) {
	ops := wbOperations()
	byPath := map[string]wbOperation{}
	for _, op := range ops {
		byPath[op.path] = op
	}
	if len(byPath) != len(wbOperationSpecs) {
		t.Fatalf("resolved %d operations, table has %d", len(byPath), len(wbOperationSpecs))
	}
	for _, leaf := range wbPublicLeaves() {
		path := strings.TrimPrefix(leaf.CommandPath(), "ocr ")
		if leaf.Name() == "tui" {
			continue
		}
		op, ok := byPath[path]
		if !ok {
			t.Errorf("public command %q has no workbench operation", path)
			continue
		}
		if op.cmd != leaf {
			t.Errorf("operation %q resolved to a different command", path)
		}
		form := newWBOpForm(op, "/repo")
		covered := map[string]bool{}
		for _, control := range form.flags {
			covered[control.name] = true
		}
		for _, flag := range wbOperationFlags(leaf) {
			if op.mergedFlags[flag.Name] {
				continue
			}
			if !covered[flag.Name] {
				t.Errorf("%s: flag --%s has no workbench input", path, flag.Name)
			}
		}
		for name := range covered {
			if leaf.Flags().Lookup(name) == nil && leaf.InheritedFlags().Lookup(name) == nil {
				t.Errorf("%s: workbench input --%s does not exist on the command", path, name)
			}
		}
	}
	if _, ok := byPath["review"]; !ok {
		t.Fatal("review operation missing")
	}
	choices := wbStaticChoices(wbFindCommand("review").Flags().Lookup("format"))
	if strings.Join(choices, ",") != "text,json,sarif" {
		t.Errorf("format choices = %v", choices)
	}
}

func TestWorkbenchInvocation(t *testing.T) {
	t.Setenv("TMPDIR", t.TempDir())
	wb := testWorkbench(t)
	m := openWorkbenchOp(t, wb, "review")
	form := m.form
	form.setFlag("exclude", "vendor/**")
	form.setFlag("background-file", "spec draft.md")
	form.setFlag("max-tokens-budget", "0")
	form.setFlag("analysis", "false")
	form.setFlag("exclude", "")
	action, err := form.action()
	if err != nil {
		t.Fatalf("action: %v", err)
	}
	joined := strings.Join(action.args, " ")
	for _, want := range []string{
		"review --analysis=false",
		"--background-file=spec draft.md",
		"--exclude=",
		"--max-tokens-budget=0",
		"--repo=" + wb.cwd,
	} {
		if !strings.Contains(joined, want) {
			t.Errorf("args = %q, missing %q", action.args, want)
		}
	}
	if strings.Contains(joined, "--preview") {
		t.Errorf("unset preview leaked into args: %q", action.args)
	}
	if action.mode != wbTerminal || !action.report || !action.tempReport {
		t.Errorf("action = %+v", action)
	}

	form.setFlag("preview", "true")
	form.setFlag("resume", "session-1")
	if _, err := form.invocation(); err == nil || !strings.Contains(err.Error(), "preview") {
		t.Fatalf("preview+resume error = %v", err)
	}
	form.clearFlag("resume")
	form.setFlag("format", "sarif")
	if _, err := form.invocation(); err == nil || !strings.Contains(err.Error(), "sarif") {
		t.Fatalf("preview+sarif error = %v", err)
	}

	m = openWorkbenchOp(t, testWorkbench(t), "delegate rule")
	m.form.addPositional(0, "dir/a b.go")
	m.form.addPositional(0, "-literal.go")
	in, err := m.form.invocation()
	if err != nil {
		t.Fatalf("delegate invocation: %v", err)
	}
	argv := in.argv(m.form.op)
	tail := argv[len(argv)-3:]
	if strings.Join(tail, "|") != "--|dir/a b.go|-literal.go" {
		t.Errorf("positional tail = %q", tail)
	}

	m = openWorkbenchOp(t, testWorkbench(t), "auth login")
	m.form.setFlag("account", "acct-1")
	m.form.setFlag("no-browser", "true")
	in, err = m.form.invocation()
	if err != nil {
		t.Fatalf("auth invocation: %v", err)
	}
	joined = strings.Join(in.argv(m.form.op), " ")
	if !strings.Contains(joined, "--account=acct-1") || !strings.Contains(joined, "--no-browser=true") {
		t.Errorf("auth args = %q", joined)
	}

	m = openWorkbenchOp(t, testWorkbench(t), "pi login")
	m.form.setPositional(0, "pi:openai")
	in, err = m.form.invocation()
	if err != nil {
		t.Fatalf("pi login invocation: %v", err)
	}
	if strings.Join(in.positionals, ",") != "openai" {
		t.Errorf("pi positional = %q", in.positionals)
	}
	if !strings.HasSuffix(strings.Join(in.argv(m.form.op), " "), "-- openai") {
		t.Errorf("pi argv = %q", in.argv(m.form.op))
	}
}

func TestWorkbenchFormKeys(t *testing.T) {
	m := openWorkbenchOp(t, testWorkbench(t), "review")
	if m.page != wbPageOp || m.form == nil {
		t.Fatalf("page = %v form = %v", m.page, m.form)
	}
	repoRow := formRowForFlag(m.form, "repo")
	m.form.cursor = repoRow
	m, _ = wbSend(t, m, wbEnter()) // edit repo
	if !m.form.editing {
		t.Fatal("Enter did not start editing")
	}
	m, _ = wbSend(t, m, wbRune('X'))
	m, _ = wbSend(t, m, wbEnter())
	if !strings.HasSuffix(m.form.flagValue("repo"), "X") {
		t.Errorf("edited repo = %q", m.form.flagValue("repo"))
	}
	m.form.cursor = 0
	m, _ = wbSend(t, m, wbTab())
	if m.form.cursor != 1 {
		t.Errorf("cursor = %d", m.form.cursor)
	}
	m.form.cursor = 0
	m, _ = wbSend(t, m, wbRight())
	if m.form.target != wbTargetCommit {
		t.Errorf("target = %v", m.form.target)
	}
	m, _ = wbSend(t, m, wbCtrl('s'))
	if !strings.Contains(m.status, "commit is required") {
		t.Errorf("status = %q", m.status)
	}
	m.form.target = wbTargetWorkspace
	rows := m.form.rows()
	m.form.cursor = len(rows) - 1
	m, _ = wbSend(t, m, wbEnter())
	if !m.form.advanced {
		t.Error("More options did not expand")
	}
	m.form.setFlag("preview", "true")
	index := formRowForFlag(m.form, "preview")
	if index < 0 {
		t.Fatal("preview row missing")
	}
	m.form.cursor = index
	m, _ = wbSend(t, m, wbRune('x'))
	if m.form.flagValue("preview") != "" {
		t.Error("x did not reset the flag")
	}
	m, cmd := wbSend(t, m, wbRune('?'))
	if cmd == nil || !m.busy {
		t.Errorf("help action = %v busy=%v", cmd, m.busy)
	}
	settleTestAction(m)
	m, _ = wbSend(t, m, wbEsc())
	if m.page != wbPageHome {
		t.Errorf("Esc page = %v", m.page)
	}
}

func TestWorkbenchSearch(t *testing.T) {
	m := testWorkbench(t)
	m.page = wbPageProviders
	m.search = newWBSearch(m.ops, wbPageProviders, "Other tools")
	m.page = wbPageSearch
	m.search.query.SetValue("pi login")
	m.search.refresh(m.ops)
	if len(m.search.results) == 0 || m.search.results[0].path != "pi login" {
		t.Fatalf("results = %+v", m.search.results)
	}
	m, _ = wbSend(t, m, wbEnter())
	if m.page != wbPageOp || m.form.op.path != "pi login" {
		t.Fatalf("page = %v op = %v", m.page, m.form.op.path)
	}
	m.page = wbPageSearch
	m, _ = wbSend(t, m, wbEsc())
	if m.page != wbPageProviders {
		t.Errorf("search Esc returned to %v", m.page)
	}

	m = openWorkbenchOp(t, testWorkbench(t), "scan")
	m, _ = wbSend(t, m, wbCtrl('k'))
	if m.page != wbPageSearch {
		t.Fatalf("Ctrl+K page = %v", m.page)
	}
	m, _ = wbSend(t, m, wbEsc())
	if m.page != wbPageOp || m.form.op.path != "scan" {
		t.Errorf("Ctrl+K Esc returned to %v", m.page)
	}
	m.search = newWBSearch(m.ops, wbPageHome, "Help")
	m.page = wbPageSearch
	m.search.query.SetValue("help")
	m.search.refresh(m.ops)
	if len(m.search.results) == 0 || m.search.results[0].path != "help" {
		t.Errorf("help search results = %+v", m.search.results)
	}
}

func TestWorkbenchCaptureAction(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("uses a POSIX shell script")
	}
	m := testWorkbench(t)
	m.exe = writeFakeExecutable(t, "printf 'stdout'; printf 'stderr' >&2\n")
	cmd := m.startAction(wbAction{label: "Probe", args: []string{"x"}, mode: wbCapture, showOutput: true})
	if cmd == nil || !m.busy {
		t.Fatal("capture action did not start")
	}
	msg := cmd().(wbActionResultMsg)
	if msg.output != "stdout" || msg.stderr != "stderr" || msg.err != nil {
		t.Fatalf("msg = %+v err=%v", msg, msg.err)
	}
	m, _ = wbSend(t, m, msg)
	if m.busy || m.page != wbPageOutput || !strings.Contains(m.output.content, "stdout") {
		t.Fatalf("result page = %v busy=%v output=%+v", m.page, m.busy, m.output)
	}
	content := m.output.content
	other := msg
	other.seq = m.seq + 1
	m, _ = wbSend(t, m, other)
	if m.output.content != content {
		t.Error("stale result replaced the output page")
	}

	// A terminal action returns an ExecProcess command without running it.
	terminal := m.startAction(wbAction{label: "Interactive", args: []string{"x"}, mode: wbTerminal})
	if terminal == nil {
		t.Error("terminal action produced no command")
	}
	m.cancelAction()
	if !m.busy {
		t.Error("a terminal action cannot be cancelled from the model")
	}
	settleTestAction(m)
	if m.startAction(wbAction{label: "Local", mode: wbLocal}) != nil {
		t.Error("local action returned a command")
	}
}

func TestWorkbenchHelpAndVersion(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("uses a POSIX shell script")
	}
	m := testWorkbench(t)
	m.exe = writeFakeExecutable(t, "printf 'help:%s' \"$*\"\n")
	m.form = newWBOpForm(mustOperation(t, "review"), "/repo")
	m.page = wbPageOp
	cmd := m.helpAction()
	msg := cmd().(wbActionResultMsg)
	if !strings.Contains(msg.output, "review --help") {
		t.Errorf("help output = %q", msg.output)
	}
	settleTestAction(m)
	op, ok := wbOperationByPath(m.ops, "help")
	if !ok {
		t.Fatal("help operation missing")
	}
	updated, cmd := m.openOperation(op)
	m = updated.(*wbModel)
	msg = cmd().(wbActionResultMsg)
	if !strings.Contains(msg.output, "--help") {
		t.Errorf("global help output = %q", msg.output)
	}
}

func mustOperation(t *testing.T, path string) wbOperation {
	t.Helper()
	op, ok := wbOperationByPath(wbOperations(), path)
	if !ok {
		t.Fatalf("operation %q not found", path)
	}
	return op
}

func TestWorkbenchArtifactLifecycle(t *testing.T) {
	t.Setenv("TMPDIR", t.TempDir())
	m := testWorkbench(t)

	path, err := tempReportPath("json")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("body"), 0o600); err != nil {
		t.Fatal(err)
	}
	artifacts := m.finishAction(wbAction{report: true, reportPath: path, tempReport: true, format: "json", label: "Review"})
	if len(artifacts) != 1 || artifacts[0].path != path {
		t.Fatalf("artifacts = %+v", artifacts)
	}

	missing, err := tempReportPath("text")
	if err != nil {
		t.Fatal(err)
	}
	if artifacts := m.finishAction(wbAction{report: true, reportPath: missing, tempReport: true}); len(artifacts) != 0 {
		t.Errorf("missing temp report produced %+v", artifacts)
	}
	if _, err := os.Stat(filepath.Dir(missing)); !os.IsNotExist(err) {
		t.Errorf("empty temp directory survived: %v", err)
	}

	parent := t.TempDir()
	file := filepath.Join(parent, "user.json")
	if err := os.WriteFile(file, []byte("old"), 0o600); err != nil {
		t.Fatal(err)
	}
	prior := statWorkbenchPath(file)
	if artifacts := m.finishAction(wbAction{report: true, reportPath: file, prior: prior}); len(artifacts) != 0 {
		t.Errorf("unchanged file was published: %+v", artifacts)
	}
	tmp := filepath.Join(parent, "new")
	if err := os.WriteFile(tmp, []byte("new"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(tmp, file); err != nil {
		t.Fatal(err)
	}
	if artifacts := m.finishAction(wbAction{report: true, reportPath: file, prior: prior}); len(artifacts) != 1 {
		t.Errorf("replaced file produced %+v", artifacts)
	}

	spool, err := tempReportPath("json")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(spool, []byte("{}"), 0o600); err != nil {
		t.Fatal(err)
	}
	raw := m.finishAction(wbAction{report: true, stdoutPath: spool, format: "json", label: "Review"})
	if len(raw) != 1 || !raw[0].raw {
		t.Errorf("stdout artifact = %+v", raw)
	}
	empty, err := tempReportPath("text")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(empty, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if got := m.finishAction(wbAction{report: true, stdoutPath: empty}); len(got) != 0 {
		t.Errorf("empty stdout produced %+v", got)
	}
	if _, err := os.Stat(empty); !os.IsNotExist(err) {
		t.Errorf("empty spool survived: %v", err)
	}
}

func TestWorkbenchReportsFlow(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("uses a POSIX shell script")
	}
	t.Setenv("TMPDIR", t.TempDir())
	m := testWorkbench(t)
	m.exe = writeFakeExecutable(t, `
out=""
for a in "$@"; do case "$a" in --output=*) out="${a#--output=}" ;; esac; done
if [ -n "$out" ] && [ "$out" != "-" ]; then
  printf 'REPORT' > "$out.tmp"; mv "$out.tmp" "$out"; exit 0
fi
printf 'CAPTURED'
`)
	m = openWorkbenchOp(t, m, "review")
	form := m.form
	form.outMode = 1
	dest := filepath.Join(t.TempDir(), "out.txt")
	if err := os.WriteFile(dest, []byte("OLD"), 0o600); err != nil {
		t.Fatal(err)
	}
	form.outFile.SetValue(dest)
	m.form.cwd = m.cwd
	m.exe = writeFakeExecutable(t, `
out=""
for a in "$@"; do case "$a" in --output=*) out="${a#--output=}" ;; esac; done
exit 4
`)
	action, err := m.form.action()
	if err != nil {
		t.Fatalf("action: %v", err)
	}
	action.mode = wbCapture
	msg := m.startAction(action)().(wbActionResultMsg)
	if len(msg.artifacts) != 0 {
		t.Fatalf("failed run claimed a stale report: %+v", msg.artifacts)
	}
	m, _ = wbSend(t, m, msg)
	if m.page != wbPageOutput {
		t.Fatalf("page = %v", m.page)
	}
	data, _ := os.ReadFile(dest)
	if string(data) != "OLD" {
		t.Errorf("stale destination changed: %q", data)
	}

	m.exe = writeFakeExecutable(t, `
out=""
for a in "$@"; do case "$a" in --output=*) out="${a#--output=}" ;; esac; done
printf 'PARTIAL' > "$out.tmp"; mv "$out.tmp" "$out"; exit 7
`)
	m.page = wbPageOp
	action, err = m.form.action()
	if err != nil {
		t.Fatalf("action: %v", err)
	}
	action.mode = wbCapture
	msg = m.startAction(action)().(wbActionResultMsg)
	if len(msg.artifacts) != 1 {
		t.Fatalf("published partial report = %+v", msg.artifacts)
	}
	m, _ = wbSend(t, m, msg)
	if !strings.Contains(m.status, "report available") {
		t.Errorf("status = %q", m.status)
	}
	if data, _ := os.ReadFile(dest); string(data) != "PARTIAL" {
		t.Errorf("report = %q", data)
	}

	// Save as, overwrite confirmation, and stale confirmation.
	saveDst := filepath.Join(t.TempDir(), "copy.txt")
	if err := os.WriteFile(saveDst, []byte("OLD"), 0o600); err != nil {
		t.Fatal(err)
	}
	m, _ = wbSend(t, m, wbRune('s'))
	if m.page != wbPageSave {
		t.Fatalf("save page = %v", m.page)
	}
	m.save.input.SetValue(saveDst)
	m, _ = wbSend(t, m, wbEnter())
	if !m.save.confirm {
		t.Fatal("existing destination was not confirmed")
	}
	m, _ = wbSend(t, m, wbRune('n'))
	if m.save.confirm || m.page != wbPageSave {
		t.Fatalf("cancel confirm = %v/%v", m.save.confirm, m.page)
	}
	m, _ = wbSend(t, m, wbEnter())
	if !m.save.confirm {
		t.Fatal("second confirmation not requested")
	}
	tmp := filepath.Join(filepath.Dir(saveDst), "replacement")
	if err := os.WriteFile(tmp, []byte("CHANGED"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(tmp, saveDst); err != nil {
		t.Fatal(err)
	}
	m, _ = wbSend(t, m, wbRune('y'))
	if m.save.err == "" || !strings.Contains(m.save.err, "changed") {
		t.Errorf("stale confirmation error = %q", m.save.err)
	}
	m.save.confirm = false
	m, _ = wbSend(t, m, wbEnter())
	m, _ = wbSend(t, m, wbRune('y'))
	if m.save != nil {
		t.Errorf("save did not finish: %+v", m.save.err)
	}
	if data, _ := os.ReadFile(saveDst); string(data) != "PARTIAL" {
		t.Errorf("saved bytes = %q", data)
	}
}

func TestWorkbenchReportsStdoutCapture(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("uses a POSIX shell script")
	}
	t.Setenv("TMPDIR", t.TempDir())
	m := testWorkbench(t)
	m.exe = writeFakeExecutable(t, `printf 'RAW-STDOUT'`)
	m = openWorkbenchOp(t, m, "scan")
	m.form.outMode = 2
	m.form.setFlag("format", "json")
	action, err := m.form.action()
	if err != nil {
		t.Fatal(err)
	}
	action.mode = wbCapture
	msg := m.startAction(action)().(wbActionResultMsg)
	if len(msg.artifacts) != 1 || !msg.artifacts[0].raw {
		t.Fatalf("stdout artifacts = %+v", msg.artifacts)
	}
	data, err := os.ReadFile(msg.artifacts[0].path)
	if err != nil || string(data) != "RAW-STDOUT" {
		t.Errorf("captured stdout = %q, %v", data, err)
	}
	m, _ = wbSend(t, m, msg)
	if m.page != wbPageOutput || !strings.Contains(m.output.content, "RAW-STDOUT") {
		t.Errorf("output page = %v %q", m.page, m.output.content)
	}
}

func TestWorkbenchCompletionArtifact(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("uses a POSIX shell script")
	}
	t.Setenv("TMPDIR", t.TempDir())
	m := testWorkbench(t)
	m.exe = writeFakeExecutable(t, `if [ "$1" = completion ]; then printf 'completion-body'; fi`)
	m = openWorkbenchOp(t, m, "completion")
	m.form.setPositional(0, "bash")
	action, err := m.form.action()
	if err != nil {
		t.Fatal(err)
	}
	msg := m.startAction(action)().(wbActionResultMsg)
	if len(msg.artifacts) != 1 || msg.artifacts[0].format != "shell" {
		t.Fatalf("completion artifact = %+v", msg.artifacts)
	}
	data, _ := os.ReadFile(msg.artifacts[0].path)
	if string(data) != "completion-body" {
		t.Errorf("completion = %q", data)
	}
	m, _ = wbSend(t, m, msg)
	saved := filepath.Join(t.TempDir(), "completion.bash")
	m.save = newWBSave(m.cwd, &m.artifacts[0])
	m.save.input.SetValue(saved)
	m.page = wbPageSave
	m, _ = wbSend(t, m, wbEnter())
	if data, err := os.ReadFile(saved); err != nil || string(data) != "completion-body" {
		t.Errorf("saved completion = %q, %v", data, err)
	}
}

func TestWorkbenchPreviewTruncation(t *testing.T) {
	path := filepath.Join(t.TempDir(), "big.txt")
	content := strings.Repeat("a", wbPreviewLimit+10)
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	got, truncated, err := readWorkbenchArtifact(&wbArtifact{path: path})
	if err != nil {
		t.Fatal(err)
	}
	if !truncated || len(got) != wbPreviewLimit {
		t.Errorf("truncated=%v len=%d", truncated, len(got))
	}
	html := filepath.Join(t.TempDir(), "report.html")
	if err := os.WriteFile(html, []byte("<html>"), 0o600); err != nil {
		t.Fatal(err)
	}
	got, _, err = readWorkbenchArtifact(&wbArtifact{path: html})
	if err != nil || !strings.Contains(got, html) {
		t.Errorf("HTML preview = %q, %v", got, err)
	}
}

func TestWorkbenchSaveErrors(t *testing.T) {
	t.Setenv("TMPDIR", t.TempDir())
	m := testWorkbench(t)
	src, err := tempReportPath("text")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(src, []byte("body"), 0o600); err != nil {
		t.Fatal(err)
	}
	artifact := &wbArtifact{path: src, format: "text", label: "Review"}
	m.save = newWBSave(m.cwd, artifact)
	m.page = wbPageSave
	m.save.input.SetValue(src)
	m, _ = wbSend(t, m, wbEnter())
	if !strings.Contains(m.save.err, "Already saved") {
		t.Errorf("same-file error = %q", m.save.err)
	}
	m.save.input.SetValue(filepath.Join(t.TempDir(), "missing", "out.txt"))
	m, _ = wbSend(t, m, wbEnter())
	if !strings.Contains(m.save.err, "does not exist") {
		t.Errorf("missing dir error = %q", m.save.err)
	}
	m, _ = wbSend(t, m, wbEsc())
	if m.page != wbPageOutput {
		t.Errorf("save Esc page = %v", m.page)
	}
}

func TestWorkbenchSessionsFlow(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("uses a POSIX shell script")
	}
	m := testWorkbench(t)
	argsFile := filepath.Join(t.TempDir(), "args")
	m.exe = writeFakeExecutable(t, `printf '%s\n' "$*" > "`+argsFile+`"
printf '[{"session_id":"s1","repo_dir":"/r","git_branch":"main","model":"m","review_mode":"full_scan","start_time":"2026-01-01T00:00:00Z"}]'`)
	m.sessions.repo.SetValue("/repo")
	m.sessions.branch.SetValue("main")
	m.sessions.limit.SetValue("5")
	msg := m.loadSessions()().(wbSessionsLoadedMsg)
	if msg.err != nil || len(msg.items) != 1 {
		t.Fatalf("load = %+v", msg)
	}
	m, _ = wbSend(t, m, msg)
	if m.sessions.items[0].SessionID != "s1" {
		t.Errorf("items = %+v", m.sessions.items)
	}
	args, _ := os.ReadFile(argsFile)
	if !strings.Contains(string(args), "--branch main") || !strings.Contains(string(args), "--limit 5") {
		t.Errorf("list args = %q", args)
	}

	m.exe = writeFakeExecutable(t, `printf 'ran:%s' "$*"`)
	m.page = wbPageSessions
	updated, cmd := m.runSession("show")
	m = updated.(*wbModel)
	if cmd == nil {
		t.Fatal("show produced no command")
	}
	msg2 := cmd().(wbActionResultMsg)
	if !strings.Contains(msg2.output, "session show s1") {
		t.Errorf("show output = %q", msg2.output)
	}
	m, _ = wbSend(t, m, msg2)

	m.exe = writeFakeExecutable(t, `
out=""
prev=""
for a in "$@"; do
  case "$a" in --output=*) out="${a#--output=}" ;; esac
  if [ "$prev" = "--output" ]; then out="$a"; fi
  prev="$a"
done
printf '<html>export</html>' > "$out"
`)
	updated, cmd = m.runSession("export")
	m = updated.(*wbModel)
	msg3 := cmd().(wbActionResultMsg)
	if len(msg3.artifacts) != 1 || msg3.artifacts[0].format != "html" {
		t.Fatalf("export artifacts = %+v", msg3.artifacts)
	}
	m, _ = wbSend(t, m, msg3)

	m.sessions.items = []session.Summary{{SessionID: "s1", ReviewMode: session.ReviewModeFullScan, DiffFrom: "main", DiffTo: "HEAD"}}
	m.page = wbPageSessions
	m.exe = writeFakeExecutable(t, `printf 'ran:%s' "$*"`)
	updated, cmd = m.runSession("rm")
	m = updated.(*wbModel)
	if cmd != nil || m.page != wbPageConfirm {
		t.Fatalf("rm confirm page = %v cmd=%v", m.page, cmd)
	}
	m, cmd = wbSend(t, m, wbRune('y'))
	msg4 := cmd().(wbActionResultMsg)
	if !strings.Contains(msg4.output, "--yes") {
		t.Errorf("rm output = %q", msg4.output)
	}
	m, _ = wbSend(t, m, msg4)

	m.page = wbPageSessions
	updated, _ = m.resumeSession()
	m = updated.(*wbModel)
	if m.page != wbPageOp || m.form.op.path != "scan" {
		t.Fatalf("resume page = %v op = %v", m.page, m.form.op.path)
	}
	if m.form.flagValue("resume") != "s1" {
		t.Errorf("resume flag = %q", m.form.flagValue("resume"))
	}

	// A workspace session must clear a commit target left by an earlier draft.
	m.sessions.items = []session.Summary{{SessionID: "s2"}}
	m.sessions.cursor = 0
	m.page = wbPageSessions
	updated, _ = m.openOperationWith("review", map[string]string{"commit": "deadbeef"}, nil)
	m = updated.(*wbModel)
	updated, _ = m.resumeSession()
	m = updated.(*wbModel)
	if m.form.target != wbTargetWorkspace {
		t.Errorf("workspace resume target = %v", m.form.target)
	}
	action, err := m.form.action()
	if err != nil {
		t.Fatal(err)
	}
	for _, arg := range action.args {
		if strings.HasPrefix(arg, "--commit") || strings.HasPrefix(arg, "--from") {
			t.Errorf("workspace resume kept %q in %v", arg, action.args)
		}
	}

	m.page = wbPageSessions
	m.sessions.focus = 1
	m.sessions.focusInputs(m.sessions.inputs())
	m, _ = wbSend(t, m, tea.PasteMsg{Content: "typing"})
	if !strings.Contains(m.sessions.repo.Value(), "typing") {
		t.Errorf("repo = %q", m.sessions.repo.Value())
	}
	m, _ = wbSend(t, m, wbEsc())
	if m.sessions.focus != 0 {
		t.Errorf("focus = %d", m.sessions.focus)
	}
	m, _ = wbSend(t, m, wbEsc())
	if m.page != wbPageHome {
		t.Errorf("page = %v", m.page)
	}
}

func TestWorkbenchSessionsFailure(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("uses a POSIX shell script")
	}
	m := testWorkbench(t)
	m.exe = writeFakeExecutable(t, "printf 'boom' >&2; exit 3\n")
	msg := m.loadSessions()().(wbSessionsLoadedMsg)
	if msg.err == nil || !strings.Contains(msg.err.Error(), "boom") {
		t.Fatalf("error = %v", msg.err)
	}
	m.exe = writeFakeExecutable(t, "printf 'not json'\n")
	msg = m.loadSessions()().(wbSessionsLoadedMsg)
	if msg.err == nil {
		t.Fatal("invalid JSON reported no error")
	}
}

func TestWorkbenchModelsJourney(t *testing.T) {
	m := testWorkbench(t)
	path := m.configPath
	cfg := &Config{
		Provider: "openai",
		Model:    "gpt-4o",
		Providers: map[string]ProviderEntry{
			"openai": {Model: "gpt-4o", Models: []string{"gpt-4o-mini"}},
		},
		CustomProviders: map[string]ProviderEntry{
			"local": {Protocol: "openai", Models: []string{"local-a"}},
		},
		ModelEfforts: map[string]map[string]string{"openai": {"gpt-4o": "high"}},
	}
	if err := saveConfig(path, cfg); err != nil {
		t.Fatal(err)
	}
	m.reloadConfig()
	providers := m.nativeProviders()
	names := []string{}
	for _, provider := range providers {
		names = append(names, provider.provider)
	}
	if !strings.Contains(strings.Join(names, ","), "openai") || !strings.Contains(strings.Join(names, ","), "local") {
		t.Fatalf("providers = %v", names)
	}
	m.models.providers = providers
	for i, provider := range providers {
		if provider.provider == "openai" {
			m.models.providerCursor = i
		}
	}
	m.models.filter.SetValue("mini")
	if got := m.filteredModels(); len(got) != 1 || got[0] != "gpt-4o-mini" {
		t.Errorf("filtered models = %v", got)
	}
	m.models.choice = wbModelChoice{provider: "openai", model: "gpt-4o"}
	if got := m.savedEffortFor("openai", "gpt-4o"); got != "high" {
		t.Errorf("saved effort = %q", got)
	}
	actions := strings.Join(m.modelActions(), ",")
	if !strings.Contains(actions, "Clear saved reasoning effort") {
		t.Errorf("actions = %q", actions)
	}
	levels := m.modelEffortLevels()
	if len(levels) == 0 {
		t.Error("no native effort levels")
	}

	updated, _ := m.runModelAction("Use in Review")
	m = updated.(*wbModel)
	if m.page != wbPageOp || m.form.op.path != "review" {
		t.Fatalf("use review = %v/%v", m.page, m.form.op.path)
	}
	if m.form.flagValue("provider") != "openai" || m.form.flagValue("model") != "gpt-4o" {
		t.Errorf("prefill = %q/%q", m.form.flagValue("provider"), m.form.flagValue("model"))
	}
	updated, _ = m.runModelAction("Fill connection test")
	m = updated.(*wbModel)
	if m.form.op.path != "llm test" {
		t.Errorf("connection form = %v", m.form.op.path)
	}

	m.page = wbPageModels
	m.models.choice = wbModelChoice{provider: "openai", model: "gpt-4o"}
	m.models.sub = 4
	updated, cmd := m.runModelAction("Test this model")
	m = updated.(*wbModel)
	if cmd == nil {
		t.Error("test model produced no command")
	}
	settleTestAction(m)

	updated, _ = m.runModelAction("Save reasoning effort...")
	m = updated.(*wbModel)
	if m.models.sub != 5 || len(m.models.effortChoices) == 0 {
		t.Errorf("effort page = %d %v", m.models.sub, m.models.effortChoices)
	}
	m, cmd = wbSend(t, m, wbEnter())
	if cmd == nil {
		t.Error("effort save produced no command")
	}
	settleTestAction(m)

	updated, _ = m.runModelAction("Set as default")
	m = updated.(*wbModel)
	if !strings.Contains(m.status, "Default provider/model set") {
		t.Errorf("status = %q", m.status)
	}
	reloaded, err := loadOrCreateConfig(m.configPath)
	if err != nil {
		t.Fatal(err)
	}
	if reloaded.Provider != "openai" || reloaded.Model != "gpt-4o" {
		t.Errorf("saved default = %q/%q", reloaded.Provider, reloaded.Model)
	}
}

func TestWorkbenchModelDefaultGuards(t *testing.T) {
	m := testWorkbench(t)
	m.models.choice = wbModelChoice{provider: "anthropic", model: "claude"}
	if err := m.saveDefaultModel("anthropic", "claude"); err == nil || !strings.Contains(err.Error(), "Configure provider") {
		t.Fatalf("unconfigured preset error = %v", err)
	}
}

func TestWorkbenchPiModelJourney(t *testing.T) {
	m := testWorkbench(t)
	catalog := []pibridge.CatalogEntry{
		{
			Provider: pibridge.Provider{ID: "openai", Name: "OpenAI", APIKey: true, OAuth: true},
			Models: []pibridge.Model{
				{ID: "gpt-5.4", Name: "GPT 5.4", ThinkingLevels: []string{"low", "high"}},
			},
		},
		{
			Provider: pibridge.Provider{ID: "zz-empty", Name: "Empty"},
			Models:   []pibridge.Model{},
		},
	}
	m.models.catalog = catalog
	m.models.sub = 3
	m.page = wbPageModels
	picker := newPiModelPicker(catalog, "", "")
	m.models.picker = &picker
	m, _ = wbSend(t, m, wbEnter())
	if m.models.picker.step != piPickerModels {
		t.Fatalf("picker step = %v", m.models.picker.step)
	}
	m, _ = wbSend(t, m, wbEnter())
	if m.models.sub != 4 {
		t.Fatalf("details sub = %d", m.models.sub)
	}
	if m.models.choice.provider != "pi:openai" || m.models.choice.model != "gpt-5.4" || !m.models.choice.pi {
		t.Fatalf("choice = %+v", m.models.choice)
	}
	if strings.Join(m.models.choice.thinking, ",") != "low,high" {
		t.Errorf("thinking = %v", m.models.choice.thinking)
	}
	levels := strings.Join(m.modelEffortLevels(), ",")
	if levels != "low,high" {
		t.Errorf("levels = %q", levels)
	}
	actions := strings.Join(m.modelActions(), ",")
	for _, want := range []string{"Credential status", "Sign in", "Sign out"} {
		if !strings.Contains(actions, want) {
			t.Errorf("actions = %q missing %q", actions, want)
		}
	}

	updated, cmd := m.runModelAction("Credential status")
	m = updated.(*wbModel)
	if cmd == nil {
		t.Error("status produced no command")
	}
	settleTestAction(m)

	updated, _ = m.runModelAction("Sign in")
	m = updated.(*wbModel)
	if m.form.op.path != "pi login" || m.form.positional(0) != "openai" {
		t.Errorf("login form = %v %q", m.form.op.path, m.form.positional(0))
	}

	m.page = wbPageModels
	m.models.sub = 4
	updated, cmd = m.runModelAction("Set as default")
	m = updated.(*wbModel)
	if cmd != nil || !strings.Contains(m.status, "Default provider/model set") {
		t.Fatalf("pi default status = %q", m.status)
	}
	reloaded, err := loadOrCreateConfig(m.configPath)
	if err != nil {
		t.Fatal(err)
	}
	if reloaded.Provider != "pi:openai" || reloaded.Model != "gpt-5.4" {
		t.Errorf("saved pi default = %q/%q", reloaded.Provider, reloaded.Model)
	}

	// A failed refresh keeps the previous catalog selectable.
	m.models.catalog = catalog
	m.models.picker = nil
	m.models.err = ""
	m.models.sub = 3
	m.seq = 7
	m.busy = true
	updatedModel, _ := m.Update(wbCatalogMsg{seq: 7, err: errors.New("refresh failed")})
	m = updatedModel.(*wbModel)
	if m.models.err == "" || m.models.picker == nil {
		t.Errorf("failed refresh lost the catalog: err=%q picker=%v", m.models.err, m.models.picker)
	}
	if !strings.Contains(m.viewModels(), "previously loaded catalog") {
		t.Errorf("view did not explain the cached catalog")
	}

	// Success installs the picker.
	m.seq = 8
	m.busy = true
	updatedModel, _ = m.Update(wbCatalogMsg{seq: 8, catalog: catalog})
	m = updatedModel.(*wbModel)
	if m.models.sub != 3 || m.models.picker == nil {
		t.Errorf("catalog message did not open the picker")
	}
}

func TestWorkbenchPiPickerFilter(t *testing.T) {
	catalog := []pibridge.CatalogEntry{
		{Provider: pibridge.Provider{ID: "openai", Name: "OpenAI"}, Models: []pibridge.Model{{ID: "gpt-5"}, {ID: "o3"}}},
		{Provider: pibridge.Provider{ID: "anthropic", Name: "Anthropic"}, Models: []pibridge.Model{{ID: "claude"}}},
	}
	picker := newPiModelPicker(catalog, "", "")
	if picker.itemCount() != 2 {
		t.Fatalf("providers = %d", picker.itemCount())
	}
	picker.filter.SetValue("anth")
	picker.applyFilter()
	if picker.providerIdx != 0 || picker.itemCount() != 1 {
		t.Errorf("filtered provider = %d count=%d", picker.providerIdx, picker.itemCount())
	}
	picker.move(1)
	if picker.providerIdx != 0 {
		t.Errorf("move left the only match: %d", picker.providerIdx)
	}
}

func TestWorkbenchConfigSet(t *testing.T) {
	m := testWorkbench(t)
	m.configSet = newWBConfigSet()
	m.page = wbPageConfigSet
	m.configSet.key.SetValue("provider")
	m, _ = wbSend(t, m, wbTab())
	m.configSet.value.SetValue("openai")
	m, _ = wbSend(t, m, wbCtrl('s'))
	if m.page != wbPageConfigSet || !strings.Contains(m.status, "Set provider") {
		t.Fatalf("status = %q", m.status)
	}
	cfg, err := loadOrCreateConfig(m.configPath)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Provider != "openai" {
		t.Errorf("provider = %q", cfg.Provider)
	}

	// Sensitive values are masked and cleared after use.
	m.configSet.focus = 0
	m.configSet.key.Focus()
	m.configSet.key.SetValue("providers.openai.api_key")
	m.configSet.value.SetValue("sk-secret")
	if configKeyIsPlain(m.configSet.key.Value()) {
		t.Error("api_key treated as plain text")
	}
	m, _ = wbSend(t, m, wbCtrl('s'))
	if strings.Contains(m.status, "sk-secret") || strings.Contains(m.viewConfigSet(), "sk-secret") {
		t.Error("secret leaked into the interface")
	}
	if m.configSet.value.Value() != "" {
		t.Error("secret was not cleared")
	}
	cfg, _ = loadOrCreateConfig(m.configPath)
	if cfg.Providers["openai"].APIKey != "sk-secret" {
		t.Errorf("saved key = %q", cfg.Providers["openai"].APIKey)
	}

	// Switching between a secret and a plain key clears the old value.
	m.configSet.focus = 0
	m.configSet.key.Focus()
	m.configSet.value.SetValue("draft")
	m.configSet.key.SetValue("provide")
	m, _ = wbSend(t, m, wbRune('r'))
	if m.configSet.value.Value() != "" {
		t.Errorf("value survived a secret/plain switch: %q", m.configSet.value.Value())
	}
	m, _ = wbSend(t, m, wbEsc())
	if m.page != wbPageHome || m.configSet.value.Value() != "" {
		t.Errorf("Esc page=%v value=%q", m.page, m.configSet.value.Value())
	}
}

func TestWorkbenchSessionsLoadingAndPending(t *testing.T) {
	m := testWorkbench(t)
	m.page = wbPageSessions
	m.sessions.items = []session.Summary{{SessionID: "s1"}, {SessionID: "s2"}}
	m, _ = wbSend(t, m, wbDown())
	if m.sessions.cursor != 1 {
		t.Errorf("cursor = %d", m.sessions.cursor)
	}
	m, _ = wbSend(t, m, wbTab())
	if m.sessions.focus != 1 {
		t.Errorf("focus = %d", m.sessions.focus)
	}
	m, _ = wbSend(t, m, wbEnter())
	if !m.busy {
		t.Error("Enter in the repo field did not reload")
	}
	settleTestAction(m)
	m.sessions.focus = 0
	m, _ = wbSend(t, m, wbCtrl('r'))
	if !m.busy {
		t.Error("Ctrl+R did not reload")
	}
	settleTestAction(m)
}

func TestWorkbenchReportsList(t *testing.T) {
	m := testWorkbench(t)
	m.artifacts = []wbArtifact{
		{path: "/tmp/a", label: "Review", format: "text"},
		{path: "/tmp/b", label: "Scan", format: "text"},
	}
	m.page = wbPageReports
	m.reports = 0
	m, _ = wbSend(t, m, wbDown())
	m, _ = wbSend(t, m, wbDown())
	if m.reports != 2 {
		t.Errorf("reports cursor = %d", m.reports)
	}
	m, _ = wbSend(t, m, wbEnter())
	if m.page != wbPageOp || m.form.op.path != "session export" {
		t.Errorf("export entry page=%v op=%v", m.page, m.form.op.path)
	}
	m.page = wbPageReports
	m.reports = len(m.artifacts) + 2
	m, _ = wbSend(t, m, wbEsc())
	if m.page != wbPageHome {
		t.Errorf("reports Esc page = %v", m.page)
	}
}

func TestWorkbenchHomeAndNavigation(t *testing.T) {
	m := testWorkbench(t)
	m, _ = wbSend(t, m, wbDown())
	if m.homeCursor != 1 {
		t.Errorf("home cursor = %d", m.homeCursor)
	}
	m.homeCursor = 2
	m, cmd := wbSend(t, m, wbEnter())
	if m.page != wbPageSessions || cmd == nil {
		t.Errorf("sessions entry page=%v cmd=%v", m.page, cmd)
	}
	settleTestAction(m)
	for i := range wbHomeItems {
		if m.busy {
			settleTestAction(m)
		}
		m.page = wbPageHome
		m.homeCursor = i
		m, _ = wbSend(t, m, wbEnter())
	}
	if m.busy {
		settleTestAction(m)
	}
	m.page = wbPageHome
	m, cmd = wbSend(t, m, wbRune('q'))
	if cmd == nil {
		t.Error("q did not quit")
	}
	m.page = wbPageProviders
	m, _ = wbSend(t, m, wbEsc())
	if m.page != wbPageHome {
		t.Errorf("providers Esc = %v", m.page)
	}
	m.page = wbPageOp
	m.form = newWBOpForm(mustOperation(t, "review"), m.cwd)
	m, _ = wbSend(t, m, wbEsc())
	if m.page != wbPageHome {
		t.Errorf("form Esc = %v", m.page)
	}
	m.page = wbPageOp
	m, _ = wbSend(t, m, wbCtrl('c'))
	if m.page != wbPageHome {
		t.Errorf("Ctrl+C left page %v", m.page)
	}
}

func TestWorkbenchConfirmations(t *testing.T) {
	m := testWorkbench(t)
	action := wbAction{label: "Delete", args: []string{"session", "rm", "s1"}, mode: wbCapture, confirm: "Delete session s1", yesFlag: true, returnPage: wbPageSessions}
	m.page = wbPageSessions
	updated, cmd := m.submitAction(action)
	m = updated.(*wbModel)
	if cmd != nil || m.page != wbPageConfirm {
		t.Fatalf("confirm page = %v cmd=%v", m.page, cmd)
	}
	m, _ = wbSend(t, m, wbRune('n'))
	if m.page != wbPageSessions || m.confirm != nil {
		t.Errorf("cancel = %v/%v", m.page, m.confirm)
	}
	m.page = wbPageSessions
	updated, cmd = m.submitAction(action)
	m = updated.(*wbModel)
	if cmd != nil || m.page != wbPageConfirm {
		t.Fatalf("second confirm page = %v", m.page)
	}
	m, cmd = wbSend(t, m, wbRune('y'))
	if cmd == nil || !m.busy {
		t.Errorf("confirm y cmd=%v busy=%v", cmd, m.busy)
	}
	settleTestAction(m)
}
