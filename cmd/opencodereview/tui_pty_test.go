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
	"sync"
	"testing"
	"time"
)

// syncOutput collects PTY output while the test polls it for a marker.
type syncOutput struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (s *syncOutput) Write(p []byte) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.b.Write(p)
}

func (s *syncOutput) String() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.b.String()
}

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
	version, err := exec.Command(script, "--version").Output()
	if err != nil || !strings.Contains(string(version), "util-linux") {
		t.Skip("the util-linux implementation of script is required for -q -e -c")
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
			if !strings.Contains(output, "No sessions yet. Start one from Review or Scan.") {
				t.Fatalf("workbench did not open the Sessions page:\n%s", output)
			}
		})
	}
}

func runWorkbenchPTY(t *testing.T, script, bin, args string) string {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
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
	output := &syncOutput{}
	cmd.Stdout = output
	cmd.Stderr = output
	if err := cmd.Start(); err != nil {
		t.Fatalf("start: %v", err)
	}
	settled := false
	defer func() {
		if settled {
			return
		}
		_ = stdin.Close()
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
	}()

	waitFor := func(marker string) {
		t.Helper()
		deadline := time.Now().Add(10 * time.Second)
		for !strings.Contains(output.String(), marker) {
			if time.Now().After(deadline) {
				t.Fatalf("workbench never rendered %q:\n%s", marker, output.String())
			}
			time.Sleep(50 * time.Millisecond)
		}
	}
	write := func(keys string) {
		t.Helper()
		if _, err := io.WriteString(stdin, keys); err != nil {
			t.Fatalf("write to workbench: %v\n%s", err, output.String())
		}
	}

	waitFor("OCR workbench")
	// Down twice to Sessions, then open it.
	write("\x1b[B\x1b[B\r")
	waitFor("No sessions yet. Start one from Review or Scan.")
	write("\x1b")
	time.Sleep(300 * time.Millisecond)
	write("q")
	if err := cmd.Wait(); err != nil {
		t.Fatalf("workbench exited with %v\n%s", err, output.String())
	}
	settled = true
	return output.String()
}
