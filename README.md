# Open Code Review

This is the personal fork of [Open Code Review](https://github.com/alibaba/open-code-review) maintained by [@oOSomnus](https://github.com/oOSomnus). It reads a Git diff, sends the changed code to a model, and prints review comments with file and line numbers. It can also review whole files, with or without a diff.

The Alibaba repository is the upstream source this fork syncs from. It is not the source of this fork's binary.

Translations: [简体中文](docs/i18n/README.zh-CN.md) | [日本語](docs/i18n/README.ja-JP.md) | [한국어](docs/i18n/README.ko-KR.md) | [Русский](docs/i18n/README.ru-RU.md) | [Türkçe](docs/i18n/README.tr-TR.md) | [Français](docs/i18n/README.fr-FR.md) | [Tiếng Việt](docs/i18n/README.vi-VN.md) | [Bahasa Indonesia](docs/i18n/README.id-ID.md) | [Português (Brasil)](docs/i18n/README.pt-BR.md)

## What You Need

- Access to this repository, through a clone you can pull from.
- Git 2.41 or newer.
- Go 1.26.10 or newer, to build the CLI.
- Make on Unix. On Windows, the `go` commands below work without Make.
- An API key or subscription for a model provider, or an existing Pi login.

Node.js and npm are not needed to build or run the CLI with built-in providers. The optional Pi backend needs them.

## Install

The fork does not publish npm packages. Build it from source:

```bash
git clone https://github.com/oOSomnus/open-code-review.git
cd open-code-review
make build
mkdir -p "$HOME/.local/bin"
install -m 0755 dist/opencodereview "$HOME/.local/bin/ocr"
```

`~/.local/bin` must be on your `PATH`. If another `ocr` appears first, the commands below will use it.

Check which build you are running:

```bash
ocr --version
```

`ocr --version` prints the version, commit, platform, and build date. `ocr version` also prints the upstream repository URL; that line records where the project came from, not which binary you installed.

### Windows

Build the executable and put it on `PATH`:

```powershell
go build -o ocr.exe ./cmd/opencodereview
```

## Connect a Model

```bash
ocr config provider
ocr config model
```

The first command asks for a provider and its credentials. The second picks a model. Both save to `~/.opencodereview/config.json`, and setup tests the connection when it finishes.

### Use Pi providers (optional)

Pi is a separate model backend that brings its own provider catalog and logins. OCR uses it only when you select a Pi provider.

```bash
ocr pi install
ocr pi providers
ocr pi login openai-codex
ocr pi models openai-codex
ocr config set provider pi:openai-codex
ocr config set model <model-id>
```

`ocr pi install` needs Node.js 22.19 or newer and npm. `ocr pi login` stores credentials in Pi's agent directory (`~/.pi/agent`, or the directory named by `PI_CODING_AGENT_DIR`), so an existing Pi login is reused. Choose the model ID from `ocr pi models`; do not paste a key into a command. See the [CLI reference](pages/src/content/docs/en/cli-reference.md) for the full `ocr pi` command list.

## Use the Workbench

`ocr tui` opens an interactive workbench for review, scan, sessions, reports, and provider setup:

```bash
ocr tui
```

Bare `ocr` opens the same workbench when it has no arguments, no flags, and both input and output are real terminals, unless `TERM` is `dumb`. Redirected input or output keeps the old behavior and prints help instead. Scripts should keep calling explicit subcommands such as `ocr review` and `ocr scan`; a bare `ocr` is not a scripting entry point.

In the workbench, use the arrow keys to move, Enter to open, Ctrl+K to search operations, and `q` to quit. The home screen lists Review changes, Scan files, Sessions, Reports, Providers & models, and the other tools.

To see which files a workspace review would include without calling a model:

```bash
ocr review --preview
```

## Review Code

Open a Git repository and run:

```bash
ocr review
```

That reviews staged, unstaged, and untracked changes. Other common forms:

```bash
ocr review --from main                 # this branch since main
ocr review --commit abc123             # one commit
ocr scan                               # whole files, no diff needed
ocr scan --path src                    # one directory
ocr review --format json --output out.json
```

To resume a review that stopped:

```bash
ocr session list
ocr review --from main --resume <session-id>
```

## Upstream Distribution

The npm package, Homebrew formula, install scripts, reusable GitHub Action, and published editor extensions all install the Alibaba upstream build, not this fork:

```bash
npm install -g @alibaba-group/open-code-review
brew install open-code-review
curl -fsSL https://open-codereview.ai/install.sh | sh
```

They are useful when you want the upstream release. Do not use them if you need this fork's code. The upstream documentation site is <https://open-codereview.ai>.

## Documentation

The site sources live in this repository:

- [Installation](pages/src/content/docs/en/installation.md)
- [Quick start](pages/src/content/docs/en/quickstart.md)
- [Configuration](pages/src/content/docs/en/configuration.md)
- [CLI reference](pages/src/content/docs/en/cli-reference.md)
- [Review rules](pages/src/content/docs/en/review-rules.md)
- [Integrations](pages/src/content/docs/en/integrations/coding-agents.md)
- [FAQ](pages/src/content/docs/en/faq.md)

To build the site locally, see [pages/README.md](pages/README.md). Deployment of the public site is limited to the upstream repository; this fork does not publish it.

## License

Apache-2.0. See [LICENSE](LICENSE).
