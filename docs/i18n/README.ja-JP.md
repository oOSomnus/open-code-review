# Open Code Review

これは [Open Code Review](https://github.com/alibaba/open-code-review) の個人フォークで、[@oOSomnus](https://github.com/oOSomnus) がメンテナンスしています。Git diff を読み取り、変更されたコードをモデルに送り、ファイル名と行番号付きのレビューコメントを出力します。diff の有無にかかわらず、ファイル全体をレビューすることもできます。

Alibaba のリポジトリは、このフォークが同期元とするアップストリームです。このフォークのバイナリの配布元ではありません。

翻訳: [English](../../README.md) | [简体中文](README.zh-CN.md) | [日本語](README.ja-JP.md) | [한국어](README.ko-KR.md) | [Русский](README.ru-RU.md) | [Türkçe](README.tr-TR.md) | [Français](README.fr-FR.md) | [Tiếng Việt](README.vi-VN.md) | [Bahasa Indonesia](README.id-ID.md) | [Português (Brasil)](README.pt-BR.md)

## 必要なもの {#what-you-need}

- このリポジトリへのアクセス（pull できる clone 経由）。
- Git 2.41 以降。
- Go 1.26.10 以降（CLI のビルド用）。
- Unix では Make。Windows では、以下に示す `go` コマンドを Make なしで実行できます。
- モデルプロバイダーの API key もしくはサブスクリプション、または既存の Pi ログイン。

組み込みプロバイダーで CLI をビルド・実行するのに Node.js と npm は不要です。必要なのはオプションの Pi バックエンドを使う場合だけです。

## インストール {#install}

このフォークは npm パッケージを公開していません。ソースからビルドしてください:

```bash
git clone https://github.com/oOSomnus/open-code-review.git
cd open-code-review
make build
mkdir -p "$HOME/.local/bin"
install -m 0755 dist/opencodereview "$HOME/.local/bin/ocr"
```

`~/.local/bin` が `PATH` に含まれている必要があります。別の `ocr` が先に見つかる場合、以下のコマンドはそちらを使います。

実行しているビルドを確認します:

```bash
ocr --version
```

`ocr --version` はバージョン、commit、プラットフォーム、ビルド日を出力します。`ocr version` はアップストリームリポジトリの URL も出力します。この行はプロジェクトの出自を示すもので、どのバイナリをインストールしたかを示すものではありません。

### Windows {#windows}

実行ファイルをビルドして `PATH` に配置します:

```powershell
go build -o ocr.exe ./cmd/opencodereview
```

## モデルを接続する {#connect-a-model}

```bash
ocr config provider
ocr config model
```

最初のコマンドはプロバイダーとその資格情報を尋ねます。2 つ目はモデルを選びます。どちらも `~/.opencodereview/config.json` に保存され、セットアップは完了時に接続をテストします。

### Pi プロバイダーを使う（任意） {#use-pi-providers-optional}

Pi は独自のプロバイダーカタログとログインを持つ、別個のモデルバックエンドです。OCR は Pi プロバイダーを選択したときにのみこれを使います。

```bash
ocr pi install
ocr pi providers
ocr pi login openai-codex
ocr pi models openai-codex
ocr config set provider pi:openai-codex
ocr config set model <model-id>
```

`ocr pi install` には Node.js 22.19 以降と npm が必要です。`ocr pi login` は資格情報を Pi の agent ディレクトリ（`~/.pi/agent`、または `PI_CODING_AGENT_DIR` で指定したディレクトリ）に保存するため、既存の Pi ログインが再利用されます。モデル ID は `ocr pi models` から選んでください。key をコマンドに貼り付けないでください。`ocr pi` コマンドの完全な一覧は [CLI リファレンス](../../pages/src/content/docs/ja/cli-reference.md) を参照してください。

## ワークベンチを使う {#use-the-workbench}

`ocr tui` は、レビュー、スキャン、セッション、レポート、プロバイダー設定のためのインタラクティブなワークベンチを開きます:

```bash
ocr tui
```

引数もフラグもなく、入力と出力の両方が実際の端末である場合、`TERM` が `dumb` でなければ、素の `ocr` も同じワークベンチを開きます。入力または出力がリダイレクトされている場合は従来の動作を保ち、ヘルプを出力します。スクリプトは `ocr review` や `ocr scan` などの明示的なサブコマンドを呼び続けるべきです。素の `ocr` はスクリプトの入口ではありません。

ワークベンチでは、矢印キーで移動し、Enter で開き、Ctrl+K で操作を検索し、`q` で終了します。ホーム画面には Review changes、Scan files、Sessions、Reports、Providers & models とその他のツールが並びます。

モデルを呼び出さずに、ワークスペースレビューがどのファイルを含めるかを確認するには:

```bash
ocr review --preview
```

## コードをレビューする {#review-code}

Git リポジトリを開いて実行します:

```bash
ocr review
```

これで staged、unstaged、untracked の変更がレビューされます。その他の一般的な形式:

```bash
ocr review --from main                 # this branch since main
ocr review --commit abc123             # one commit
ocr scan                               # whole files, no diff needed
ocr scan --path src                    # one directory
ocr review --format json --output out.json
```

停止したレビューを再開するには:

```bash
ocr session list
ocr review --from main --resume <session-id>
```

## アップストリームの配布 {#upstream-distribution}

npm パッケージ、Homebrew formula、インストールスクリプト、再利用可能な GitHub Action、公開されているエディタ拡張は、いずれも Alibaba のアップストリームビルドをインストールするもので、このフォークではありません:

```bash
npm install -g @alibaba-group/open-code-review
brew install open-code-review
curl -fsSL https://open-codereview.ai/install.sh | sh
```

アップストリームのリリースが必要な場合には役立ちます。このフォークのコードが必要な場合は使わないでください。アップストリームのドキュメントサイトは <https://open-codereview.ai> です。

## ドキュメント {#documentation}

サイトのソースはこのリポジトリにあります:

- [インストール](../../pages/src/content/docs/ja/installation.md)
- [クイックスタート](../../pages/src/content/docs/ja/quickstart.md)
- [設定](../../pages/src/content/docs/ja/configuration.md)
- [CLI リファレンス](../../pages/src/content/docs/ja/cli-reference.md)
- [レビュールール](../../pages/src/content/docs/ja/review-rules.md)
- [インテグレーション](../../pages/src/content/docs/ja/integrations/coding-agents.md)
- [FAQ](../../pages/src/content/docs/ja/faq.md)

サイトをローカルでビルドするには [pages/README.md](../../pages/README.md) を参照してください。公開サイトのデプロイはアップストリームリポジトリに限られており、このフォークは公開しません。

## ライセンス {#license}

Apache-2.0。[LICENSE](../../LICENSE) を参照してください。
