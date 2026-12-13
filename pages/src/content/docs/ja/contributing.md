---
title: コントリビュート
sidebar:
  order: 13
---

このサイトは `oOSomnus/open-code-review` の個人フォークに属します。開発、issue、pull request はそこで行われます。Alibaba のリポジトリはこのフォークが同期するアップストリームのソースであり、このフォークの問題を報告する場所ではありません。

## 誰がコントリビュートできるか {#who-can-contribute}

書き込み権限はオーナーが付与した人に限られます。権限がない場合は、このリポジトリで issue が有効であれば issue を利用するか、すでに共有しているチャネルでオーナーに連絡してください。報告をアップストリームに送らないでください。

## 変更はどこへ送るか {#where-changes-go}

- `origin/main` から分岐し、`oOSomnus/open-code-review:main` に対して pull request を作成します。
- 1 つの pull request には 1 つの論理的な変更だけを含め、何をなぜ変更したかを説明します。
- リポジトリガイドの AI 開示とレビューのルールに従ってください。

コミットチェック、ライセンスヘッダー、アップストリーム同期の手順を含む正式なワークフローは [CONTRIBUTING.md](https://github.com/oOSomnus/open-code-review/blob/main/CONTRIBUTING.md) を参照してください。

## 開発とアップストリームの同期 {#development-and-upstream-sync}

日常の作業はフォークの `main` から始めます。アップストリームの同期は別個のメンテナー作業です。`alibaba/open-code-review` を fetch し、意図的に merge または cherry-pick し、pull request にアップストリームの commit を記録します。アップストリームやそのタグに push せず、フォークの公開済み `main` を書き換えないでください。

## チェック {#checks}

Go の変更では `make check`、`make test`、`make build` を実行します。サイトの変更では `pages/` から `npm run typecheck`、`npm test`、`npm run build` を実行します。Markdown のみのドキュメント変更では Go の CI ジョブは実行されませんが、対象パスに一致すれば翻訳とリンクのワークフローは実行されます。

## 翻訳 {#translations}

README の翻訳は `README.md` と同じ見出し構造を保つ必要があります。サイトページは見出しを翻訳するとき `{#id}` で英語の見出し ID を維持し、`vi` と `id` はドキュメントページで英語にフォールバックします。英語のソースと同じ変更の中で、影響を受ける翻訳を更新してください。

## 関連項目 {#see-also}

- [アーキテクチャ](../architecture/) — レビューパイプラインの背後にあるメンタルモデル。
- [ツール](../tools/) — 組み込みツールとその登録方法。
- [インストール](../installation/) — このフォークをソースからビルドします。
