# CI/CD Integration Examples

This directory contains examples for integrating OpenCodeReview (OCR) into various CI/CD pipelines.

Most examples install the upstream Alibaba release (npm package, install script, or reusable Action) because those channels are already published. To review with this fork, build `ocr` from a trusted checkout (`make build`), make `dist/opencodereview` available as `ocr` in the pipeline, and keep the review command unchanged. This fork does not publish an Action or npm package.

## Contents

- **[github_actions/](./github_actions/)** - GitHub Actions integration example
- **[gitlab_ci/](./gitlab_ci/)** - GitLab CI integration example
- **[bitbucket_pipelines/](./bitbucket_pipelines/)** - Bitbucket Pipelines integration example
- **[codeup_ci/](./codeup_ci/)** - CodeUp CI integration example
- **[gitflic_ci/](./gitflic_ci/)** - GitFlic CI integration example
- **[gerrit_ci/](./gerrit_ci/)** - Gerrit (Jenkins / Gerrit Trigger) integration example

Each subdirectory contains its own README with detailed setup instructions.
