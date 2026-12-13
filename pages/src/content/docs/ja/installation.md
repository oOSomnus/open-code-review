---
title: インストール
sidebar:
  order: 4
---

このフォークはソースからビルドします。npm パッケージ、Homebrew formula、インストールスクリプト、GitHub Release、公開されているエディタ拡張は Alibaba のアップストリームプロジェクトに属しており、このフォークのコードを含みません。下の[アップストリームの配布](#upstream-distribution-alibaba)セクションでは、そのビルドを希望する読者向けにこれらを説明します。

## ソースからビルドする（フォーク） {#build-from-source-fork}

### 前提条件 {#prerequisites}

- `oOSomnus/open-code-review` へのアクセス（pull できる clone 経由）。
- [Go ≥ 1.26.10](https://go.dev/dl/)
- [Git 2.41+](https://git-scm.com/)
- Unix では [Make](https://www.gnu.org/software/make/)。Windows では `go` で直接ビルドします。

CLI をビルドするのに Node.js と npm は不要です。必要なのは、オプションの Pi モデルバックエンドまたはドキュメントサイトを使う場合だけです。

### ビルド {#build}

```bash
git clone https://github.com/oOSomnus/open-code-review.git
cd open-code-review
make build
```

`make build` は `dist/opencodereview`（Windows では `dist/opencodereview.exe`）を書き出します。

### インストール {#install}

ビルドしたバイナリを `ocr` として `PATH` に配置します:

```bash
mkdir -p "$HOME/.local/bin"
install -m 0755 dist/opencodereview "$HOME/.local/bin/ocr"
```

`~/.local/bin` がまだ `PATH` にない場合は、シェルのプロファイルに追加してください。Windows では:

```powershell
go build -o ocr.exe ./cmd/opencodereview
```

その後、`ocr.exe` を `PATH` 上のディレクトリに移動します。

### 更新 {#update}

フォークの `main` に戻り、更新して再ビルドし、バイナリを置き換えます:

```bash
git switch main
git fetch origin
git pull --ff-only
make build
install -m 0755 dist/opencodereview "$HOME/.local/bin/ocr"
```

`git pull --ff-only` が失敗する場合、ローカルの `main` が分岐しています。再ビルドの前に状態を確認し、ブランチの状態を解消してください。レビューしていない作業を reset しないでください。

### 他のプラットフォーム向けにビルドする {#build-for-another-platform}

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

`make dist` は `clean → build-all → sha256sum` を実行し、バイナリの隣に `VERSION` ファイルを書き出します。

### テストを実行する {#run-tests}

```bash
make test               # LC_ALL=C go test -v -race -count=1
```

## アップストリームの配布（Alibaba） {#upstream-distribution-alibaba}

このセクションのどの方法も、このフォークをインストールするものではありません。これらのチャネルは Alibaba のアップストリームプロジェクトをダウンロードまたはビルドするため、このリポジトリではなく、そのバージョン、デフォルト、更新動作、署名が適用されます。

### NPM {#npm}

```bash
npm install -g @alibaba-group/open-code-review
```

ラッパーはバックグラウンドで npm registry を確認し、デフォルトで自身を更新します。確認間隔には 18 分のクールダウンがあります。`OCR_UPDATE_INTERVAL`（分）で調整するか、次のように無効化します:

```bash
export OCR_NO_UPDATE=1
```

アップストリームパッケージを削除するには:

```bash
npm uninstall -g @alibaba-group/open-code-review
```

### Homebrew（macOS / Linux） {#homebrew-macos-linux}

```bash
brew install open-code-review
brew upgrade open-code-review
```

### インストールスクリプト（curl | sh） {#install-script-curl-sh}

```bash
curl -fsSL https://open-codereview.ai/install.sh | sh
```

このスクリプトは、アップストリームの GitHub Release バイナリのダウンロードをチェックサム検証付きでラップします。3 つの環境変数を認識します:

| 変数 | デフォルト | 目的 |
|---|---|---|
| `OCR_INSTALL_DIR` | `/usr/local/bin` | バイナリの配置先。 |
| `OCR_VERSION` | 最新のアップストリームリリース | アップストリームのリリースタグを固定（例: `v1.2.3`）。 |
| `OCR_GITHUB_MIRROR` | *(未設定)* | GitHub ミラードメイン経由でバイナリとチェックサムをダウンロード（例: `gh-proxy.com`）。 |

このアップストリームスクリプトは `amd64` / `arm64` の `darwin` と `linux` をサポートします。Windows では、アップストリームの PowerShell インストーラーを使います:

```powershell
irm https://open-codereview.ai/install.ps1 | iex
```

同じ変数を `$env:OCR_INSTALL_DIR`、`$env:OCR_VERSION`、`$env:OCR_GITHUB_MIRROR` で認識します。デフォルトの配置先は `%LOCALAPPDATA%\Programs\ocr` です。

#### GitHub ミラーを使用する {#using-a-github-mirror}

ミラードメインを使うと、GitHub が遅い環境でアップストリームのインストーラーがリリースバイナリとチェックサムを取得できます:

```bash
export OCR_GITHUB_MIRROR='YOUR_MIRROR_DOMAIN'
```

値はスキームなし、末尾スラッシュなしのドメイン名です。パスプレフィックス型のミラーであるため、バイナリは `https://<mirror>/github.com/alibaba/open-code-review/releases/download/<version>/…` から取得されます。ドメイン置換型のミラーは該当しません。バージョン解決は引き続き GitHub API を直接呼びます。`OCR_VERSION` を固定するとこれを省略できます。

> **セキュリティ上の注意:** ミラーは第三者サービスです。ミラーモードではバイナリとその `sha256sum.txt` の両方がそのサービスから提供されるため、悪意あるミラーは一致するチェックサム付きの改ざんされたバイナリを配信できます。ミラーを信頼できない場合は、[releases ページ](https://github.com/alibaba/open-code-review/releases) のアップストリーム `sha256sum.txt` と照合して検証してください。

### GitHub Release バイナリ {#github-release-binary}

アップストリームプロジェクトは macOS、Linux、Windows 向けの静的バイナリを公開しています:

```bash
# macOS (Apple Silicon)
curl -Lo ocr https://github.com/alibaba/open-code-review/releases/latest/download/opencodereview-darwin-arm64
chmod +x ocr && sudo mv ocr /usr/local/bin/ocr

# Linux x86_64
curl -Lo ocr https://github.com/alibaba/open-code-review/releases/latest/download/opencodereview-linux-amd64
chmod +x ocr && sudo mv ocr /usr/local/bin/ocr
```

各リリースでは `sha256sum.txt` も公開されます:

```bash
curl -LO https://github.com/alibaba/open-code-review/releases/latest/download/sha256sum.txt
shasum -a 256 -c sha256sum.txt --ignore-missing
```

Windows 向けアセットは、URL の `opencodereview-windows-amd64.exe` または `opencodereview-windows-arm64.exe` に置き換えてください。

## インストールの検証 {#verifying-the-install}

```bash
ocr --version                         # version, commit, platform, build date
ocr version                           # also prints the upstream repository URL
which ocr                             # the binary your shell resolves
```

`ocr version` はプロジェクトの出自の記録として `https://github.com/alibaba/open-code-review` を出力します。どのバイナリをインストールしたかを証明するものではありません。それには `ocr --version` のビルド日と commit を使ってください。

「command not found」と表示される場合は、インストールディレクトリが `PATH` 上にあることを確認してください:

```bash
echo "$PATH"
```

## シェル補完を有効にする（任意） {#enable-shell-completion-optional}

`ocr` は bash、zsh、fish、PowerShell のタブ補完をサポートします。

```bash
# bash
source <(ocr completion bash)

# zsh
ocr completion zsh > "${fpath[1]}/_ocr"
```

fish、PowerShell、永続設定の手順は [CLI リファレンス](../cli-reference/#ocr-completion) を参照してください。

## OCR が状態を保存する場所 {#where-ocr-stores-state}

`OCR_HOME` が未設定または空の場合、CLI は `~/.opencodereview` を使います。別のディレクトリを使うには、OCR の実行前に `OCR_HOME` を絶対パスに設定します。macOS または Linux:

```bash
export OCR_HOME=/data/ocr
```

既存のデータは自動移行されません。切り替える前に設定とセッションをコピーしてください。

| パス | 内容 |
|---|---|
| `<storage>/config.json` | LLM エンドポイント、言語、テレメトリ設定（`ocr config set` が管理）。 |
| `<storage>/rule.json` | 任意のグローバルレビュールール。 |
| `<storage>/sessions/<encoded-repo-path>/<session-id>.jsonl` | すべてのレビューセッションのストリーミング JSONL トランスクリプト（`ocr viewer` が使用）。 |
| `~/.opencodereview/{last-update-check,update.lock,update-available}` | アップストリームの npm ラッパーが書き込む更新確認の状態。静的バイナリは書き込みません。 |
| `<repo>/.opencodereview/rule.json` | 任意のプロジェクト単位レビュールール — コミットしても安全です。 |

## 関連項目 {#see-also}

- [クイックスタート](../quickstart/) — モデルを設定し、初回のレビューを実行します。
- [設定](../configuration/) — OCR が認識するすべての環境変数と設定 key。
- [コントリビュート](../contributing/) — このフォークのビルド、テスト、変更の送信。
