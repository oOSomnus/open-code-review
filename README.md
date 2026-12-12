# Open Code Review

`ocr` reads a Git diff, sends the changed code to a model, and prints review
comments with file and line numbers. It can also review whole files, with or
without a diff.

## What you need

- Git 2.41 or newer.
- Go 1.26.10 or newer, to build the CLI.
- An API key or subscription for a model provider you want to use.

## Install

This fork is not published to npm, so build it from source:

```bash
git clone https://github.com/oOSomnus/open-code-review.git
cd open-code-review
make build
install -m 0755 dist/opencodereview ~/.local/bin/ocr
```

`~/.local/bin` must be on your `PATH`. On Windows, build `ocr.exe` with
`go build -o ocr.exe ./cmd/opencodereview` and put it on `PATH`.

The npm package and the install script point at the upstream Alibaba
repository. Do not use them if you want this fork's build.

Check the install:

```bash
ocr --version
```

## Connect a model

```bash
ocr config provider
ocr config model
```

The first command asks for a provider and its credentials. The second picks a
model. Both save to `~/.opencodereview/config.json`, and the setup tests the
connection when it finishes.

If you already use Pi, you can reuse its providers and logins. This needs
Node.js 22.19 or newer and npm:

```bash
ocr pi install
ocr pi login openai-codex          # OAuth; add --api-key to store a key instead
ocr pi providers                   # list provider ids
ocr pi models openai-codex         # list model ids
ocr config set provider pi:openai-codex
ocr config set model <model-id>
```

## Review code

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

## Learn more

The full manual is at https://open-codereview.ai/docs. It covers review rules,
custom providers, CI setup, and the session viewer.

## License

Apache-2.0
