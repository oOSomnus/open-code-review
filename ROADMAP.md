# Roadmap

This is a personal fork of [alibaba/open-code-review](https://github.com/alibaba/open-code-review). Its direction is set by the fork owner, not by the upstream project's published plans.

## Working Today

- **Diff review and full-file scans.** `ocr review` checks Git changes against path-specific rules; `ocr scan` reviews whole files without needing a diff. `ocr review --effort high` runs three review rounds.
- **Behavior and impact analysis.** For a commit or branch range, add `--analysis` to get a report alongside line-level findings. The native skill requests analysis by default for workspace, commit, and range reviews; the CLI still requires the flag.
- **Native and delegated review.** Native review uses OCR's configured provider. Delegation mode selects files and resolves rules in OCR while the host coding agent performs the review with its own model.
- **Interactive terminal workbench.** Run `ocr tui`, or bare `ocr` in an interactive terminal, to reach review, scan, sessions, reports, and provider setup from one screen. Scripts should keep calling explicit subcommands; a bare `ocr` with redirected streams still prints help.
- **Pi model backend.** `ocr pi` installs and manages the optional Pi SDK so OCR can use Pi providers and existing Pi logins. It needs Node.js and npm; the built-in providers do not.
- **Editor, agent, and CI integrations.** The VS Code extension and IntelliJ IDEA plugin show findings inline. Agent plugins and skills cover coding agents outside the editor, and the CI examples cover pipelines.
- **External tools via MCP.** `ocr review` acts as an MCP client and calls tools on configured servers.
- **Review sessions.** Resume an interrupted review or scan, compare findings between sessions, or replay a run in the session viewer.

## Direction

The owner will keep developing features in this fork and sync upstream changes when they are useful. There is no dated feature plan or public delivery commitment. Work that only exists in the upstream repository is documented there; see the [Upstream roadmap](https://github.com/alibaba/open-code-review/blob/main/ROADMAP.md) for that project's plans.

## Compatibility

The fork tracks upstream where practical, but local behavior, documentation, and distribution differ. Treat this repository and the upstream repository as separate sources of truth, and read the documentation that ships with the checkout you run.
