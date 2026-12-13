# Open Code Review

这是由 [@oOSomnus](https://github.com/oOSomnus) 维护的 [Open Code Review](https://github.com/alibaba/open-code-review) 个人 fork。它读取 Git diff，把变更的代码发送给模型，并输出带文件和行号的评审意见；也可以在没有 diff 时评审整个文件。

Alibaba 原仓是这个 fork 同步代码和历史的来源，不是本 fork 二进制的来源。

译文：[English](../../README.md) | [日本語](README.ja-JP.md) | [한국어](README.ko-KR.md) | [Русский](README.ru-RU.md) | [Türkçe](README.tr-TR.md) | [Français](README.fr-FR.md) | [Tiếng Việt](README.vi-VN.md) | [Bahasa Indonesia](README.id-ID.md) | [Português (Brasil)](README.pt-BR.md)

## 需要什么

- 对本仓库的访问权限，以及一个可以拉取的克隆。
- Git 2.41 或更新版本。
- Go 1.26.10 或更新版本，用于构建 CLI。
- Unix 上的 Make。Windows 可以直接用下面的 `go` 命令，不需要 Make。
- 模型提供商的 API key 或订阅，或者已有的 Pi 登录。

使用内置提供商时，构建和运行 CLI 都不需要 Node.js 和 npm；可选的 Pi 后端需要它们。

## 安装

本 fork 不发布 npm 包，请从源码构建：

```bash
git clone https://github.com/oOSomnus/open-code-review.git
cd open-code-review
make build
mkdir -p "$HOME/.local/bin"
install -m 0755 dist/opencodereview "$HOME/.local/bin/ocr"
```

`~/.local/bin` 必须在 `PATH` 中。如果前面还有另一个 `ocr`，下面的命令会使用它。

确认运行的是哪个构建：

```bash
ocr --version
```

`ocr --version` 输出版本、commit、平台和构建时间。`ocr version` 还会输出上游仓库 URL；那行只记录项目来源，不能用来判断你安装了哪个二进制。

### Windows

构建可执行文件并放入 `PATH`：

```powershell
go build -o ocr.exe ./cmd/opencodereview
```

## 连接模型

```bash
ocr config provider
ocr config model
```

第一条命令询问提供商和凭据，第二条选择模型。两者都写入 `~/.opencodereview/config.json`，设置结束时还会测试连接。

### 使用 Pi 提供商（可选）

Pi 是独立的模型后端，自带提供商目录和登录方式。只有选择 Pi 提供商时，OCR 才会使用它。

```bash
ocr pi install
ocr pi providers
ocr pi login openai-codex
ocr pi models openai-codex
ocr config set provider pi:openai-codex
ocr config set model <model-id>
```

`ocr pi install` 需要 Node.js 22.19 或更新版本以及 npm。`ocr pi login` 把凭据保存在 Pi 的 agent 目录（`~/.pi/agent`，或 `PI_CODING_AGENT_DIR` 指定的目录），因此已有的 Pi 登录可以直接复用。模型 ID 从 `ocr pi models` 中选择，不要把密钥写进命令。完整命令列表见 [CLI 参考](pages/src/content/docs/en/cli-reference.md)。

## 使用工作台

`ocr tui` 打开交互式工作台，集中处理评审、扫描、会话、报告和提供商设置：

```bash
ocr tui
```

当裸 `ocr` 没有参数、没有 flag，且输入输出都是真正的终端时，它也会打开同一个工作台；`TERM=dumb` 除外。输入或输出被重定向时保持原行为，打印帮助。脚本应继续显式调用 `ocr review`、`ocr scan` 等子命令；裸 `ocr` 不是脚本入口。

工作台里用方向键移动，Enter 打开，Ctrl+K 搜索操作，`q` 退出。主页列出 Review changes、Scan files、Sessions、Reports、Providers & models 等入口。

如果只想查看工作区评审会包含哪些文件，不调用模型：

```bash
ocr review --preview
```

## 评审代码

进入任意 Git 仓库后运行：

```bash
ocr review
```

这会评审已暂存、未暂存和未跟踪的改动。其他常见用法：

```bash
ocr review --from main                 # 本分支相对 main 的改动
ocr review --commit abc123             # 单个 commit
ocr scan                               # 评审整个文件，不需要 diff
ocr scan --path src                    # 一个目录
ocr review --format json --output out.json
```

恢复中断的评审：

```bash
ocr session list
ocr review --from main --resume <session-id>
```

## 上游分发

npm 包、Homebrew 配方、安装脚本、可复用 GitHub Action 和已发布的编辑器扩展安装的都是 Alibaba 上游构建，不是本 fork：

```bash
npm install -g @alibaba-group/open-code-review
brew install open-code-review
curl -fsSL https://open-codereview.ai/install.sh | sh
```

需要上游发布版时可以使用它们；需要本 fork 的代码时不要使用。上游文档站是 <https://open-codereview.ai>。

## 文档

站点源文件就在本仓库：

- [安装](pages/src/content/docs/en/installation.md)
- [快速开始](pages/src/content/docs/en/quickstart.md)
- [配置](pages/src/content/docs/en/configuration.md)
- [CLI 参考](pages/src/content/docs/en/cli-reference.md)
- [评审规则](pages/src/content/docs/en/review-rules.md)
- [集成](pages/src/content/docs/en/integrations/coding-agents.md)
- [常见问题](pages/src/content/docs/en/faq.md)

本地构建站点的方法见 [pages/README.md](pages/README.md)。公开站点只由上游仓库部署，本 fork 不发布站点。

## 许可证

Apache-2.0，详见 [LICENSE](LICENSE)。
