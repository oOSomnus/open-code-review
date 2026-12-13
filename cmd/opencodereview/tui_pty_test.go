// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 alibaba/open-code-review Contributors

package main

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"testing"
	"time"
)

// TestOCRWorkbenchPTY is the opt-in terminal check: it drives a built OCR
// binary through a real PTY with util-linux script, navigates to Sessions, and
// quits. Unit tests cover every form and action without a terminal; this one
// proves the program actually starts, accepts keys, and restores the screen.
func TestOCRWorkbenchPTY(t *testing.T) {
	bin := os.Getenv("OCR_TUI_PTY_BIN")
	if bin == "" {
		t.Skip("set OCR_TUI_PTY_BIN to a built ocr binary to run the PTY check")
	}
	if runtime.GOOS == "windows" {
		t.Skip("uses util-linux script")
	}
	script, err := exec.LookPath("script")
	if err != nil {
		t.Skip("util-linux script is not installed")
	}
	if _, err := os.Stat(bin); err != nil {
		t.Fatalf("OCR_TUI_PTY_BIN: %v", err)
	}

	for _, tc := range []struct {
		name string
		args string
	}{
		{"bare ocr", ""},
		{"explicit tui", " tui"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			output := runWorkbenchPTY(t, script, bin, tc.args)
			if !strings.Contains(output, "OCR workbench") {
				t.Fatalf("workbench did not render its home page:\n%s", output)
			}
			if !strings.Contains(output, "Sessions") {
				t.Fatalf("workbench did not navigate to Sessions:\n%s", output)
			}
		})
	}
}

func runWorkbenchPTY(t *testing.T, script, bin, args string) string {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	command := fmt.Sprintf("stty cols 100 rows 30; %q%s", bin, args)
	cmd := exec.CommandContext(ctx, script, "-q", "-e", "-c", command, "/dev/null")
	env := make([]string, 0, len(os.Environ())+2)
	for _, entry := range os.Environ() {
		if strings.HasPrefix(entry, "TERM=") || strings.HasPrefix(entry, "OCR_HOME=") {
			continue
		}
		env = append(env, entry)
	}
	cmd.Env = append(env, "OCR_HOME="+t.TempDir(), "TERM=xterm-256color")
	stdin, err := cmd.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	var output bytes.Buffer
	cmd.Stdout = &output
	cmd.Stderr = &output
	if err := cmd.Start(); err != nil {
		t.Fatalf("start: %v", err)
	}
	go func() {
		time.Sleep(500 * time.Millisecond)
		// Down twice to Sessions, then open it.
		_, _ = io.WriteString(stdin, "\x1b[B\x1b[B\r")
		time.Sleep(800 * time.Millisecond)
		_, _ = io.WriteString(stdin, "\x1b")
		time.Sleep(300 * time.Millisecond)
		_, _ = io.WriteString(stdin, "\x1b")
		time.Sleep(200 * time.Millisecond)
		_, _ = io.WriteString(stdin, "q")
	}()
	if err := cmd.Wait(); err != nil {
		t.Fatalf("workbench exited with %v\n%s", err, output.String())
	}
	return output.String()
}
