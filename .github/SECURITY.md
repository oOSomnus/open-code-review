# Security Policy

This repository is a personal fork of [alibaba/open-code-review](https://github.com/alibaba/open-code-review). Security reports for this fork go to its owner, not to the upstream maintainers.

## Reporting a Vulnerability

Do not report vulnerabilities through public issues or pull requests. If this repository has GitHub private vulnerability reporting enabled, use its Security tab. Otherwise, contact the fork owner through a channel you already share.

Include:

- What the issue is and its potential impact.
- The affected commit or version (`ocr version`).
- Reproduction steps or a minimal proof of concept.
- Any suggested fix or mitigation.
- Relevant logs with secrets, tokens, and private code removed.

There is no guaranteed response or fix deadline.

## Scope

In scope:

- Remote code execution or command injection through crafted diffs, configuration, or model responses.
- Credential or API key leakage through logs, telemetry, or output files.
- Path traversal that reads or writes outside the intended working directory.
- Vulnerabilities in dependencies that are exploitable through this project.

Out of scope:

- Issues in third-party model providers or APIs.
- Denial-of-service attacks that require local access.
- Social engineering.

## Upstream Reports

Vulnerabilities that affect the Alibaba project itself, including its published binaries, npm packages, and release signatures, should go to the upstream project through its [security policy](https://github.com/alibaba/open-code-review/security/policy). The upstream attestation and tag verification instructions apply to binaries built and released by that project, not to a local build of this fork.
