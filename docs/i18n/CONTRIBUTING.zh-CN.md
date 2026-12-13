# 贡献指南

本仓库是 [alibaba/open-code-review](https://github.com/alibaba/open-code-review) 的个人 fork。开发、issue 和 pull request 都在 `oOSomnus/open-code-review` 进行。Alibaba 原仓只是同步来源，不是贡献目标。

[English version](../../CONTRIBUTING.md) | [日本語版](CONTRIBUTING.ja-JP.md) | [한국어](CONTRIBUTING.ko-KR.md) | [Русский](CONTRIBUTING.ru-RU.md) | [Türkçe](CONTRIBUTING.tr-TR.md) | [Tiếng Việt](CONTRIBUTING.vi-VN.md) | [Bahasa Indonesia](CONTRIBUTING.id-ID.md) | [Português (Brasil)](CONTRIBUTING.pt-BR.md)

## 开始之前

这个 fork 不是由维护团队运营的开放贡献项目。只有仓库所有者授权的人才能写入，合并由所有者完成。没有写入权限但有报告或建议时，如果本仓库启用了 issue，可以提交 issue；否则通过你们已有的私下渠道联系所有者。不要把报告发到上游：Alibaba 的维护者不负责这个 fork 的问题。

阅读、克隆或下载上游内容没有问题；向上游推送分支、issue 或 pull request 不属于本仓库的流程。

## 行为准则

参与本项目需要保持尊重、无骚扰的环境。评论代码，不攻击个人。详见 [CODE_OF_CONDUCT.md](../../CODE_OF_CONDUCT.md)。

## 开发环境

### 前置条件

- [Go 1.26.10+](https://go.dev/dl/)
- [Git 2.41+](https://git-scm.com/)
- Unix 上的 [Make](https://www.gnu.org/software/make/)；Windows 没有 Make 时直接用 `go` 命令。

`pages/` 下的网站还需要 Node.js 24 LTS 和 npm。CLI 本身不依赖 Node.js，除非使用可选的 Pi 模型后端。

### 获取源码

```bash
git clone https://github.com/oOSomnus/open-code-review.git
cd open-code-review
make build
make test
```

`make build` 生成 `dist/opencodereview`（Windows 为 `dist/opencodereview.exe`）。这个 fork 不发布 npm 包，需要测试自己的构建时不要安装上游 npm 包。

### 行尾

仓库要求 LF 行尾。让 Git 在提交时自动规范化：

```bash
git config core.autocrlf input
```

如果改动引入了 CRLF，运行 `git add --renormalize .` 并提交结果。

## 日常开发

### 分支

每个改动都从 fork 的 `main` 开始，而不是从上游：

```bash
git fetch origin
git switch -c feat/your-feature-name origin/main
```

工作分支推到 `origin`，pull request 的基线是 `oOSomnus/open-code-review:main`。

前缀用于说明改动类型，是约定而非 CI 门槛：

| 前缀 | 用途 |
| --- | --- |
| `feat/` | 新功能 |
| `fix/` | 修复 Bug |
| `docs/` | 文档 |
| `refactor/` | 重构（不改变行为） |
| `test/` | 新增或更新测试 |
| `chore/` | 构建、CI 或工具 |

### 提交消息

提交消息用英文。[Conventional Commits](https://www.conventionalcommits.org/) 格式是推荐做法：

```
<type>(<scope>): <short summary>

[optional body]
```

示例：

```
feat(viewer): add session search
fix(llm): handle timeout errors in Anthropic API calls
docs(README): update configuration examples
```

`PR Commit Policy` 会检查 pull request 标题和每条提交消息（包括正文）。不要出现 `[skip ci]`、`[ci skip]`、`[no ci]`、`[skip actions]`、`[actions skip]`，或 `skip-checks: true` 行。失败时修改标题或重写相关提交；事后加一条干净提交不会消除之前的违规。pull request 描述不在检查范围内。

### 验证

按改动范围运行对应检查。Go 代码：

```bash
make check   # SPDX 头、源码英文检查、go mod tidy、gofmt、go vet
make test    # 带 race detector 的单元测试
make build
```

`make coverage` 执行 CI 使用的 90% 总覆盖率门槛。网站从 `pages/` 运行：

```bash
npm install
npm run typecheck
npm test
npm run build
```

只改 Markdown 不会触发 Go CI，因为 `ci.yml` 忽略 Markdown 路径。其他工作流在触发路径命中时仍会运行，包括翻译和链接检查。请求评审前运行下面列出的相关本地检查。

### 许可证头

每个源文件（`.go`、`.js`、`.mjs`、`.ts`、`.tsx`、`.kt`、`.kts`、`.sh`、`.py`、`.css`）都需要 SPDX 头。新建文件后运行：

```bash
make license-add
```

### 代码风格

- `make check` 会就地格式化和整理，不要先单独运行格式化工具。
- 源文件用英文。`make english-check` 会拒绝文档化豁免标记之外的非 ASCII 字母。
- 修改 `internal/llm/providers.go` 的内置提供商后运行 `go generate ./internal/llm`，并一起提交两个生成文件。
- 只注释代码本身无法表达的约束。不要叙述改动、引用上游 issue 编号或留下占位内容。

### 测试

行为变化要加测试。Bug 修复需要一条在修复前失败、修复后通过的测试。用 `make test` 而不是直接 `go test`，以保证设置 `LC_ALL=C`。

## 同步上游

这些步骤面向维护者，只从上游读取，只写入本 fork。

### 全量同步

```bash
git status                     # 从干净的工作树开始
git remote -v                  # origin 必须是 oOSomnus/open-code-review
git remote add upstream https://github.com/alibaba/open-code-review.git
```

只有不存在 `upstream` 远端时才运行 `git remote add`。已有 `upstream` 但地址不是 Alibaba 原仓时，先停下来确认并修正，不要盲目覆盖远端。

```bash
git fetch origin
git fetch --no-tags upstream
git switch -c chore/sync-upstream-YYYY-MM-DD origin/main
git rev-parse upstream/main
git log --oneline origin/main..upstream/main
```

如果 `git merge-base --is-ancestor upstream/main HEAD` 成功，说明 fork 已包含上游 `main`，不要建空的 pull request。否则手动合并并解决冲突：

```bash
git merge --no-ff upstream/main
```

保留 fork 特有的行为和入口，吸收仍然适用的上游修复。冲突无法安全解决时运行 `git merge --abort`，不要推送半成品。在 pull request 中记录上游 commit、冲突取舍和验证结果。

包含上游合并提交的 pull request 必须以保留祖先关系的方式合并。不要 squash 或 rebase，否则下次同步会再次带出同一批提交。如果仓库只允许 squash 或 rebase，留给所有者用保留祖先关系的方式合并，不要直接推 `main`。

### 移植单个功能

用单独的主题分支，挑选实现该功能的提交：

```bash
git switch -c feat/upstream-port origin/main
git cherry-pick -x <upstream-commit>
```

按依赖顺序选择提交，不要猜测 merge commit 的主父提交。无法确定依赖或改动是否已存在时，先用 `git log` 和上游 diff 查清再继续。保留 `-x` 行以记录来源 commit。冲突处理同上，无法安全解决时用 `git cherry-pick --abort`。

只推主题分支，不推上游或上游标签：

```bash
git push --no-follow-tags -u origin HEAD
```

不要改写 fork 已发布的 `main`。

## 文档

### 文件与翻译

| 文件组 | 用途 |
| --- | --- |
| `README.md` 和 `docs/i18n/README.*.md` | 简短入口及九份译文 |
| `CONTRIBUTING.md` 和 `docs/i18n/CONTRIBUTING.*.md` | 本指南及八份译文 |
| `pages/src/content/docs/<locale>/` | 文档站：英文及 `zh`、`ja`、`ko`、`ru`、`tr`、`pt`；`vi` 和 `id` 回退英文 |
| `pages/src/i18n/<locale>.ts` | 站点界面文案，包括翻译后的标签 |
| `examples/`、`extensions/`、`plugins/`、`skills/`、`acp/` | 描述实际行为的集成说明 |

所有 README 译文必须与 `README.md` 保持相同的标题结构；阻塞式 `readmes` 检查会比较标题大纲。代码块、命令、路径和链接目标在各语言中保持一致，只翻译说明文字。网站文档标题被翻译时，用 `{#id}` 语法保留英文锚点 ID。

### 何时更新文档

| 改动 | 需要更新 |
| --- | --- |
| fork 工作流、贡献政策或仓库配置 | 本指南、八份译文和站点 `contributing` 页 |
| 安装方式、首次运行路径或根 README | `README.md`、九份译文和 `pages/src/content/docs/` 下受影响的页面 |
| CLI 命令、参数、配置键或输出 | 记录它的站点主题（`cli-reference`、`configuration`、`quickstart`、`faq` 及集成页）和所有使用它的示例 |
| 涉及分发或支持链接的上游同步 | 逐个复查 URL：只有表示上游源码、上游发布或上游历史时才保留 Alibaba 链接，不能当作本 fork 的安装或支持渠道 |

上游分发渠道仍然可用。npm、Homebrew、上游安装脚本、上游可复用 Action 和已发布的编辑器扩展安装的都是 Alibaba 构建，不是本 fork。介绍它们时标为上游选项，不要写成获取 fork 二进制的方式。

## 提交 Pull Request

1. 每个 pull request 只做一件逻辑上的事。
2. 说明改了什么、为什么改；范围变化时同步更新描述。
3. 运行覆盖本次改动的检查。
4. 有关联 issue 时附上链接。
5. 填写 pull request 模板，使用 AI 时完成披露。

标题与提交消息使用相同的 Conventional Commits 形状：

```
feat(viewer): add session search
```

pull request 由本仓库所有者评审。没有保证的评审时限，也没有另一支维护团队可以升级。

## AI 辅助开发

允许使用 AI 或 LLM 工具，但不允许未经审阅的模型输出。使用过 AI 时遵守以下规则：

1. 在首个 issue 或 pull request 中披露使用了 AI/LLM，并写明工具或模型。
2. 理解模型写下的每一行代码及其改动。
3. 请求评审前，自己审阅所有 AI 生成的代码、文字和其他内容。
4. 不要提交反复的 `AI generated -> fixed -> fixed -> fixed` 循环；先清理结果。
5. 评审问题由你自己回答。AI 可以帮助翻译或润色措辞，但解释必须来自你自己的理解。
6. 不要将提交归因于 AI/LLM，包括 `Assisted-by`、`Co-developed-by` 等 trailer。
7. 提交消息保持简短；重要背景放在 pull request 描述中。
8. 无法遵守这些规则时，不要提交改动。

## 许可证

提交贡献即表示你同意贡献以 [Apache License 2.0](../../LICENSE) 授权。
