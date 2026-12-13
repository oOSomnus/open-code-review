---
title: Contributing
sidebar:
  order: 13
---

This site belongs to the personal fork at `oOSomnus/open-code-review`. Development, issues, and pull requests happen there. The Alibaba repository is the upstream source the fork syncs from, not a place to report this fork's problems.

## Who can contribute

Write access is limited to people the owner has granted it to. If you do not have access, use an issue when this repository has issues enabled, or contact the owner through a channel you already share. Do not open the report upstream.

## Where changes go

- Branch from `origin/main` and open pull requests against `oOSomnus/open-code-review:main`.
- Keep one logical change per pull request and describe what changed and why.
- Follow the AI disclosure and review rules in the repository guide.

The canonical workflow, including commit checks, license headers, and the upstream sync procedure, is [CONTRIBUTING.md](https://github.com/oOSomnus/open-code-review/blob/main/CONTRIBUTING.md).

## Development and upstream sync

Daily work starts from the fork's `main`. Syncing upstream is a separate maintainer operation: fetch `alibaba/open-code-review`, merge or cherry-pick deliberately, and record the upstream commit in the pull request. Do not push to upstream or its tags, and do not rewrite the fork's published `main`.

## Checks

For Go changes, run `make check`, `make test`, and `make build`. For site changes, run `npm run typecheck`, `npm test`, and `npm run build` from `pages/`. Documentation-only Markdown changes do not run the Go CI job, but translation and link workflows still run when their paths match.

## Translations

README translations must keep the same heading structure as `README.md`. Site pages keep English heading IDs with `{#id}` when a heading is translated, and `vi` and `id` fall back to English for documentation pages. Update the affected translations in the same change as the English source.

## See Also

- [Architecture](../architecture/) — the mental model behind the review pipeline.
- [Tools](../tools/) — built-in tools and how they are registered.
- [Installation](../installation/) — build this fork from source.
