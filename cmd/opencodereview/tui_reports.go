// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 alibaba/open-code-review Contributors

package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"charm.land/bubbles/v2/textinput"
	"github.com/charmbracelet/x/ansi"
)

// wbPreviewLimit bounds the terminal preview, not the saved file.
const wbPreviewLimit = 2 << 20

// wbArtifact is one file produced by a workbench action. runErr records a
// failed command that still published a body, so the UI can say both things.
type wbArtifact struct {
	path   string
	format string
	label  string
	repo   string
	runErr error
	raw    bool // captured command stdout, not a report format
}

func (a *wbArtifact) isHTML() bool {
	return !a.raw && strings.EqualFold(filepath.Ext(a.path), ".html")
}

// wbOutput is the scrollable result page.
type wbOutput struct {
	title      string
	content    string
	path       string
	offset     int
	returnPage wbPage
	artifact   *wbArtifact
	truncated  bool
}

// wbSave is the Save as prompt for one artifact.
type wbSave struct {
	artifact *wbArtifact
	input    textinput.Model
	confirm  bool
	existing os.FileInfo
	err      string
}

func newWBSave(cwd string, artifact *wbArtifact) *wbSave {
	in := textinput.New()
	in.Prompt = ""
	in.SetWidth(52)
	base := filepath.Base(artifact.path)
	in.SetValue(filepath.Join(cwd, "ocr-report-"+base))
	in.Focus()
	return &wbSave{artifact: artifact, input: in}
}

// resolveWorkbenchDestination resolves a user path against the workbench
// directory and rejects targets that are not replaceable regular files.
func resolveWorkbenchDestination(cwd, raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", errors.New("a destination path is required")
	}
	if !filepath.IsAbs(raw) {
		raw = filepath.Join(cwd, raw)
	}
	raw = filepath.Clean(raw)
	if st, err := os.Stat(raw); err == nil && !st.Mode().IsRegular() {
		return "", fmt.Errorf("%s is not a regular file", raw)
	}
	parent := filepath.Dir(raw)
	if st, err := os.Stat(parent); err != nil || !st.IsDir() {
		return "", fmt.Errorf("directory does not exist: %s", parent)
	}
	return raw, nil
}

// saveWorkbenchArtifact streams src into a same-directory temporary file and
// atomically renames it onto dst. The source is never modified and a failed
// copy leaves any existing destination untouched.
func saveWorkbenchArtifact(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return fmt.Errorf("open report: %w", err)
	}
	defer in.Close()

	commitPath, err := resolveOutputCommitPath(dst)
	if err != nil {
		return err
	}
	tmp, err := createOutputTemp(filepath.Dir(commitPath))
	if err != nil {
		return fmt.Errorf("create temporary file for %s: %w", dst, err)
	}
	tmpPath := tmp.Name()
	fail := func(cause error) error {
		return errors.Join(cause, cleanupOutputTemp(tmp, tmpPath))
	}
	if _, err := io.Copy(tmp, in); err != nil {
		return fail(fmt.Errorf("copy report: %w", err))
	}
	if err := tmp.Sync(); err != nil {
		return fail(fmt.Errorf("sync report: %w", err))
	}
	if err := tmp.Close(); err != nil {
		return fail(fmt.Errorf("close report: %w", err))
	}
	if err := os.Rename(tmpPath, commitPath); err != nil {
		return fail(fmt.Errorf("replace %s: %w", commitPath, err))
	}
	return nil
}

// readWorkbenchArtifact renders an artifact preview. The save path always
// reads the original file, so truncation and sanitizing never change what is
// written to disk.
func readWorkbenchArtifact(artifact *wbArtifact) (content string, truncated bool, err error) {
	if artifact == nil {
		return "", false, errors.New("no report selected")
	}
	if artifact.isHTML() {
		return "HTML report written to:\n" + artifact.path + "\n\nOpen it in a browser to view the review.", false, nil
	}
	f, err := os.Open(artifact.path)
	if err != nil {
		return "", false, fmt.Errorf("open report: %w", err)
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, wbPreviewLimit+1))
	if err != nil {
		return "", false, fmt.Errorf("read report: %w", err)
	}
	if len(data) > wbPreviewLimit {
		data = data[:wbPreviewLimit]
		truncated = true
	}
	text := sanitizeTerminal(ansi.Strip(string(data)))
	if text == "" {
		return "(empty report)", truncated, nil
	}
	return text, truncated, nil
}

// readWorkbenchReport keeps the path-based preview entry used by tests and by
// callers that only know a path.
func readWorkbenchReport(path string) (string, error) {
	content, _, err := readWorkbenchArtifact(&wbArtifact{path: path, format: reportFormatForPath(path)})
	return content, err
}

func reportFormatForPath(path string) string {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".json":
		return "json"
	case ".sarif":
		return "sarif"
	case ".html":
		return "html"
	}
	return "text"
}

// publishedArtifact reports whether path is a regular file that this action
// wrote. prior is the pre-run identity for a chosen path; a temp path has none.
func publishedArtifact(path string, prior os.FileInfo) bool {
	now, err := os.Stat(path)
	if err != nil || !now.Mode().IsRegular() {
		return false
	}
	if prior == nil {
		return true
	}
	return !os.SameFile(prior, now)
}

func statWorkbenchPath(path string) os.FileInfo {
	info, err := os.Stat(path)
	if err != nil {
		return nil
	}
	return info
}
