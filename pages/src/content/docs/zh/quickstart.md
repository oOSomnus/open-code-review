---
title: 快速开始
sidebar:
  order: 3
---

几分钟内跑通第一次代码评审。

## 前置条件 {#prerequisites}

- **Git ≥ 2.41**
- **Go ≥ 1.26.10**，用于从源码构建本 fork。
- **一个 LLM API key 或已有的 Pi 登录**，除非你使用[委托模式](../integrations/delegate/)，此时由宿主 agent 提供模型。

内置 provider 不需要 Node.js 和 npm。它们只用于可选的 Pi 后端。

## 第 1 步 —— 安装 CLI {#step-1-install-the-cli}

本 fork 未发布到 npm。请从源码构建：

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

> Windows 构建、更新步骤以及会安装另一份构建的上游 Alibaba 分发渠道，见[安装](../installation/)。

## 第 2 步 —— 配置 LLM {#step-2-configure-an-llm}

> 如果你使用的是[委托模式](../integrations/delegate/)（如在 Claude Code 中运行），宿主 agent 会提供模型 —— 可直接跳到第 4 步。

```bash
ocr config provider
```

它会让你选择一个内置或自定义 provider、填入 API key、挑选 model，保存到配置文件后自动运行一次 `ocr llm test` 验证端点。之后想换模型：

```bash
ocr config model
```

### 备选：非交互命令 {#alternative-non-interactive-command}

在 CI 或无 TUI 的环境里，用 `ocr config set` 直接写入同一份配置：

```bash
ocr config set provider                    anthropic
ocr config set model                       claude-opus-5-5
ocr config set providers.anthropic.api_key sk-ant-xxxxxxxxxx
```

## 第 3 步 —— 测试连通性 {#step-3-test-connectivity}

```bash
ocr llm test
```

如果报出 `no valid LLM endpoint configured` 这类错误，请重新检查第 2 步的配置。 401 / 403 表示 token 错误或已过期。

## 第 4 步 —— 运行第一次评审 {#step-4-run-your-first-review}

进入任意 Git 仓库并运行：

```bash
cd path/to/your-repo

# Workspace mode — reviews staged + unstaged + untracked changes (default)
ocr review

# Branch range — reviews feature-branch's changes since it diverged from main (merge-base mode)
ocr review --from main --to feature-branch

# Single commit — reviews the diff that commit introduced
ocr review --commit abc123
```

> `ocr review` 的完整参数（并发调优、输出格式、audience 模式、背景上下文等）及其他所有子命令见 [CLI 参考](../cli-reference/)。

### 想先看看会评审什么？ {#want-to-see-what-would-be-reviewed-first}

```bash
ocr review --preview              # workspace
ocr review -c abc123 --preview    # commit
```

### 更想用终端 UI？ {#prefer-a-terminal-ui}

`ocr tui` 会在一个屏幕里打开工作台，包含 Review changes、Scan files、Sessions、Reports 和 Providers & models。裸 `ocr` 在没有参数和 flag 且输入输出都是终端时也会打开同一个工作台；重定向的流会改为打印帮助。脚本应继续显式调用 `ocr review` 和 `ocr scan`。按键和行为见 [CLI 参考](../cli-reference/#ocr-tui)。

### 面向系统的 JSON 输出 {#json-output-for-systems}

`--audience agent` 屏蔽人性化的进度 UI，让 stdout 只剩 JSON / 最终摘要 —— 正是上游 agent 或 CI 脚本所需。

```bash
ocr review --format json --audience agent > review.json
```

## 另见 {#see-also}

- [安装](../installation/) —— 全部安装方式与 OCR 的状态目录。
- [配置](../configuration/) —— 每个环境变量、config key 与内置 provider。
- [CLI 参考](../cli-reference/) —— 每个子命令、参数与输出模式。
- [评审规则](../review-rules/) —— 自定义评审内容。
- [集成](../integrations/coding-agents/) —— 在编程 Agent 或 [CI](../integrations/ci/) 中使用 OCR。
- [FAQ](../faq/) —— 已知错误与对策。
