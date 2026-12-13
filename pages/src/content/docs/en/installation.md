---
title: Installation
sidebar:
  order: 4
---

This fork is built from source. The npm package, Homebrew formula, install scripts, GitHub releases, and published editor extensions belong to the upstream Alibaba project; they do not contain this fork's code. The [Upstream distribution](#upstream-distribution-alibaba) section below covers them for readers who want that build instead.

## Build from source (fork)

### Prerequisites

- Access to `oOSomnus/open-code-review`, through a clone you can pull from.
- [Go ≥ 1.26.10](https://go.dev/dl/)
- [Git 2.41+](https://git-scm.com/)
- [Make](https://www.gnu.org/software/make/) on Unix. On Windows, build with `go` directly.

Node.js and npm are not needed to build the CLI. They are only needed for the optional Pi model backend or for the documentation site.

### Build

```bash
git clone https://github.com/oOSomnus/open-code-review.git
cd open-code-review
make build
```

`make build` writes `dist/opencodereview` (`dist/opencodereview.exe` on Windows).

### Install

Put the built binary on your `PATH` as `ocr`:

```bash
mkdir -p "$HOME/.local/bin"
install -m 0755 dist/opencodereview "$HOME/.local/bin/ocr"
```

If `~/.local/bin` is not already on `PATH`, add it to your shell profile. On Windows:

```powershell
go build -o ocr.exe ./cmd/opencodereview
```

Then move `ocr.exe` into a directory that is on `PATH`.

### Update

Return to the fork's `main`, update it, rebuild, and replace the binary:

```bash
git switch main
git fetch origin
git pull --ff-only
make build
install -m 0755 dist/opencodereview "$HOME/.local/bin/ocr"
```

If `git pull --ff-only` fails, the local `main` has diverged. Inspect it and resolve the branch state before rebuilding; do not reset work you have not reviewed.

### Build for another platform

```bash
make build-linux-amd64
make build-linux-arm64
make build-darwin-amd64
make build-darwin-arm64
make build-windows-amd64   # Windows (x86_64)
make build-windows-arm64   # Windows (ARM64)
make build-all             # all six at once
make sha256sum             # also produce sha256sum.txt
```

`make dist` runs `clean → build-all → sha256sum` and writes a `VERSION` file next to the binaries.

### Run tests

```bash
make test               # LC_ALL=C go test -v -race -count=1
```

## Upstream distribution (Alibaba)

Nothing in this section installs this fork. These channels download or build the Alibaba upstream project, so their version, defaults, update behavior, and signing apply instead of this repository's.

### NPM

```bash
npm install -g @alibaba-group/open-code-review
```

The wrapper checks the npm registry in the background and updates itself by default, with an 18-minute cooldown between checks. Tune it with `OCR_UPDATE_INTERVAL` (minutes), or disable it with:

```bash
export OCR_NO_UPDATE=1
```

To remove the upstream package:

```bash
npm uninstall -g @alibaba-group/open-code-review
```

### Homebrew (macOS / Linux)

```bash
brew install open-code-review
brew upgrade open-code-review
```

### Install script (curl | sh)

```bash
curl -fsSL https://open-codereview.ai/install.sh | sh
```

The script wraps the upstream GitHub release binary download with checksum verification. It honours three environment variables:

| Variable | Default | Purpose |
|---|---|---|
| `OCR_INSTALL_DIR` | `/usr/local/bin` | Where to place the binary. |
| `OCR_VERSION` | latest upstream release | Pin an upstream release tag (e.g. `v1.2.3`). |
| `OCR_GITHUB_MIRROR` | *(unset)* | Download the binary and checksum through a GitHub mirror domain (e.g. `gh-proxy.com`). |

This upstream script supports `darwin` and `linux` on `amd64` / `arm64`. On Windows, use the upstream PowerShell installer:

```powershell
irm https://open-codereview.ai/install.ps1 | iex
```

It honours the same variables through `$env:OCR_INSTALL_DIR`, `$env:OCR_VERSION`, and `$env:OCR_GITHUB_MIRROR`. Its default location is `%LOCALAPPDATA%\Programs\ocr`.

#### Using a GitHub mirror

A mirror domain lets the upstream installer fetch its release binary and checksum where GitHub is slow:

```bash
export OCR_GITHUB_MIRROR='YOUR_MIRROR_DOMAIN'
```

The value is a bare domain name: no `https://` scheme and no trailing slash. It is a path-prefix mirror, so the binary comes from `https://<mirror>/github.com/alibaba/open-code-review/releases/download/<version>/…`; domain-substitution mirrors do not match. Version resolution still calls the GitHub API directly; pin `OCR_VERSION` to skip it.

> **Security note:** The mirror is a third-party service. In mirror mode both the binary and its `sha256sum.txt` come from that service, so a malicious mirror can serve a tampered binary with a matching checksum. Verify against the upstream `sha256sum.txt` on the [releases page](https://github.com/alibaba/open-code-review/releases) when you cannot trust the mirror.

### GitHub Release binary

The upstream project publishes static binaries for macOS, Linux, and Windows:

```bash
# macOS (Apple Silicon)
curl -Lo ocr https://github.com/alibaba/open-code-review/releases/latest/download/opencodereview-darwin-arm64
chmod +x ocr && sudo mv ocr /usr/local/bin/ocr

# Linux x86_64
curl -Lo ocr https://github.com/alibaba/open-code-review/releases/latest/download/opencodereview-linux-amd64
chmod +x ocr && sudo mv ocr /usr/local/bin/ocr
```

Each release also publishes `sha256sum.txt`:

```bash
curl -LO https://github.com/alibaba/open-code-review/releases/latest/download/sha256sum.txt
shasum -a 256 -c sha256sum.txt --ignore-missing
```

For Windows assets, replace the URL with `opencodereview-windows-amd64.exe` or `opencodereview-windows-arm64.exe`.

## Verifying the install

```bash
ocr --version                         # version, commit, platform, build date
ocr version                           # also prints the upstream repository URL
which ocr                             # the binary your shell resolves
```

`ocr version` prints `https://github.com/alibaba/open-code-review` as a record of where the project came from. It does not prove which binary you installed; use the build date and commit from `ocr --version` for that.

If you see "command not found", check that the install directory is on `PATH`:

```bash
echo "$PATH"
```

## Enable shell completion (optional)

`ocr` supports tab completion for bash, zsh, fish, and PowerShell.

```bash
# bash
source <(ocr completion bash)

# zsh
ocr completion zsh > "${fpath[1]}/_ocr"
```

See the [CLI reference](../cli-reference/#ocr-completion) for fish, PowerShell, and persistent setup instructions.

## Where OCR stores state

The CLI uses `~/.opencodereview` when `OCR_HOME` is unset or empty. To use another directory, set `OCR_HOME` to an absolute path before running OCR. On macOS or Linux:

```bash
export OCR_HOME=/data/ocr
```

Existing data is not migrated automatically. Copy your config and sessions before switching.

| Path | What it holds |
|---|---|
| `<storage>/config.json` | LLM endpoint, language, telemetry config (managed by `ocr config set`). |
| `<storage>/rule.json` | Optional global review rules. |
| `<storage>/sessions/<encoded-repo-path>/<session-id>.jsonl` | Streaming JSONL transcript of every review session, used by `ocr viewer`. |
| `~/.opencodereview/{last-update-check,update.lock,update-available}` | Update-check state written by the upstream npm wrapper. The static binary does not write it. |
| `<repo>/.opencodereview/rule.json` | Optional per-project review rules — safe to commit. |

## See Also

- [QuickStart](../quickstart/) — configure a model and run your first review.
- [Configuration](../configuration/) — every environment variable and config key OCR honours.
- [Contributing](../contributing/) — build, test, and send changes to this fork.
