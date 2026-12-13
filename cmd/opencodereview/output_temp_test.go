// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 alibaba/open-code-review Contributors

package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/alibaba/open-code-review/internal/model"
	"github.com/alibaba/open-code-review/internal/session"
)

// setTempRoot points the system temporary directory at dir and returns it, so
// tests can see exactly what a temporary report created.
func setTempRoot(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	t.Setenv("TMPDIR", dir)
	t.Setenv("TMP", dir)
	t.Setenv("TEMP", dir)
	return dir
}

// onlyTempReport returns the single report tempReportPath created under root.
func onlyTempReport(t *testing.T, root, ext string) (path string, dir string) {
	t.Helper()
	matches, err := filepath.Glob(filepath.Join(root, "ocr-report-*", "report"+ext))
	if err != nil {
		t.Fatalf("glob: %v", err)
	}
	if len(matches) != 1 {
		t.Fatalf("temporary reports = %v, want exactly one", matches)
	}
	return matches[0], filepath.Dir(matches[0])
}

func TestTempReportPathFormats(t *testing.T) {
	root := setTempRoot(t)
	want := map[string]string{"text": ".txt", "json": ".json", "sarif": ".sarif", "html": ".html"}
	for format, ext := range want {
		path, err := tempReportPath(format)
		if err != nil {
			t.Fatalf("tempReportPath(%q): %v", format, err)
		}
		if !filepath.IsAbs(path) {
			t.Errorf("tempReportPath(%q) = %q, want an absolute path", format, path)
		}
		if got := filepath.Ext(path); got != ext {
			t.Errorf("tempReportPath(%q) ext = %q, want %q", format, got, ext)
		}
		if filepath.Dir(filepath.Dir(path)) != root {
			t.Errorf("tempReportPath(%q) = %q, want it under %s", format, path, root)
		}
		if _, err := os.Stat(path); !os.IsNotExist(err) {
			t.Errorf("tempReportPath(%q) created the report before any write", format)
		}
	}
	if _, err := tempReportPath("yaml"); err == nil {
		t.Error("tempReportPath accepted an unsupported format")
	}
}

func TestResolveReportOutputWithoutTempKeepsPath(t *testing.T) {
	for _, path := range []string{"", "-", "out/report.json"} {
		got, cleanup, err := resolveReportOutput(path, false, "json")
		if err != nil {
			t.Fatalf("resolveReportOutput(%q): %v", path, err)
		}
		if got != path {
			t.Errorf("path = %q, want %q", got, path)
		}
		cleanup()
	}
}

func TestCleanupTempReport(t *testing.T) {
	t.Run("empty directory is removed", func(t *testing.T) {
		root := setTempRoot(t)
		path, err := tempReportPath("text")
		if err != nil {
			t.Fatal(err)
		}
		cleanupTempReport(path)
		if entries, err := os.ReadDir(root); err != nil || len(entries) != 0 {
			t.Fatalf("temporary root entries = %v, err = %v; want empty", entries, err)
		}
	})

	t.Run("published report keeps its directory", func(t *testing.T) {
		setTempRoot(t)
		path, err := tempReportPath("text")
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte("report"), 0o600); err != nil {
			t.Fatal(err)
		}
		cleanupTempReport(path)
		if got, err := os.ReadFile(path); err != nil || string(got) != "report" {
			t.Fatalf("published report = %q, err = %v; want it preserved", got, err)
		}
	})
}

