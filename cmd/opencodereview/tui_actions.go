// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 alibaba/open-code-review Contributors

package main

import (
	"sort"
	"strings"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

// wbRunMode decides how one predefined OCR command reaches the terminal.
type wbRunMode int

const (
	// wbCapture runs in the background and collects stdout and stderr.
	wbCapture wbRunMode = iota
	// wbTerminal hands the terminal to the child for interactive input.
	wbTerminal
	// wbLocal mutates the config in this process, never through argv.
	wbLocal
)

// wbArgSpec describes one positional argument of an operation. required means
// the row must be supplied; allowEmpty admits an explicit empty value (for
// example `config set key ""`).
type wbArgSpec struct {
	label      string
	required   bool
	allowEmpty bool
	repeat     bool
}

// wbOperation is one public OCR command together with its curated inputs.
type wbOperation struct {
	path         string
	label        string
	cmd          *cobra.Command
	args         []wbArgSpec
	mode         wbRunMode
	reloadConfig bool
	// confirm names the object being changed when the action needs a
	// confirmation step first.
	confirm string
	// yesFlag appends --yes after the confirmation, so the child does not
	// prompt a second time.
	yesFlag bool
	// mainFlags are shown before "More options"; the rest live behind it.
	mainFlags map[string]bool
	// mergedFlags are represented by a curated control instead of a plain row.
	mergedFlags map[string]bool
}

type wbOperationSpec struct {
	path         string
	label        string
	args         []wbArgSpec
	mode         wbRunMode
	reloadConfig bool
	confirm      string
	yesFlag      bool
	main         []string
}

var wbOperationSpecs = []wbOperationSpec{
	{path: "review", label: "Review changes", mode: wbTerminal, main: []string{"repo", "background", "background-file", "resume", "provider", "model", "model-effort", "format", "preview", "analysis"}},
	{path: "scan", label: "Scan files", mode: wbTerminal, main: []string{"repo", "path", "background", "preview", "resume", "provider", "model", "model-effort", "format"}},
	{path: "session list", label: "List sessions", main: []string{"repo", "branch", "limit", "json"}},
	{path: "session show", label: "Show session", args: []wbArgSpec{{label: "Session ID", required: true}}},
	{path: "session comments", label: "Session comments", args: []wbArgSpec{{label: "Session ID", required: true}}, main: []string{"severity", "category", "json"}},
	{path: "session compare", label: "Compare sessions", args: []wbArgSpec{{label: "Before session ID", required: true}, {label: "After session ID", required: true}}, main: []string{"json"}},
	{path: "session export", label: "Export session HTML", args: []wbArgSpec{{label: "Session ID (blank = latest)"}}, main: []string{"repo"}},
	{path: "session rm", label: "Delete session", args: []wbArgSpec{{label: "Session ID", required: true}}, confirm: "Delete this session and its Analysis files", yesFlag: true, main: []string{"repo"}},
	{path: "config provider", label: "Configure provider", mode: wbTerminal, reloadConfig: true},
	{path: "config model", label: "Select model (wizard)", mode: wbTerminal, reloadConfig: true},
	{path: "config model-effort", label: "Set reasoning effort", args: []wbArgSpec{{label: "Provider", required: true}, {label: "Model", required: true}, {label: "Level (blank = show saved)", allowEmpty: true}}, reloadConfig: true},
	{path: "config set", label: "Set configuration value", args: []wbArgSpec{{label: "Key", required: true}, {label: "Value", required: true, allowEmpty: true}}, mode: wbLocal, reloadConfig: true},
	{path: "config unset", label: "Remove configuration value", args: []wbArgSpec{{label: "Key", required: true}}, confirm: "Remove this configuration value", reloadConfig: true},
	{path: "llm test", label: "Test connection", main: []string{"provider", "model", "model-effort"}},
	{path: "llm providers", label: "List LLM providers", main: []string{"json"}},
	{path: "llm models", label: "List ChatGPT models"},
	{path: "pi install", label: "Install Pi SDK", mode: wbTerminal},
	{path: "pi providers", label: "List Pi providers", main: []string{"json"}},
	{path: "pi models", label: "List Pi models", args: []wbArgSpec{{label: "Provider (blank = all)"}}, main: []string{"json"}},
	{path: "pi login", label: "Sign in to Pi", args: []wbArgSpec{{label: "Provider", required: true}}, mode: wbTerminal, reloadConfig: true},
	{path: "pi status", label: "Pi credential status", args: []wbArgSpec{{label: "Provider", required: true}}},
	{path: "pi logout", label: "Sign out of Pi", args: []wbArgSpec{{label: "Provider", required: true}}, confirm: "Remove the stored Pi credential for this provider", reloadConfig: true},
	{path: "auth login", label: "Sign in with ChatGPT", mode: wbTerminal, reloadConfig: true},
	{path: "auth status", label: "ChatGPT status"},
	{path: "auth logout", label: "Sign out of ChatGPT", confirm: "Revoke the ChatGPT session and clear local tokens", reloadConfig: true},
	{path: "auth select", label: "Select ChatGPT account", args: []wbArgSpec{{label: "Client ID", required: true}}, reloadConfig: true},
	{path: "delegate preview", label: "Delegate preview", main: []string{"repo", "commit", "from", "to", "format"}},
	{path: "delegate rule", label: "Delegate rules", args: []wbArgSpec{{label: "Path", required: true, repeat: true}}, main: []string{"repo", "commit", "from", "to", "format"}},
	{path: "rules check", label: "Check rules", args: []wbArgSpec{{label: "File path", required: true}}},
	{path: "viewer", label: "Open session viewer", mode: wbTerminal},
	{path: "completion", label: "Generate shell completion", args: []wbArgSpec{{label: "Shell", required: true}}},
	{path: "version", label: "Version"},
}

// wbMergedFlags lists flags that a curated control owns, so the generic flag
// rows do not duplicate them.
func wbMergedFlags(path string) map[string]bool {
	switch path {
	case "review":
		return map[string]bool{"output": true, "output-temp": true, "commit": true, "from": true, "to": true}
	case "scan", "session export":
		return map[string]bool{"output": true, "output-temp": true}
	}
	return nil
}

// wbOperations resolves the static table against the live Cobra tree.
func wbOperations() []wbOperation {
	ops := make([]wbOperation, 0, len(wbOperationSpecs))
	for _, spec := range wbOperationSpecs {
		cmd := wbFindCommand(spec.path)
		if cmd == nil {
			continue
		}
		op := wbOperation{
			path:         spec.path,
			label:        spec.label,
			cmd:          cmd,
			args:         append([]wbArgSpec(nil), spec.args...),
			mode:         spec.mode,
			reloadConfig: spec.reloadConfig,
			confirm:      spec.confirm,
			yesFlag:      spec.yesFlag,
			mainFlags:    map[string]bool{},
			mergedFlags:  wbMergedFlags(spec.path),
		}
		for _, name := range spec.main {
			op.mainFlags[name] = true
		}
		ops = append(ops, op)
	}
	sort.Slice(ops, func(i, j int) bool { return ops[i].path < ops[j].path })
	return ops
}

func wbFindCommand(path string) *cobra.Command {
	parts := strings.Fields(path)
	cmd, _, err := rootCmd.Find(parts)
	if err != nil || cmd == nil {
		return nil
	}
	if strings.TrimPrefix(cmd.CommandPath(), "ocr ") != path {
		return nil
	}
	return cmd
}

// wbPublicLeaves returns every runnable command the workbench must expose.
// Parents that only print help and the workbench entry are not leaves.
func wbPublicLeaves() []*cobra.Command {
	var leaves []*cobra.Command
	var walk func(*cobra.Command)
	walk = func(cmd *cobra.Command) {
		if len(cmd.Commands()) == 0 {
			if cmd.Name() == "help" {
				return
			}
			leaves = append(leaves, cmd)
			return
		}
		for _, child := range cmd.Commands() {
			if child.Hidden || child.Name() == "tui" || child.Name() == "help" {
				continue
			}
			walk(child)
		}
	}
	walk(rootCmd)
	return leaves
}

// wbOperationFlags returns the local and inherited flags a form must cover,
// sorted by name.
func wbOperationFlags(cmd *cobra.Command) []*pflag.Flag {
	seen := map[string]bool{}
	var flags []*pflag.Flag
	add := func(flag *pflag.Flag) {
		if flag.Hidden || flag.Name == "help" || seen[flag.Name] {
			return
		}
		seen[flag.Name] = true
		flags = append(flags, flag)
	}
	cmd.LocalNonPersistentFlags().VisitAll(add)
	cmd.InheritedFlags().VisitAll(add)
	sort.Slice(flags, func(i, j int) bool { return flags[i].Name < flags[j].Name })
	return flags
}

// wbStaticChoices reads the closed value set recorded by
// registerStaticFlagChoices.
func wbStaticChoices(flag *pflag.Flag) []string {
	if flag == nil || flag.Annotations == nil {
		return nil
	}
	raw, ok := flag.Annotations["ocr.static-enum"]
	if !ok || len(raw) == 0 || raw[0] == "" {
		return nil
	}
	return strings.Split(raw[0], ",")
}

// wbInvocation is one argument set for an operation. Flags are kept raw so an
// explicit empty value is distinct from an omitted flag.
type wbInvocation struct {
	positionals []string
	flags       map[string]string
}

// argv renders the invocation as command segments, sorted --name=value flags,
// then positional arguments after --. No shell is involved.
func (in wbInvocation) argv(op wbOperation) []string {
	argv := strings.Fields(op.path)
	names := make([]string, 0, len(in.flags))
	for name := range in.flags {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		argv = append(argv, "--"+name+"="+in.flags[name])
	}
	if len(in.positionals) > 0 {
		argv = append(argv, "--")
		argv = append(argv, in.positionals...)
	}
	return argv
}

// wbSearchOperations keeps operations whose label, path or alias contains
// every whitespace-separated term.
func wbSearchOperations(ops []wbOperation, query string) []wbOperation {
	terms := strings.Fields(strings.ToLower(query))
	if len(terms) == 0 {
		return ops
	}
	var matches []wbOperation
	for _, op := range ops {
		haystack := strings.ToLower(op.label + " " + op.path)
		if op.cmd != nil {
			haystack += " " + strings.ToLower(strings.Join(op.cmd.Aliases, " "))
		}
		matched := true
		for _, term := range terms {
			if !strings.Contains(haystack, term) {
				matched = false
				break
			}
		}
		if matched {
			matches = append(matches, op)
		}
	}
	return matches
}

func wbOperationByPath(ops []wbOperation, path string) (wbOperation, bool) {
	for _, op := range ops {
		if op.path == path {
			return op, true
		}
	}
	return wbOperation{}, false
}
