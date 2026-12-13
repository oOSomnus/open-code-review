---
title: クイックスタート
sidebar:
  order: 3
---

数分で初回のコードレビューを実行できます。

## 前提条件 {#prerequisites}

- **Git ≥ 2.41**
- **Go ≥ 1.26.10**（このフォークをソースからビルドする場合）。
- **LLM の API key または既存の Pi ログイン**。[委任モード](../integrations/delegate/)を使う場合は不要です。ホスト agent がモデルを提供します。

組み込みプロバイダーに Node.js と npm は不要です。必要なのはオプションの Pi バックエンドだけです。

## ステップ 1 — CLI をインストールする {#step-1-install-the-cli}

このフォークは npm に公開されていません。ソースからビルドします:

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

> Windows でのビルド、更新手順、そして別のビルドをインストールするアップストリーム Alibaba の配布チャネルについては [インストール](../installation/) を参照してください。

## ステップ 2 — LLM を設定する {#step-2-configure-an-llm}

> [委任モード](../integrations/delegate/)を使用している場合（例：Claude Code 内で実行）、ホスト agent がモデルを提供します —— ステップ 4 に進んでください。

```bash
ocr config provider
```

組み込みまたはカスタムの provider を選択し、API key を入力し、モデルを選び、すべてを設定ファイルに保存したうえで、`ocr llm test` を 1 回実行してエンドポイントを検証します。あとでモデルを切り替えるには:

```bash
ocr config model
```

### 代替方法：非インタラクティブコマンド {#alternative-non-interactive-command}

CI や TUI のない環境では、`ocr config set` で同じ設定に直接書き込みます:

```bash
ocr config set provider                    anthropic
ocr config set model                       claude-opus-5-5
ocr config set providers.anthropic.api_key sk-ant-xxxxxxxxxx
```

## ステップ 3 — 接続性をテストする {#step-3-test-connectivity}

```bash
ocr llm test
```

`no valid LLM endpoint configured` のようなエラーが出た場合は、ステップ 2 の設定を再確認してください。401 / 403 は token が誤っているか期限切れであることを示します。

## ステップ 4 — 初回のレビューを実行する {#step-4-run-your-first-review}

任意の Git リポジトリに移動して実行します:

```bash
cd path/to/your-repo

# Workspace mode — reviews staged + unstaged + untracked changes (default)
ocr review

# Branch range — reviews feature-branch's changes since it diverged from main (merge-base mode)
ocr review --from main --to feature-branch

# Single commit — reviews the diff that commit introduced
ocr review --commit abc123
```

> `ocr review` の完全な引数一覧（並行数の調整、出力形式、audience モード、背景コンテキストなど）と、その他すべてのサブコマンドは [CLI リファレンス](../cli-reference/) を参照してください。

### 先に何がレビューされるか見てみたい場合 {#want-to-see-what-would-be-reviewed-first}

```bash
ocr review --preview              # workspace
ocr review -c abc123 --preview    # commit
```

### ターミナル UI を使いたい場合 {#prefer-a-terminal-ui}

`ocr tui` は、Review changes、Scan files、Sessions、Reports、Providers & models を 1 画面にまとめたワークベンチを開きます。素の `ocr` も、引数もフラグもなく、入力と出力の両方が端末であれば同じワークベンチを開きます。リダイレクトされたストリームでは代わりにヘルプを出力します。スクリプトは引き続き `ocr review` と `ocr scan` を明示的に呼び出してください。キー操作と動作は [CLI リファレンス](../cli-reference/#ocr-tui) を参照してください。

### システム向けの JSON 出力 {#json-output-for-systems}

`--audience agent` は人間向けの進捗 UI を抑制し、stdout を JSON / 最終サマリーだけにします —— アップストリームの agent や CI スクリプトが求める形そのものです。

```bash
ocr review --format json --audience agent > review.json
```

## 関連項目 {#see-also}

- [インストール](../installation/) — すべてのインストール方法と OCR の状態ディレクトリ。
- [設定](../configuration/) — すべての環境変数、設定 key、組み込み provider。
- [CLI リファレンス](../cli-reference/) — すべてのサブコマンド、引数、出力モード。
- [レビュールール](../review-rules/) — レビュー対象をカスタマイズします。
- [インテグレーション](../integrations/coding-agents/) — OCR をコーディングエージェントに組み込むか、[CI/CD](../integrations/ci/) で実行します。
- [FAQ](../faq/) — 既知のエラーと対策。