func TestReviewPreviewOutputTemp(t *testing.T) {
	freshOCRHome(t)
	repo := initTestGitRepo(t)
	gitCommitFile(t, repo, "main.go", "package main\n", "add main")
	root := setTempRoot(t)

	stdout := captureStdout(t, func() {
		stderr := captureStderr(t, func() {
			err := executeReview(reviewOptions{
				repoDir:      repo,
				commit:       "HEAD",
				outputFormat: "json",
				outputTemp:   true,
				preview:      true,
			})
			if err != nil {
				t.Fatalf("executeReview: %v", err)
			}
		})
		if !strings.Contains(stderr, "Results written to") {
			t.Errorf("stderr = %q, want the result path hint", stderr)
		}
	})
	if strings.TrimSpace(stdout) != "" {
		t.Errorf("stdout = %q, want the report only in the temporary file", stdout)
	}

	path, dir := onlyTempReport(t, root, ".json")
	body, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read temporary report: %v", err)
	}
	var preview map[string]any
	if err := json.Unmarshal(body, &preview); err != nil {
		t.Fatalf("temporary report is not JSON: %v\n%s", err, body)
	}
	if runtime.GOOS != "windows" {
		info, err := os.Stat(dir)
		if err != nil {
			t.Fatal(err)
		}
		if perm := info.Mode().Perm(); perm&0o077 != 0 {
			t.Errorf("temporary report directory mode = %o, want it private", perm)
		}
	}
}

func TestScanPreviewOutputTemp(t *testing.T) {
	freshOCRHome(t)
	repo := initTestGitRepo(t)
	gitCommitFile(t, repo, "main.go", "package main\n", "add main")
	root := setTempRoot(t)

	captureStdout(t, func() {
		if err := executeScan(scanOptions{
			repoDir:      repo,
			outputFormat: "text",
			outputTemp:   true,
			preview:      true,
		}); err != nil {
			t.Fatalf("executeScan: %v", err)
		}
	})

	path, _ := onlyTempReport(t, root, ".txt")
	body, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(body), "main.go") {
		t.Errorf("scan report missing main.go:\n%s", body)
	}
}

func TestSessionExportOutputTemp(t *testing.T) {
	freshOCRHome(t)
	repo := t.TempDir()
	sh := session.New(repo, "main", "test-model", session.SessionOptions{
		ReviewMode: session.ReviewModeCommit,
		DiffCommit: "abc123",
	})
	sh.RecordReviewItemDone("a.go", "a.go", "a.go", "fp-a", []model.LlmComment{{Path: "a.go", Content: "note"}})
	sh.Finalize()

	root := setTempRoot(t)
	prevRepo, prevOut, prevTemp := sessionExportRepoDir, sessionExportOutput, sessionExportTemp
	t.Cleanup(func() {
		sessionExportRepoDir, sessionExportOutput, sessionExportTemp = prevRepo, prevOut, prevTemp
	})
	sessionExportRepoDir, sessionExportOutput, sessionExportTemp = repo, "", true

	captureStderr(t, func() {
		if err := runSessionExport(sh.SessionID); err != nil {
			t.Fatalf("runSessionExport: %v", err)
		}
	})

	path, _ := onlyTempReport(t, root, ".html")
	body, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(body), "<!DOCTYPE html>") {
		t.Errorf("temporary export is not an HTML page:\n%s", body)
	}
}

func TestOutputTempRejectsExplicitOutput(t *testing.T) {
	_, err := parseReviewFlags([]string{"--output=-", "--output-temp"})
	if err == nil || !strings.Contains(err.Error(), "output-temp") {
		t.Fatalf("error = %v, want a mutually-exclusive flag error", err)
	}
	_, err = parseScanFlags([]string{"--output=", "--output-temp"})
	if err == nil || !strings.Contains(err.Error(), "output-temp") {
		t.Fatalf("error = %v, want a mutually-exclusive flag error", err)
	}
}

func TestOutputTempFailureLeavesNoDirectory(t *testing.T) {
	freshOCRHome(t)
	root := setTempRoot(t)

	err := executeReview(reviewOptions{
		repoDir:      filepath.Join(t.TempDir(), "missing"),
		outputFormat: "text",
		outputTemp:   true,
	})
	if err == nil {
		t.Fatal("expected a missing-repository error")
	}
	entries, readErr := os.ReadDir(root)
	if readErr != nil {
		t.Fatal(readErr)
	}
	if len(entries) != 0 {
		t.Errorf("temporary root entries = %v, want none after a run that published no report", entries)
	}
}
