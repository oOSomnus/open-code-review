---
title: 贡献
sidebar:
  order: 13
---

本网站属于 `oOSomnus/open-code-review` 的个人 fork。开发、issue 和 pull request 都在那里进行。Alibaba 仓库是本 fork 同步的上游来源，不是报告本 fork 问题的地方。

## 谁可以贡献 {#who-can-contribute}

写权限仅限于所有者已授权的人。如果你没有访问权，可在此仓库启用 issue 时提交 issue，或通过你已有的渠道联系所有者。不要向上游提交报告。

## 变更提交到哪里 {#where-changes-go}

- 从 `origin/main` 建分支，并向 `oOSomnus/open-code-review:main` 发起 pull request。
- 每个 pull request 只保留一个逻辑变更，并说明改了什么以及为什么。
- 遵守仓库指南中的 AI 披露和评审规则。

权威工作流（包括提交检查、许可证头和上游同步流程）见 [CONTRIBUTING.md](https://github.com/oOSomnus/open-code-review/blob/main/CONTRIBUTING.md)。

## 开发与上游同步 {#development-and-upstream-sync}

日常工作从 fork 的 `main` 开始。同步上游是单独的维护操作：获取 `alibaba/open-code-review`，有意地 merge 或 cherry-pick，并在 pull request 中记录上游 commit。不要推送到上游或其标签，也不要改写 fork 已发布的 `main`。

## 检查 {#checks}

Go 变更请运行 `make check`、`make test` 和 `make build`。站点变更请在 `pages/` 下运行 `npm run typecheck`、`npm test` 和 `npm run build`。仅文档的 Markdown 变更不会触发 Go CI job，但翻译和链接工作流在路径匹配时仍会运行。

## 翻译 {#translations}

README 译本必须与 `README.md` 保持相同的标题结构。站点页面在翻译标题时用 `{#id}` 保留英文标题 ID，`vi` 和 `id` 的文档页面回退到英文。请在修改英文源的同一次变更中更新受影响的译本。

## 另见 {#see-also}

- [架构](../architecture/)——评审流水线背后的心智模型。
- [工具](../tools/)——内置工具及其注册方式。
- [安装](../installation/)——从源码构建本 fork。
