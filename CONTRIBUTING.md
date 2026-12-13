# Contributing to Open Code Review

This repository is a personal fork of [alibaba/open-code-review](https://github.com/alibaba/open-code-review). Development, issues, and pull requests happen here, in `oOSomnus/open-code-review`. The Alibaba repository is the upstream source this fork syncs from; it is not a contribution target.

[简体中文版](docs/i18n/CONTRIBUTING.zh-CN.md) | [日本語版](docs/i18n/CONTRIBUTING.ja-JP.md) | [한국어](docs/i18n/CONTRIBUTING.ko-KR.md) | [Русский](docs/i18n/CONTRIBUTING.ru-RU.md) | [Türkçe](docs/i18n/CONTRIBUTING.tr-TR.md) | [Tiếng Việt](docs/i18n/CONTRIBUTING.vi-VN.md) | [Bahasa Indonesia](docs/i18n/CONTRIBUTING.id-ID.md) | [Português (Brasil)](docs/i18n/CONTRIBUTING.pt-BR.md)

## Before You Start

The fork is not an open contribution venue with a maintainer team. Write access is limited to people the owner has granted it to, and the owner reviews and merges changes. If you do not have access but want to report a problem or suggest a change, use an issue if this repository has issues enabled, or contact the owner through a channel you already share. Do not open the report upstream: the Alibaba maintainers do not track this fork's problems.

Reading, cloning, or downloading from the upstream repository is fine. Pushing branches, issues, or pull requests to it is not part of this workflow.

## Code of Conduct

Participation requires a respectful, harassment-free environment. Critique code, not people. See [CODE_OF_CONDUCT.md](CODE_OF_CONDUCT.md).

## Development Setup

### Prerequisites

- [Go 1.26.10+](https://go.dev/dl/)
- [Git 2.41+](https://git-scm.com/)
- [Make](https://www.gnu.org/software/make/) on Unix; on Windows, use the `go` commands directly when Make is unavailable.

The website under `pages/` additionally needs Node.js 24 LTS and npm. The CLI itself does not need Node.js unless you use the optional Pi model backend.

### Get the Source

```bash
git clone https://github.com/oOSomnus/open-code-review.git
cd open-code-review
make build
make test
```

`make build` writes `dist/opencodereview` (`dist/opencodereview.exe` on Windows). The fork does not publish npm packages, so do not install the upstream npm package when you need to test your checkout.

### Line Endings

The repository enforces LF line endings. Set Git to normalize on commit:

```bash
git config core.autocrlf input
```

If a change introduces CRLF, run `git add --renormalize .` and commit the result.

## Daily Development

### Branching

Start every change from the fork's `main`, not from upstream:

```bash
git fetch origin
git switch -c feat/your-feature-name origin/main
```

Push work branches to `origin` and open pull requests whose base is `oOSomnus/open-code-review:main`.

Prefixes describe the kind of change and are a convention, not a CI gate:

| Prefix      | Purpose                               |
| ----------- | ------------------------------------- |
| `feat/`     | New feature                           |
| `fix/`      | Bug fix                               |
| `docs/`     | Documentation only                    |
| `refactor/` | Code refactoring (no behavior change) |
| `test/`     | Adding or updating tests              |
| `chore/`    | Build, CI, or tooling changes         |

### Commit Messages

Write commit messages in English. The [Conventional Commits](https://www.conventionalcommits.org/) shape is recommended:

```
<type>(<scope>): <short summary>

[optional body]
```

Examples:

```
feat(viewer): add session search
fix(llm): handle timeout errors in Anthropic API calls
docs(README): update configuration examples
```

`PR Commit Policy` checks the pull request title and every commit message, body included. Do not include `[skip ci]`, `[ci skip]`, `[no ci]`, `[skip actions]`, `[actions skip]`, or a `skip-checks: true` line. Fix a failure by editing the title or rewriting the affected commits; a clean later commit does not remove an earlier violation. Pull request descriptions are not checked.

### Verification

Run the checks that match the change. For Go code:

```bash
make check   # license headers, English-only sources, go mod tidy, gofmt, go vet
make test    # unit tests with the race detector
make build
```

`make coverage` enforces the 90% total coverage threshold used by CI. For the website, from `pages/`:

```bash
npm install
npm run typecheck
npm test
npm run build
```

Documentation-only changes do not run the Go CI job, because `ci.yml` ignores Markdown paths. GitHub still runs other workflows when their trigger paths match, including translation and link checks. Run the relevant local checks listed below before requesting review.

### License Headers

Every source file (`.go`, `.js`, `.mjs`, `.ts`, `.tsx`, `.kt`, `.kts`, `.sh`, `.py`, `.css`) needs an SPDX header. After creating files, run:

```bash
make license-add
```

### Code Style

- `make check` formats and tidies in place; do not run separate formatting tools first.
- Source files are written in English. `make english-check` rejects non-ASCII letters outside the documented exemption markers.
- Run `go generate ./internal/llm` after changing provider presets in `internal/llm/providers.go`, and commit both generated files.
- Comment only on constraints the code cannot express. Do not narrate the change, quote upstream issue numbers, or leave placeholders.

### Tests

Add tests for behavior changes. A bug fix needs a test that fails before the fix and passes after it. Run `make test` rather than `go test` directly so `LC_ALL=C` is set.

## Keeping the Fork in Sync with Upstream

These steps are maintainer operations. They read from upstream and write only to this fork.

### Full Sync

```bash
git status                     # start from a clean work tree
git remote -v                  # origin must be oOSomnus/open-code-review
git remote add upstream https://github.com/alibaba/open-code-review.git
```

Run the `git remote add` line only when no `upstream` remote exists. If an `upstream` remote exists but points somewhere other than the Alibaba repository, stop and correct it deliberately; do not overwrite remotes blindly.

```bash
git fetch origin
git fetch --no-tags upstream
git switch -c chore/sync-upstream-YYYY-MM-DD origin/main
git rev-parse upstream/main
git log --oneline origin/main..upstream/main
```

If `git merge-base --is-ancestor upstream/main HEAD` succeeds, the fork already contains upstream `main`; do not open an empty pull request. Otherwise merge and resolve conflicts by hand:

```bash
git merge --no-ff upstream/main
```

Keep fork-specific behavior and entry points, and take upstream fixes that still apply. If the merge cannot be resolved safely, run `git merge --abort` instead of pushing a partial result. Record the upstream commit, the conflict decisions, and the verification in the pull request.

A pull request that contains upstream merge commits must be merged with its ancestry intact. Do not squash or rebase it, or the next sync will present the same upstream commits again. If the repository only allows squash or rebase merges, leave the sync pull request for the owner to merge in a way that preserves ancestry; do not push directly to `main`.

### Porting One Feature

Use a separate topic branch and cherry-pick the commits that implement the feature:

```bash
git switch -c feat/upstream-port origin/main
git cherry-pick -x <upstream-commit>
```

Choose commits in dependency order and do not guess the main parent of a merge commit. If you cannot identify the dependencies or whether a change is already present, stop and trace it through `git log` and the upstream diff first. Keep the `-x` line so the source commit is recorded. Resolve conflicts as above, using `git cherry-pick --abort` when a conflict cannot be resolved safely.

Push only the topic branch, and never upstream or its tags:

```bash
git push --no-follow-tags -u origin HEAD
```

Do not rewrite the fork's published `main`.

## Documentation

### Files and Translations

| File group | Purpose |
| --- | --- |
| `README.md` and `docs/i18n/README.*.md` | Short entry point and its nine translations |
| `CONTRIBUTING.md` and `docs/i18n/CONTRIBUTING.*.md` | This guide and its eight translations |
| `pages/src/content/docs/<locale>/` | The documentation site: English plus `zh`, `ja`, `ko`, `ru`, `tr`, `pt`; `vi` and `id` fall back to English |
| `pages/src/i18n/<locale>.ts` | Site interface strings, including translated labels |
| `examples/`, `extensions/`, `plugins/`, `skills/`, `acp/` | Integration guides that describe shipped behavior |

All README translations must keep the same heading structure as `README.md`; the blocking `readmes` check compares the heading outline. Keep code blocks, commands, paths, and link targets identical across languages; translate only prose. Site documentation pages should keep English anchor IDs with the `{#id}` syntax when the heading text is translated.

### When to Update Documentation

| Change | Update |
| --- | --- |
| Fork workflow, contribution policy, or repository configuration | This guide, its eight translations, and the site's `contributing` page |
| Installation, first-run path, or root README | `README.md`, its nine translations, and the affected site pages under `pages/src/content/docs/` |
| CLI command, flag, config key, or output | The site topics that document it (`cli-reference`, `configuration`, `quickstart`, `faq`, and integration pages) and any example that uses it |
| Upstream sync touching distribution or support links | Re-check each URL: keep the Alibaba link only where it means upstream source, upstream releases, or upstream history, and never as this fork's install or support channel |

Upstream distribution channels remain available. npm, Homebrew, the upstream install scripts, the upstream reusable Action, and published editor extensions install the Alibaba build, not this fork. Describe them as upstream options and do not present them as a way to get the fork's binary.

## Submitting a Pull Request

1. Keep one logical change per pull request.
2. Explain what changed and why, and update the description if the scope shifts.
3. Run the checks that cover the change.
4. Link related issues when they exist.
5. Fill in the pull request template, including the AI disclosure when AI assisted the work.

Use a title in the same Conventional Commits shape as commit messages:

```
feat(viewer): add session search
```

The owner reviews pull requests in this repository. There is no guaranteed review deadline, and no separate maintainer team to escalate to.

## AI-Assisted Development

Using AI or LLM tools is allowed. Unreviewed model output is not. If AI played a part, follow these rules:

1. Disclose in the initial issue or pull request that you used AI/LLM, naming the tools or models you used.
2. Understand every line the model wrote and what it changed.
3. Review all AI-generated code, text, and other content before asking for review.
4. Do not submit repeated `AI generated -> fixed -> fixed -> fixed` cycles; clean up the result first.
5. Answer reviewer questions yourself. AI may translate or polish wording, but the explanation must be yours.
6. Do not attribute commits to AI/LLM, including through `Assisted-by`, `Co-developed-by`, or similar trailers.
7. Keep commit messages short; put important context in the pull request description.
8. If you cannot follow these rules, do not submit the change.

## License

By contributing, you agree that your contributions are licensed under the [Apache License 2.0](LICENSE).
