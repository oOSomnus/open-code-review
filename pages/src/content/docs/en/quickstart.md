---
title: QuickStart
sidebar:
  order: 3
---

Get your first code review running in a few minutes.

## Prerequisites

- **Git ≥ 2.41**
- **Go ≥ 1.26.10**, to build this fork from source.
- **An LLM API key or an existing Pi login**, unless you use [Delegation Mode](../integrations/delegate/), where the host agent supplies the model.

Node.js and npm are not needed for the built-in providers. They are only needed for the optional Pi backend.

## Step 1 — Install the CLI

This fork is not published to npm. Build it from source:

```bash
git clone https://github.com/oOSomnus/open-code-review.git
cd open-code-review
make build
mkdir -p "$HOME/.local/bin"
install -m 0755 dist/opencodereview "$HOME/.local/bin/ocr"
```

```bash
ocr --version
```

> See [Installation](../installation/) for the Windows build, update steps, and the upstream Alibaba distribution channels, which install a different build.

## Step 2 — Configure an LLM

> If you're using [Delegation Mode](../integrations/delegate/) (e.g. running inside Claude Code), the host agent supplies the model — skip to Step 4.

```bash
ocr config provider
```

It lets you pick a built-in or custom provider, enter an API key, choose a model, saves everything to the config file, and then runs `ocr llm test` once to verify the endpoint. To switch models later:

```bash
ocr config model
```

### Alternative: non-interactive command

In CI or a no-TUI environment, write to the same config directly with `ocr config set`:

```bash
ocr config set provider                    anthropic
ocr config set model                       claude-opus-5-5
ocr config set providers.anthropic.api_key sk-ant-xxxxxxxxxx
```

## Step 3 — Test connectivity

```bash
ocr llm test
```

If you get an error like `no valid LLM endpoint configured`, recheck the Step 2 config. A 401 / 403 means the token is wrong or expired.

## Step 4 — Run your first review

Move into any Git repository and run:

```bash
cd path/to/your-repo

# Workspace mode — reviews staged + unstaged + untracked changes (default)
ocr review

# Branch range — reviews feature-branch's changes since it diverged from main (merge-base mode)
ocr review --from main --to feature-branch

# Single commit — reviews the diff that commit introduced
ocr review --commit abc123
```

> See [CLI Reference](../cli-reference/) for the complete list of `ocr review` flags (concurrency tuning, output format, audience mode, background context, and more) plus every other sub-command.

### Want to see what would be reviewed first?

```bash
ocr review --preview              # workspace
ocr review -c abc123 --preview    # commit
```

### Prefer a terminal UI?

`ocr tui` opens a workbench with Review changes, Scan files, Sessions, Reports, and Providers & models in one screen. Bare `ocr` opens the same workbench when it has no arguments or flags and both input and output are terminals; redirected streams print help instead. Scripts should keep calling `ocr review` and `ocr scan` explicitly. See the [CLI reference](../cli-reference/#ocr-tui) for keys and behavior.

### JSON output for systems

`--audience agent` suppresses the human-friendly progress UI so the only thing on stdout is the JSON / final summary — exactly what an upstream agent or CI script wants.

```bash
ocr review --format json --audience agent > review.json
```

## See Also

- [Installation](../installation/) — every install method and OCR's state directory.
- [Configuration](../configuration/) — every env var, config key, and built-in provider.
- [CLI Reference](../cli-reference/) — every sub-command, flag, and output mode.
- [Review Rules](../review-rules/) — customize what gets reviewed.
- [Integrations](../integrations/coding-agents/) — set up OCR in your coding agent or run it in [CI/CD](../integrations/ci/).
- [FAQ](../faq/) — known errors and remedies.
