---
title: 安装
sidebar:
  order: 4
---

本 fork 从源码构建。npm 包、Homebrew formula、安装脚本、GitHub release 以及已发布的编辑器扩展都属于上游 Alibaba 项目；它们不包含本 fork 的代码。下面的[上游分发](#upstream-distribution-alibaba)一节介绍这些渠道，供确实想改用上游构建的读者参考。

## 从源码构建（fork） {#build-from-source-fork}

### 前置条件 {#prerequisites}

- 对 `oOSomnus/open-code-review` 有访问权，并有一个可以从中拉取的克隆。
- [Go ≥ 1.26.10](https://go.dev/dl/)
- [Git 2.41+](https://git-scm.com/)
- Unix 上的 [Make](https://www.gnu.org/software/make/)。在 Windows 上，直接用 `go` 构建。

构建 CLI 不需要 Node.js 和 npm。它们只用于可选的 Pi 模型后端或文档站点。

### 构建 {#build}

```bash
git clone https://github.com/oOSomnus/open-code-review.git
cd open-code-review
make build
```

`make build` 会写出 `dist/opencodereview`（Windows 上是 `dist/opencodereview.exe`）。

### 安装 {#install}

把构建出的二进制以 `ocr` 为名放到 `PATH` 上：

```bash
mkdir -p "$HOME/.local/bin"
install -m 0755 dist/opencodereview "$HOME/.local/bin/ocr"
```

如果 `~/.local/bin` 尚未在 `PATH` 中，请把它加入你的 shell 配置文件。在 Windows 上：

```powershell
go build -o ocr.exe ./cmd/opencodereview
```

然后把 `ocr.exe` 移到 `PATH` 上的某个目录。

### 更新 {#update}

回到本 fork 的 `main`，更新、重新构建并替换二进制：

```bash
git switch main
git fetch origin
git pull --ff-only
make build
install -m 0755 dist/opencodereview "$HOME/.local/bin/ocr"
```

如果 `git pull --ff-only` 失败，说明本地 `main` 已经分叉。请先检查并处理好分支状态再重新构建；不要重置你尚未审阅的工作。

### 为其他平台构建 {#build-for-another-platform}

```bash
make build-linux-amd64
make build-linux-arm64
make build-darwin-amd64
make build-darwin-arm64
make build-windows-amd64   # Windows (x86_64)
make build-windows-arm64   # Windows (ARM64)
make build-all             # all six at once
make sha256sum             # also produce sha256sum.txt
```

`make dist` 会依次运行 `clean → build-all → sha256sum`，并在二进制旁写出一个 `VERSION` 文件。

### 运行测试 {#run-tests}

```bash
make test               # LC_ALL=C go test -v -race -count=1
```

## 上游分发（Alibaba） {#upstream-distribution-alibaba}

本节中的任何内容都不会安装本 fork。这些渠道下载或构建的是 Alibaba 上游项目，因此适用的是它们的版本、默认值、更新行为和签名，而不是本仓库的。

### NPM {#npm}

```bash
npm install -g @alibaba-group/open-code-review
```

wrapper 会在后台检查 npm registry，并默认自动更新自身，两次检查之间有 18 分钟冷却。可用 `OCR_UPDATE_INTERVAL`（分钟）调整，或这样禁用：

```bash
export OCR_NO_UPDATE=1
```

要移除上游包：

```bash
npm uninstall -g @alibaba-group/open-code-review
```

### Homebrew（macOS / Linux） {#homebrew-macos-linux}

```bash
brew install open-code-review
brew upgrade open-code-review
```

### 安装脚本（curl | sh） {#install-script-curl-sh}

```bash
curl -fsSL https://open-codereview.ai/install.sh | sh
```

该脚本封装了上游 GitHub release 二进制下载，并做校验和验证。它识别三个环境变量：

| 变量 | 默认值 | 用途 |
|---|---|---|
| `OCR_INSTALL_DIR` | `/usr/local/bin` | 放置二进制的位置。 |
| `OCR_VERSION` | 最新上游 release | 固定某个上游 release tag（如 `v1.2.3`）。 |
| `OCR_GITHUB_MIRROR` | *（未设置）* | 通过 GitHub 镜像域名下载二进制和校验和（如 `gh-proxy.com`）。 |

该上游脚本支持 `darwin` 和 `linux` 上的 `amd64` / `arm64`。在 Windows 上，请使用上游 PowerShell 安装器：

```powershell
irm https://open-codereview.ai/install.ps1 | iex
```

它通过 `$env:OCR_INSTALL_DIR`、`$env:OCR_VERSION` 和 `$env:OCR_GITHUB_MIRROR` 识别同样的变量。默认安装位置是 `%LOCALAPPDATA%\Programs\ocr`。

#### 使用 GitHub 镜像 {#using-a-github-mirror}

镜像域名让上游安装器能在 GitHub 访问较慢的地方获取其 release 二进制和校验和：

```bash
export OCR_GITHUB_MIRROR='YOUR_MIRROR_DOMAIN'
```

该值必须是裸域名：不带 `https://` scheme，也不带结尾斜杠。它是路径前缀镜像，因此二进制来自 `https://<mirror>/github.com/alibaba/open-code-review/releases/download/<version>/…`；域名替换型镜像不匹配。版本解析仍会直接调用 GitHub API；固定 `OCR_VERSION` 可跳过它。

> **安全提示：** 镜像是第三方服务。在镜像模式下，二进制及其 `sha256sum.txt` 都来自该服务，因此恶意镜像可以提供被篡改的二进制和与之匹配的校验和。当你无法信任该镜像时，请对照 [releases 页面](https://github.com/alibaba/open-code-review/releases) 上的上游 `sha256sum.txt` 进行验证。

### GitHub Release 二进制 {#github-release-binary}

上游项目为 macOS、Linux 和 Windows 发布静态二进制：

```bash
# macOS (Apple Silicon)
curl -Lo ocr https://github.com/alibaba/open-code-review/releases/latest/download/opencodereview-darwin-arm64
chmod +x ocr && sudo mv ocr /usr/local/bin/ocr

# Linux x86_64
curl -Lo ocr https://github.com/alibaba/open-code-review/releases/latest/download/opencodereview-linux-amd64
chmod +x ocr && sudo mv ocr /usr/local/bin/ocr
```

每个 release 还会发布 `sha256sum.txt`：

```bash
curl -LO https://github.com/alibaba/open-code-review/releases/latest/download/sha256sum.txt
shasum -a 256 -c sha256sum.txt --ignore-missing
```

对于 Windows 资产，请把 URL 中的文件名换成 `opencodereview-windows-amd64.exe` 或 `opencodereview-windows-arm64.exe`。

## 验证安装 {#verifying-the-install}

```bash
ocr --version                         # version, commit, platform, build date
ocr version                           # also prints the upstream repository URL
which ocr                             # the binary your shell resolves
```

`ocr version` 会打印 `https://github.com/alibaba/open-code-review`，作为项目来源的记录。它不能证明你安装的是哪个二进制；请用 `ocr --version` 中的构建日期和 commit 判断。

如果看到 "command not found"，请检查安装目录是否在 `PATH` 上：

```bash
echo "$PATH"
```

## 启用 Shell 补全（可选） {#enable-shell-completion-optional}

`ocr` 支持 bash、zsh、fish 和 PowerShell 的 Tab 补全。

```bash
# bash
source <(ocr completion bash)

# zsh
ocr completion zsh > "${fpath[1]}/_ocr"
```

fish、PowerShell 及持久化配置说明见 [CLI 参考](../cli-reference/#ocr-completion)。

## OCR 在哪里存放状态 {#where-ocr-stores-state}

未设置 `OCR_HOME` 或值为空时，CLI 使用 `~/.opencodereview`。要使用其他目录，请在运行 OCR 前将 `OCR_HOME` 设为绝对路径。在 macOS 或 Linux 上：

```bash
export OCR_HOME=/data/ocr
```

已有数据不会自动迁移。切换前请先复制配置和会话。

| 路径 | 存放内容 |
|---|---|
| `<storage>/config.json` | LLM 端点、语言、遥测配置（由 `ocr config set` 管理）。 |
| `<storage>/rule.json` | 可选的全局评审规则。 |
| `<storage>/sessions/<encoded-repo-path>/<session-id>.jsonl` | 每次评审会话的流式 JSONL 转录，供 `ocr viewer` 使用。 |
| `~/.opencodereview/{last-update-check,update.lock,update-available}` | 上游 npm wrapper 写入的更新检查状态。静态二进制不会写入它。 |
| `<repo>/.opencodereview/rule.json` | 可选的项目级评审规则——可安全提交。 |

## 另见 {#see-also}

- [快速开始](../quickstart/)——配置模型并运行第一次评审。
- [配置](../configuration/)——OCR 接受的每个环境变量和 config key。
- [贡献](../contributing/)——构建、测试并向本 fork 提交变更。
