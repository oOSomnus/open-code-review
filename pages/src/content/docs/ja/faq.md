---
title: FAQ
sidebar:
  order: 14
---

よくあるエラー、想定外の挙動、そして「これは仕様ですか？」という疑問をまとめました。
ここにあなたの問題が見つからない場合は、実行した手順と完全な出力を添えて
[GitHub issue](https://github.com/alibaba/open-code-review/issues) を作成してください。

## 設定と起動 {#configuration-startup}

### `no valid LLM endpoint configured` {#no-valid-llm-endpoint-configured}

```
no valid LLM endpoint configured; one of OCR_LLM_URL/OCR_LLM_TOKEN/OCR_LLM_MODEL,
~/.opencodereview/config.json, or ANTHROPIC_BASE_URL/ANTHROPIC_AUTH_TOKEN/
ANTHROPIC_MODEL must be set
```

OCR はエンドポイント解決チェーン全体（[設定](../configuration/#reuse-existing-environment-variables)）を
たどりましたが、完全な `(URL, token, model)` の三つ組を見つけられませんでした。次のいずれかを
行ってください。

- `ocr config set llm.url …` / `llm.auth_token …` / `llm.model …` を実行して
  `~/.opencodereview/config.json` を埋める、**または**
- `OCR_LLM_URL` / `OCR_LLM_TOKEN` / `OCR_LLM_MODEL` をエクスポートする、**または**
- すでに Claude Code を使っている場合は、`ANTHROPIC_BASE_URL` / `ANTHROPIC_AUTH_TOKEN` /
  `ANTHROPIC_MODEL` をエクスポートする。

その後 `ocr llm test` で接続性を検証してから、レビューを再試行してください。

### `ocr llm test` が誤ったソースを表示する {#ocr-llm-test-shows-the-wrong-source}

OCR は**最後**ではなく**最初**の完全な三つ組を採用します。したがって、設定ファイルに
すでに 3 つの llm.* key がすべて揃っていると、環境変数は無視されます。環境変数を有効にするには、
設定 key を削除する（ファイルを削除するか手動で unset する）か、`ocr config set` で新しい値に
切り替えてください。

### `ocr llm test` が 401 / 403 を返す {#401-403-from-ocr-llm-test}

token に scope が不足している、期限切れ、あるいはベンダーが一致していません。Anthropic と
OpenAI は異なる auth header と URL 形式を使います——`llm.use_anthropic` が指し先の URL と
一致していることを確認してください。

- Anthropic: URL は `/v1/messages` で終わり、`use_anthropic=true`。
- OpenAI / OpenAI 互換: URL は `/v1/chat/completions` で終わり、
  `use_anthropic=false`。

### `not a git repository` {#not-a-git-repository}

`ocr review` はカレントディレクトリに対して `git diff`（および untracked ファイルに対する
`git ls-files`）を実行します。Git ワークツリー内にいない場合は、早期に終了します。リポジトリに
`cd` するか、`--repo /path/to/repo` を渡してください。

### "No tool calls parsed"（ローカルモデル / Ollama） {#no-tool-calls-parsed-local-models-ollama}

```
[ocr] No tool calls parsed for src/foo.go, retrying...
[ocr] Max tool requests reached for src/foo.go.
```

すべてのレビューが `No tool calls parsed` のリトライをループし、"Max tool requests
reached" とコメント 0 件で終わる場合、問題は設定ではなくモデルにあります。OCR はレビュー全体を
ツール呼び出しで駆動するため、**モデルはネイティブなツール呼び出し（function calling）を
サポートしている必要があります**。ツール呼び出しをテキスト出力（あるいは `<think>` ブロック内）で
*語るだけ*のモデルは、prompt をどう調整しても OCR では決して動作しません——`deepseek-r1` は
よくある例です。`qwen3` のようなネイティブなツールサポートを持つモデルは問題なく動作します。
Ollama の場合は、tools サポートのタグが付いたモデルから選んでください:
<https://ollama.com/search?c=tools>。

OCR を介さずに、ローカルモデルを直接検証するには:

```bash
curl http://127.0.0.1:11434/v1/chat/completions -H "Content-Type: application/json" -d '{
  "model": "qwen3:32b",
  "messages": [{"role": "user", "content": "The code below has a bug, use the report_bug tool to report it.\n\nfunc add(a, b int) int {\n  return a - b\n}"}],
  "tools": [{"type": "function", "function": {"name": "report_bug", "description": "Report a bug in the code",
    "parameters": {"type": "object", "properties": {"line": {"type": "integer"}, "description": {"type": "string"}}, "required": ["description"]}}}]
}'
```

合格: 応答に `report_bug` を指す構造化された `tool_calls` 配列が含まれる。不合格: 「呼び出し」が
`content` 内のテキストとして現れる。

モデルがツールを*サポートしている*のに、ローカルハードウェアで応答が遅い場合は、代わりに
LLM タイムアウトを引き上げてください——[タイムアウト](../configuration/#timeouts)を参照。

## フィルタリングとルール {#filtering-rules}

### ファイルがレビューされない {#my-file-isn-t-being-reviewed}

`ocr review --preview` を実行してください（LLM コストなし）。出力には、各候補ファイルが
保持されたか破棄されたかの**理由**が示されます。`vendor/` や `node_modules/` などの
provider ディレクトリ配下のファイルは、端末では 1 行のサマリーに集約されます。
`ocr review --preview --format json` では引き続き全エントリが列挙されます。

```
src/foo.go              modified
src/foo_test.go         modified  (excluded: user_exclude)
imgs/logo.png           binary    (excluded: unsupported_ext)
3 file(s) in provider directories (node_modules/) — not reviewable
```

除外理由は、[ファイルフィルタ](../review-rules/#how-files-are-filtered)のゲートに対応します:

| 理由 | 修正方法 |
|---|---|
| `binary` | 対処不要——バイナリファイルにはレビュー可能なテキストがありません。 |
| `secret_exclude` | 対処不要——`.env`、`id_rsa`、`.netrc` などの認証情報パスは、`include` に含めてもレビュー対象にはなりません。 |
| `user_exclude` | `exclude` リストからそのパターンを削除してください。 |
| `unsupported_ext` | ホワイトリストゲートを回避するため、拡張子を `include` リストに追加してください。 |
| `default_path` | ファイルを `include` に追加してください——組み込みのテストファイル除外パターンを上書きします。 |
| `provider_directory` | 対処不要——`vendor/` や `node_modules/` などの provider ディレクトリは、`include` に含めてもレビュー対象にはなりません。 |
| `gitignore` | リポジトリの `.gitignore` がこのファイルに一致しており、`include` ルールでは上書きできません。レビューしたい場合はパターンを削除するか範囲を狭めてください。コミットおよび範囲のレビューでは追跡済みファイルも一致するため、ルール追加前にコミットされたファイルも除外されます。ワークスペースレビューでは、追跡済みの変更に `.gitignore` は適用されません。 |
| `deleted` | 対処不要——レビュー対象の新しい内容がありません。 |
| `too_large` | diff だけで `max_tokens` の 80% を超えています。`--max-tokens`（または保存された `max_tokens`）を引き上げるか、変更をより小さな commit に分割してください。 |

### カスタムルールが発火しない {#my-custom-rule-isn-t-firing}

`ocr rules check <file-path>` を実行してください。マッチした**レイヤー**と **glob パターン**を
エンドツーエンドで表示します:

```
File: src/api/UserHandler.go
Source: Project (.opencodereview/rule.json)
Pattern: src/api/**/*.go
Rule: …
```

レイヤーが正しくない場合（プロジェクトルールを期待していたのに "System built-in" と表示される等）、
多くの場合**宣言順序**が問題です——最初にマッチしたパターンが優先されます。より具体的なルールを
`rules` 配列内で前に移動するか、glob を修正してください。

### 波括弧展開が動作しない {#brace-expansion-isn-t-working}

`bmatcuk/doublestar/v4` は `{ts,tsx}` の波括弧をサポートします。マッチしない場合は、余分な空白を
確認してください——`{ts, tsx}` のように空白があると、`tsx` に静かにマッチしなくなります。

## レビュー {#reviews}

### あるファイルにコメントが 0 件——本当にレビューされたのか？ {#a-file-shows-zero-comments-was-it-actually-reviewed}

[セッションビューア](../viewer/)（`ocr viewer`）を開き、セッションを見つけ、そのファイルを
含むグループの `main_task` レーンを確認してください（グループはファイルパスをキーとするため、
単独でレビューされたファイルは自身のパス配下に現れます）:

- ツール呼び出しあり + `task_done` で終了 → クリーンにレビューされた。
- ツール呼び出しあり + ループ途中で終了 → エラーカードを探してください。
- `main_task` カードが全くない → ファイルはレビュー前にフィルタされました。上記の[フィルタリングとルール](#filtering-rules)を参照してください。

### コメントの `start_line: 0` と `end_line: 0` {#comments-have-startline-0-and-endline-0}

OCR はコメントを diff 内の正確な行にアンカーできませんでした。よくある原因は 2 つです:

- モデルが `existing_code` を diff からそのままコピーせず、言い換えてしまった。モデルには
  そうしないよう指示されていますが、時々起きます。
- diff のフォーマットが異常（CRLF、tab と空白の混在）で、スライディングウィンドウのマッチングが
  壊れた。

コメント自体は本物です——ただ自動的に配置されなかっただけです。ほとんどのエージェント統合
（SKILL、Claude Code plugin）は `existing_code` フィールドを読み、ファイル内で自ら位置を特定します。

### Token threshold exceeded {#token-threshold-exceeded}

```
[ocr] WARNING: prompt tokens (240000) exceed 80% of max_tokens(200000) [round 1] for group "src/big.sql"
```

そのグループの初期 prompt（ルール + diff + change-files リスト）が、モデルが応答できる前に
すでに `MAX_TOKENS = 200000` の 80 % を超えていました。OCR はそのグループをスキップして続行します——
JSON モードでは `warnings` にも表示されます。

`MAX_TOKENS` が制限するのは**プロンプト**だけです。モデルの出力上限は別の
`MAX_COMPLETION_TOKENS`（`16384`）が制御するため、この警告は常に入力サイズに関するものです。

緩和策:

- 自動生成されたものなら、ファイルを `exclude` リストに追加してください。
- 大きなリファクタリングをより小さな commit に分割してください。
- 一連の小さな commit には、ワークスペースモードで一括レビューする代わりに
  `--commit` モードを使ってください。

### ファイルが小さいのに plan フェーズに時間がかかる {#plan-phase-took-forever-and-the-file-is-small}

まず `ocr review --preview` を実行してください。plan フェーズは次の**いずれか**が成り立つときに
実行されます:

- グループ内の最大のファイルが少なくとも `PLAN_MODE_LINE_THRESHOLD` 行（デフォルト **50**）
  変更された、**または**
- グループに 2 つ以上のファイルが含まれ、それらの `lines.changed` の合計が
  `PLAN_MODE_GROUP_LINE_THRESHOLD`（デフォルト **100**）に達する。

そのため、小さなファイルでも、合計が閾値に達する他の変更とグループ化されれば plan パスが
実行されます。これは意図的な設計です——大きな、または広範囲の diff は plan パスの恩恵を受けます。
より小さな diff なら両方の閾値を下回る可能性があります。レビューの計画処理は
ツールの上書きではなく組み込みテンプレートで制御されるため、このコア動作を変更するには
ソースの編集と再ビルドが必要です。

### "Max tool requests reached" {#max-tool-requests-reached}

```
[ocr] Max tool requests reached for src/foo.go.
```

モデルが 100 回（`MAX_TOOL_REQUEST_TIMES`）のツール使用ラウンドを使い切ったのに `task_done` を
呼びませんでした。その時点までに発せられたコメントは、依然として収集されレンダリングされます。
ほとんどのグループでこうなる場合、原因は通常次のいずれかです:

- モデルが「終了時に `task_done` を呼ぶ」指示に従うのが苦手。より強力なモデル
  （例: Claude Opus）に切り替えてください。
- あるツールがエラーを返し続け、モデルがリトライし続けている。セッション JSONL を確認してください——
  同じツール結果が繰り返されるなら、それが原因です。
- グループが実際に大きく、コンテキストが重く、100 ラウンドでは足りない。上限を
  `--max-tools <n>`（例: `--max-tools 150`）で引き上げてください。解決された正の値は上限を
  そのまま設定し、1〜49 は `50` に切り上げられ、`0` はテンプレートのデフォルト `100` を維持します。
- モデルがネイティブなツール呼び出しをまったくサポートしていない（ローカルモデルでよくある）——
  [「No tool calls parsed」（ローカルモデル / Ollama）](#no-tool-calls-parsed-local-models-ollama)を参照してください。

### 一部のサブエージェントが失敗すると、なぜ非ゼロで終了するのですか？ {#some-sub-agents-fail-why-is-the-exit-code-non-zero}

OCR はグループ単位の失敗を分離し、完了したグループの指摘は引き続き公開します。それでも、
タイムアウト、provider エラー、設定ミスなどの運用上の失敗は、兄弟グループが成功していても
コマンドを非ゼロで終了させ、CI が不完全なカバレッジを検出できるようにします。設定された予算上限
だけが原因の部分的なレビューは、成功終了のままです。JSON モードでは `manifest.coverage.failed` と
`warnings`、またはテキストのサマリーを確認して、どのグループが失敗したか、実行を再開できるかを
確認してください。

### CI での実行がローカルよりずっと遅い {#ci-run-is-much-slower-than-local}

よくある原因は 2 つです:

- **モデルのレート制限**——スロットリング中は LLM クライアントがバックオフしてリトライします。
  そもそも上限に達しないよう、`--concurrency` を下げてください（例: `4`）。
- **コールドキャッシュ**——provider がプロンプトキャッシュをサポートしていても、デプロイ後の
  初回実行ではその恩恵を受けられません。同じウィンドウ内の後続実行は速くなります。

## 出力と統合 {#output-integration}

### `--audience agent` でも進捗行が出る {#audience-agent-still-has-progress-lines}

それが **stderr** ではないか確認してください。進捗メッセージは時折 stderr に出力されます
（警告、エラー）。`--audience agent` が保証するクリーンな stdout は*パーサー向け*です——
すべてを抑制するにはリダイレクトしてください: `ocr review --audience agent 2>/dev/null`。

### JSON 出力が `{ "files_reviewed": 0, "comments": [] }` {#json-output-is-filesreviewed-0-comments}

レビュー対象がありませんでした。`files_reviewed` はトップレベルのフィールドではなく、
このパスでは `0` を示す `summary` の下にあります。一方 `comments` はトップレベルの `[]` です。
同じオブジェクトには `"status": "skipped"`、`"message": "Review skipped: no items were
selected."`、そして `terminal_state` が `"skipped"`、`coverage.selected` が空の `manifest` が
含まれます。選択ステップが除外したファイルは `coverage.excluded` に一覧され、それぞれ
`exclude_reason` を持ちます。

ファイルを調べて何も見つからなかったレビューも**`comments: []` の JSON オブジェクト**を返します:
`summary.files_reviewed` は実際にレビューしたファイル数を示し、`status` は `"complete"`、
`message` は `"Review complete: 0 finding(s) across N selected item(s)."` です。オプションの
トップレベルフィールドは実行ごとに異なりうるため、オブジェクトの形状やオプション key の有無で
これらの状態を区別しないでください。manifest に基づくレビュー出力では、代わりに
`summary.files_reviewed` または `manifest.terminal_state` を使ってください。呼び出し側は、
後述する manifest なしのパスで `summary` と `manifest` の両方が存在しない場合にも耐える必要が
あります。`review --format json` は常に stdout へちょうど 1 つの JSON オブジェクトを書き、裸の
配列を書くことはありません。

`terminal_state: "complete"` は、選択された集合に対して完了したという意味であり、変更された
すべてのファイルがレビューされたという意味ではありません。選択ステップが除外したファイル
（未対応の拡張子、パスルール、組み込みのシークレットパス、バイナリ、削除済み、または
ファイル単位のサイズ上限超過）は、`--preview` が報告するのと同じ `exclude_reason` とともに
`manifest.coverage.excluded` に記録され、実行を `partial` にすることはありません。このリストは
選択ステップに到達したファイルだけを対象とします。diff provider がそれより前に落としたものは
含まれません: `vendor/` や `node_modules/` など常にスキップされるディレクトリ配下の変更、
`.gitignore` が無視する untracked ファイル、そして commit や範囲をレビューする際に
`.gitignore` に一致する変更です。

manifest なしのファイルゼロのパスはより簡素です: `summary` と `manifest` の両方を省略しつつ、
`"status": "skipped"`、`"message": "No supported files changed."`、`"comments": []` を報告します。
`tool_calls` は常に存在します。`ocr scan` は常に manifest なしで、ファイルゼロのガードに一致すると
このパスを使います。`ocr review` も、manifest の構築に失敗してファイルゼロのガードに一致した場合に
同じパスに到達することがあります。`llm` や `trace_id` などのオプションのメタデータが存在する
場合があります。

### セッション JSONL はどこにある？ {#where-do-session-jsonls-live}

```
~/.opencodereview/sessions/<path-encoded-repo-path>/<session-id>.jsonl
```

リポジトリパスは `/` と `\` を `-` に、`:` を `_` に置き換えてエンコードされます
（例: `/Users/foo/my-repo` → `Users-foo-my-repo`）。セッションは `ocr viewer` で閲覧できます。
ディレクトリを削除すると履歴が消去され、OCR は次回実行時にエンコードされたパスを再生成します。

## パフォーマンスとコスト {#performance-cost}

### どの token にどれだけ費やしたかを知るには？ {#how-can-i-tell-what-tokens-cost-what}

テレメトリを有効にします:

```bash
ocr config set telemetry.enabled true
ocr config set telemetry.exporter console
ocr review
```

メインのレビューループでは、LLM 呼び出しが `llm.request` span を生成し、メトリクスとしても
記録されます。`ocr.llm.tokens_used`（counter、ラベル `model` + `type`）、
`ocr.llm.requests_total`（counter、ラベル `model` + `status`）、
`ocr.llm.request_duration_seconds`（histogram、ラベル `model`）を確認してください。
console exporter はこれらの集計をその場で出力します。ダッシュボードには OTLP exporter に
切り替えてメトリクス基盤へ送ってください——[テレメトリ](../telemetry/)を参照。

### なぜ私のレビューはこんなに高価なのか？ {#why-are-my-reviews-so-expensive}

よくある調整ポイント:

- effort プリセットは各グループのレビューラウンド数を制御します: `low` = 1、
  `medium`（デフォルト）= 2、`high` = 3。コストはラウンド数にほぼ比例するため、安くしたいなら
  `--effort low` が最大のレバーです。`--effort high` が最も高価です。
- plan フェーズは、最大ファイルが 50 行以上、または 2 つ以上のファイルの合計が 100 行以上の
  グループで有効になります。グループごとに追加の LLM 呼び出しが発生するため、実行を安くするには
  これらの閾値を**上げる**必要があります。下げるとより多くのグループが plan を実行し、コストが
  増えます。この 2 つはゼロ付近で同じ挙動にはなりません。`PLAN_MODE_LINE_THRESHOLD` を `0` 以下に
  すると*常に plan*（最も高価な設定）になり、`PLAN_MODE_GROUP_LINE_THRESHOLD` を `0` にすると
  グループ側のゲートが無効になります。グループゲートだけがトリガーになる場合には plan 呼び出しを
  節約できます。トリガーのルールは上記の「ファイルが小さいのに plan フェーズに時間がかかる」を
  参照してください。
- `MAX_TOOL_REQUEST_TIMES = 100` は寛大な設定です。すべてのラウンドを使うモデルは、3 ラウンドで
  終わるモデルより長い（token の多い）会話を生成します。強力なモデルほど早く終わる傾向があります。
  逆に、「max tool requests reached」に対処するため `--max-tools` で引き上げた場合、グループごとの
  コストはほぼ線形に増えると想定してください。
- メモリ圧縮自体も LLM 呼び出しです。長いサブタスクは、レビューラウンドとは別に圧縮ラウンドの
  コストを支払います。
- セマンティックグループ化は実行ごとに小さな LLM 呼び出しを 1 回追加します。参照するのは
  ファイルのメタデータ（パス、ステータス、追加/削除行数）だけで、diff の内容は決して見ないため
  安価です。また、関連ファイルをファイルごとに 1 回ずつではなくまとめてレビューすることで、
  通常は元が取れます。

### LLM 呼び出しを減らすには？ {#how-do-i-reduce-llm-calls}

- `include` リストを追加して、関心のないファイルを OCR がレビューしないようにします。
- アカウントにバースト課金がある場合は、`--concurrency` を低く設定します。
- `--background` を渡します——事前のコンテキストが良くなることで、モデルが
  `file_read` / `code_search` の往復なしに完了できる場合があります。

## プライバシーとセキュリティ {#privacy-security}

### OCR は私のコードをどこかに送るのか？ {#does-ocr-send-my-code-anywhere}

OCR は**diff**（および任意の read ツールのスニペット）を、設定した LLM エンドポイントに送ります。
それ以外はマシンの外に出ません——セッション JSONL とルールファイルはローカルのみです。

テレメトリが有効な場合、`content_logging` フラグは設定レイヤーを通りますが、現在は**どの**コード
パスも制御していません——フラグの値にかかわらず、prompt と応答の内容がコレクターにエクスポート
されることはありません。予約済みとして扱ってください。本番では `false` のままにしてください。
詳細は[テレメトリ](../telemetry/#content-logging)を参照してください。

### LLM に送る前に secret をマスクできるか？ {#can-i-redact-secrets-before-they-re-sent-to-the-llm}

組み込みの機能はありません。推奨されるワークフロー:

1. secret をリポジトリにコミットしない（いつものルール）。
2. ハッシュ素材を含むことが分かっているファイルを `exclude` に追加する。
3. `git diff --no-textconv` フィルターや pre-commit のリダクションを使い、diff に secret が
   入らないようにする。

「リダクションルール」機能はロードマップにあります。
[イシュートラッカー](https://github.com/alibaba/open-code-review/issues)で追跡してください。

## その他 {#misc}

### changelog はどこにある？ {#where-s-the-changelog}

[GitHub Releases](https://github.com/alibaba/open-code-review/releases)——各リリースには
Conventional Commits から生成されたノートがあります。

### OCR は Git 以外の VCS をサポートするか？ {#does-ocr-support-non-git-vcs}

いいえ。diff provider は `git` をシェル実行します。SVN / Mercurial などには新しい provider が
必要です。Hg サポートの issue は[こちら](https://github.com/alibaba/open-code-review/issues)で
オープンです。

### なぜバイナリは `opencodereview` なのに CLI は `ocr` なのか？ {#why-is-the-binary-called-opencodereview-but-the-cli-is-ocr}

リリースで公開される静的バイナリはプロジェクト名（`opencodereview`）で、NPM ラッパーが
使い勝手のため `ocr` としてインストールします。ソースからビルドすると `dist/opencodereview`
（Windows では `dist/opencodereview.exe`）が得られます——`$PATH` 上の `ocr` にコピーしてください。

### このフォークはどうインストール・更新する？ {#how-do-i-install-or-update-this-fork}

`oOSomnus/open-code-review` の clone からビルドします: `make build` を実行し、
`dist/opencodereview` を `PATH` 上の `ocr` としてインストールします。更新するには、フォークの
`main` に戻り、`git pull --ff-only` を実行し、再ビルドしてバイナリを置き換えます。
`ocr --version` で実行中のビルドを確認できます。npm パッケージ、Homebrew formula、
インストールスクリプト、GitHub Release は Alibaba のアップストリーム成果物であり、このフォークを
インストールしません。完全な手順は[インストール](../installation/)にあります。

### アンインストールするには？ {#how-do-i-uninstall}

```bash
rm "$HOME/.local/bin/ocr"                               # fork source build
npm uninstall -g @alibaba-group/open-code-review        # upstream npm install
sudo rm /usr/local/bin/ocr                              # upstream binary install
rm -rf ~/.opencodereview                                # all state
```

追加したバイナリと状態だけを削除してください。OCR は設定、セッション、ユーザー単位のルールを
`~/.opencodereview` 配下に書き込みます。このディレクトリを削除するとそれらが消去されます。

## 関連項目 {#see-also}

- [設定](../configuration/) — LLM エンドポイントの解決と設定 key。
- [レビュールール](../review-rules/) — ファイルフィルタとルール解決チェーン。
- [セッションビューア](../viewer/) — 過去のレビューセッションを検査します。
- [テレメトリ](../telemetry/) — token 使用量と LLM メトリクス。
