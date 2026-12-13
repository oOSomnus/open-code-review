# Open Code Review へのコントリビューション

このリポジトリは [alibaba/open-code-review](https://github.com/alibaba/open-code-review) の個人フォークです。開発、issue、pull request はすべてここ `oOSomnus/open-code-review` で行われます。Alibaba のリポジトリはこのフォークが同期する上流のソースであり、コントリビューションの対象ではありません。

[English Version](../../CONTRIBUTING.md) | [简体中文版](CONTRIBUTING.zh-CN.md) | [日本語](CONTRIBUTING.ja-JP.md) | [한국어](CONTRIBUTING.ko-KR.md) | [Русский](CONTRIBUTING.ru-RU.md) | [Türkçe](CONTRIBUTING.tr-TR.md) | [Tiếng Việt](CONTRIBUTING.vi-VN.md) | [Bahasa Indonesia](CONTRIBUTING.id-ID.md) | [Português (Brasil)](CONTRIBUTING.pt-BR.md)

## はじめる前に

このフォークは、メンテナーチームを擁する開かれたコントリビューションの場ではありません。書き込み権限はオーナーが付与した人に限られ、変更のレビューとマージはオーナーが行います。権限はないものの問題を報告したい、または変更を提案したい場合は、このリポジトリで issue が有効になっていれば issue を利用するか、すでに共有しているチャネルでオーナーに連絡してください。報告を上流に送らないでください。Alibaba のメンテナーはこのフォークの問題を追跡していません。

上流リポジトリの閲覧、クローン、ダウンロードは問題ありません。上流へのブランチ、issue、pull request のプッシュはこのワークフローの一部ではありません。

## 行動規範

参加には、敬意を払い、ハラスメントのない環境が必要です。人ではなくコードを批評してください。詳しくは [CODE_OF_CONDUCT.md](../../CODE_OF_CONDUCT.md) を参照してください。

## 開発環境のセットアップ

### 前提条件

- [Go 1.26.10+](https://go.dev/dl/)
- [Git 2.41+](https://git-scm.com/)
- Unix では [Make](https://www.gnu.org/software/make/)。Windows で Make を利用できない場合は `go` コマンドを直接使用してください。

`pages/` 配下のウェブサイトには追加で Node.js 24 LTS と npm が必要です。CLI 自体は、任意の Pi モデルバックエンドを使用しない限り Node.js を必要としません。

### ソースの取得

```bash
git clone https://github.com/oOSomnus/open-code-review.git
cd open-code-review
make build
make test
```

`make build` は `dist/opencodereview`（Windows では `dist/opencodereview.exe`）を出力します。このフォークは npm パッケージを公開していないため、チェックアウトをテストするときは上流の npm パッケージをインストールしないでください。

### 改行コード

リポジトリは LF 改行を強制します。コミット時に正規化するよう Git を設定してください:

```bash
git config core.autocrlf input
```

変更で CRLF が混入した場合は、`git add --renormalize .` を実行して結果をコミットしてください。

## 日常の開発

### ブランチ作成

すべての変更は上流ではなく、このフォークの `main` から開始します:

```bash
git fetch origin
git switch -c feat/your-feature-name origin/main
```

作業ブランチは `origin` にプッシュし、ベースが `oOSomnus/open-code-review:main` の pull request を作成します。

接頭辞は変更の種類を表す慣例であり、CI のゲートではありません:

| 接頭辞 | 目的 |
| --- | --- |
| `feat/` | 新機能 |
| `fix/` | バグ修正 |
| `docs/` | ドキュメントのみ |
| `refactor/` | コードのリファクタリング（動作変更なし） |
| `test/` | テストの追加・更新 |
| `chore/` | ビルド、CI、ツールの変更 |

### コミットメッセージ

コミットメッセージは英語で書きます。[Conventional Commits](https://www.conventionalcommits.org/) の形式を推奨します:

```
<type>(<scope>): <short summary>

[optional body]
```

例:

```
feat(viewer): add session search
fix(llm): handle timeout errors in Anthropic API calls
docs(README): update configuration examples
```

`PR Commit Policy` は pull request のタイトルと、本文を含むすべてのコミットメッセージをチェックします。`[skip ci]`、`[ci skip]`、`[no ci]`、`[skip actions]`、`[actions skip]`、または `skip-checks: true` 行を含めないでください。失敗した場合はタイトルを編集するか、該当するコミットを書き換えて修正してください。後からきれいなコミットを追加しても、以前の違反は解消されません。pull request の説明はチェックされません。

### 検証

変更内容に合ったチェックを実行します。Go コードの場合:

```bash
make check   # license headers, English-only sources, go mod tidy, gofmt, go vet
make test    # unit tests with the race detector
make build
```

`make coverage` は CI が使用する合計カバレッジ 90% のしきい値を強制します。ウェブサイトの場合は `pages/` から:

```bash
npm install
npm run typecheck
npm test
npm run build
```

ドキュメントのみの変更では Go の CI ジョブは実行されません。`ci.yml` が Markdown のパスを無視するためです。翻訳やリンクのチェックなど、トリガーパスが一致する他のワークフローは GitHub で引き続き実行されます。レビューを依頼する前に、以下に挙げる関連するローカルチェックを実行してください。

### ライセンスヘッダー

すべてのソースファイル（`.go`、`.js`、`.mjs`、`.ts`、`.tsx`、`.kt`、`.kts`、`.sh`、`.py`、`.css`）には SPDX ヘッダーが必要です。ファイルを作成したら次を実行します:

```bash
make license-add
```

### コードスタイル

- `make check` はその場でフォーマットと整理を行います。事前に別のフォーマットツールを実行しないでください。
- ソースファイルは英語で記述します。`make english-check` は、文書化された除外マーカー以外の非 ASCII 文字を拒否します。
- `internal/llm/providers.go` のプロバイダープリセットを変更した後は `go generate ./internal/llm` を実行し、生成された両方のファイルをコミットしてください。
- コメントはコードで表現できない制約についてのみ書きます。変更内容の説明、上流の issue 番号の引用、プレースホルダーの放置はしないでください。

### テスト

動作変更にはテストを追加します。バグ修正には、修正前は失敗し修正後は成功するテストが必要です。`LC_ALL=C` を設定するため、`go test` を直接実行せず `make test` を実行してください。

## フォークと上流の同期

これらの手順はメンテナー向けの操作です。上流から読み取り、書き込みはこのフォークにのみ行います。

### 完全同期

```bash
git status                     # start from a clean work tree
git remote -v                  # origin must be oOSomnus/open-code-review
git remote add upstream https://github.com/alibaba/open-code-review.git
```

`upstream` リモートが存在しない場合にのみ `git remote add` の行を実行してください。`upstream` リモートが存在するものの Alibaba のリポジトリ以外を指している場合は、いったん停止して意図的に修正してください。リモートを無闇に上書きしないでください。

```bash
git fetch origin
git fetch --no-tags upstream
git switch -c chore/sync-upstream-YYYY-MM-DD origin/main
git rev-parse upstream/main
git log --oneline origin/main..upstream/main
```

`git merge-base --is-ancestor upstream/main HEAD` が成功した場合、フォークにはすでに上流の `main` が含まれています。空の pull request は作成しないでください。そうでない場合はマージし、手作業で競合を解決します:

```bash
git merge --no-ff upstream/main
```

フォーク固有の動作とエントリーポイントを維持し、まだ適用できる上流の修正を取り込んでください。マージを安全に解決できない場合は、部分的な結果をプッシュするのではなく `git merge --abort` を実行してください。上流のコミット、競合の判断、検証内容を pull request に記録します。

上流のマージコミットを含む pull request は、その祖先関係を保ったままマージする必要があります。squash や rebase を行うと、次回の同期で同じ上流コミットが再び現れます。リポジトリが squash または rebase マージしか許可していない場合は、祖先関係を保つ方法でマージできるよう、同期の pull request をオーナーに委ねてください。`main` に直接プッシュしないでください。

### 単一機能の移植

別のトピックブランチを使い、機能を実装するコミットをチェリーピックします:

```bash
git switch -c feat/upstream-port origin/main
git cherry-pick -x <upstream-commit>
```

依存関係の順にコミットを選び、マージコミットの主たる親を推測しないでください。依存関係や変更がすでに含まれているかどうかを特定できない場合は、いったん停止し、`git log` と上流の差分で先に追跡してください。ソースコミットが記録されるよう `-x` 行を残します。競合は上記と同様に解決し、安全に解決できない場合は `git cherry-pick --abort` を使用してください。

プッシュするのはトピックブランチのみで、上流やそのタグには決してプッシュしません:

```bash
git push --no-follow-tags -u origin HEAD
```

フォークの公開済み `main` を書き換えないでください。

## ドキュメント

### ファイルと翻訳

| ファイルグループ | 目的 |
| --- | --- |
| `README.md` と `docs/i18n/README.*.md` | 短いエントリーポイントとその 9 つの翻訳 |
| `CONTRIBUTING.md` と `docs/i18n/CONTRIBUTING.*.md` | このガイドとその 8 つの翻訳 |
| `pages/src/content/docs/<locale>/` | ドキュメントサイト: 英語と `zh`、`ja`、`ko`、`ru`、`tr`、`pt`。`vi` と `id` は英語にフォールバック |
| `pages/src/i18n/<locale>.ts` | 翻訳されたラベルを含むサイトのインターフェース文字列 |
| `examples/`、`extensions/`、`plugins/`、`skills/`、`acp/` | 提供される動作を説明する統合ガイド |

すべての README 翻訳は `README.md` と同じ見出し構造を維持する必要があります。ブロックする `readmes` チェックが見出しのアウトラインを比較します。コードブロック、コマンド、パス、リンク先は言語間で同一に保ち、翻訳するのは文章のみにしてください。サイトのドキュメントページでは、見出しテキストを翻訳する場合も `{#id}` 構文で英語のアンカー ID を維持してください。

### ドキュメントを更新するとき

| 変更 | 更新対象 |
| --- | --- |
| フォークのワークフロー、コントリビューション方針、リポジトリ設定 | このガイド、その 8 つの翻訳、サイトの `contributing` ページ |
| インストール、初回実行の流れ、ルート README | `README.md`、その 9 つの翻訳、`pages/src/content/docs/` 配下の該当サイトページ |
| CLI コマンド、フラグ、設定キー、出力 | それを説明するサイトのトピック（`cli-reference`、`configuration`、`quickstart`、`faq`、統合ページ）と、それを使用するすべての例 |
| 配布やサポートのリンクに触れる上流同期 | 各 URL を再確認する: Alibaba のリンクは上流のソース、上流のリリース、上流の履歴を意味する場合にのみ残し、このフォークのインストールやサポートの窓口として使わない |

上流の配布チャネルは引き続き利用できます。npm、Homebrew、上流のインストールスクリプト、上流の再利用可能な Action、公開されているエディター拡張は、このフォークではなく Alibaba のビルドをインストールします。これらは上流の選択肢として説明し、フォークのバイナリを入手する方法として提示しないでください。

## Pull Request の提出

1. pull request ごとに 1 つの論理的な変更に保つ。
2. 何を、なぜ変更したかを説明し、範囲が変わったら説明を更新する。
3. 変更をカバーするチェックを実行する。
4. 関連する issue があればリンクする。
5. AI が作業を支援した場合は AI の開示を含め、pull request テンプレートを記入する。

コミットメッセージと同じ Conventional Commits 形式のタイトルを使用します:

```
feat(viewer): add session search
```

このリポジトリではオーナーが pull request をレビューします。レビューの期限は保証されておらず、エスカレーション先の別のメンテナーチームもありません。

## AI 支援による開発

AI や LLM ツールの使用は許可されています。ただし、レビューされていないモデルの出力は認められません。AI が関与した場合は、次のルールに従ってください:

1. 初回の issue または pull request で、AI/LLM を使用したことと、使用したツールやモデル名を開示する。
2. モデルが書いたすべての行と、それが変更した内容を理解する。
3. レビューを依頼する前に、AI が生成したコード、テキスト、その他のコンテンツをすべてレビューする。
4. `AI generated -> fixed -> fixed -> fixed` のような繰り返しを提出しない。まず結果を整理する。
5. レビュアーの質問には自分で答える。AI は文言の翻訳や推敲に使ってよいが、説明は自分の言葉で行う。
6. `Assisted-by`、`Co-developed-by` などのトレーラーを含め、コミットを AI/LLM に帰属させない。
7. コミットメッセージは短くし、重要な文脈は pull request の説明に書く。
8. これらのルールに従えない場合は、変更を提出しない。

## ライセンス

コントリビューションを行うことで、あなたの貢献が [Apache License 2.0](../../LICENSE) の下でライセンスされることに同意したものとみなされます。
