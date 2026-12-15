# Review: 台帳の行でない ID の操作とコマンドの書き込みの 5xx の直し（コードレビュー・Claude Code の途中のレビュー 3 回目・Codex 1 回目の BLOCKER の直しの確認）

| 項目 | 値 |
|---|---|
| レビュー ID | ledger-op-and-cli-5xx-claude-code-review-03-075f9f90 |
| 作成日時 | 2026-12-15 22:33 JST |
| レビュアー | Claude Code（code-reviewer） |
| ブランチ | `fix/ledger-op-and-cli-5xx` |
| 対象版 | 075f9f90a6418024dfcffbb1a54fabee71383b67 |
| レビュー種別 | 実装 |
| 対象行 | Plan を作らない小さな修正（起票 I-0087・I-0073） |
| 比較元 | 09540373650c4140a893ecddbd16bb21cb1add91（Codex 1 回目の対象版。全体は origin/main 21516d5fccb4113a98a05eb34e5ec02c1730f7a1 から） |
| 関連 PR | TBD |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0001 | Plan を作らない修正（I-0087・I-0073）。Codex 1 回目（R-new3-extract-issueflow-code-review）の BLOCKER の直しの確認 |

## 依頼

```text
あなたは Go のサービス issuehub（/home/sdt_op/issuehub。読むだけ。ファイルを書かない・git の書き込みをしない）のコードレビュアーです。

## 対象
- ブランチ fix/ledger-op-and-cli-5xx。対象版 075f9f90a6418024dfcffbb1a54fabee71383b67。
- 今回見る差分: git -C /home/sdt_op/issuehub diff 09540373650c4140a893ecddbd16bb21cb1add91 075f9f90a6418024dfcffbb1a54fabee71383b67（コード 1 commit 1e60dde2・記録 1 commit）。ブランチ全体は git diff origin/main...075f9f90（前の版までは Claude Code の 2 回のレビューで APPROVE）。
- 背景: Codex のコードレビュー 1 回目（outputs/reviews/R-new3-extract-issueflow-code-review.md。NEEDS WORK）の BLOCKER の直し。指摘は、cmd/issuehub/write.go の postOnce が 200/201 と JSON のデコードだけで保存を確定するので、502 の後の再送に代理が 200 と {} を返すと版 0・ID なしで終了コード 0 になる、通常の保存への応答が dry-run の応答でも成功になる、というもの。
- 直し: cmd/issuehub/write.go に expectedResult（要求から dryRun と作る記録の key → 接頭辞を組む）と checkResult（必須の欄・版 1 以上・世代・dryRun の一致・状態 201/200・created の key の過不足と接頭辞）を足し、合わなければ postUnknown で同じ opId で送り直す。internal/store/write.go に KindPrefix を足した。試験は cmd/issuehub/write_test.go の TestWriteRejectsSuccessNotForTheRequest と cmd/issuehub/files_test.go の TestWriteAcceptsEveryServerSuccess。
- サーバの応答の作り: internal/api/write.go の writeResult（DryRun なら 200、ほかは 201）・internal/store/write.go の commit（created は key を付けた作成だけ）・保存済みの結果の再生（op_results）・internal/store/ops.go の ng-issue の再利用・internal/store/create.go。OpenAPI は internal/api/openapi.json の WriteResult。
- 検査（全体の試験と -race）は実装者が別に流しています。あなたは DB を使う試験を流さないでください（ISSUEHUB_TEST_DATABASE_URL を付けない）。DB を使わない go test ./cmd/issuehub -run TestWriteRejectsSuccessNotForTheRequest 程度はよい（PATH=$HOME/sdk/go/bin:$PATH）。

## 必ず見る項目
(a) 計算量と上限
(b) 同時実行の競合
(c) 外部の応答が切れる・縮む・入れ違う・形が違う場合に、取れていない・書けていないものを取れた・書けたと扱わないか
(d) Plan（outputs/plans/P-0001-extract-issueflow.md の「操作の ID」・503）の要件との突き合わせ
(e) 公開スキーマと実際に受ける入力の食い違い、REST と MCP とコマンドの検査の食い違い
最も重要: サーバが実際に返す正常な成功の応答（作成・更新・削除・操作・ng-issue の作成と再利用・dry-run・保存済みの結果の再生・変更のまとまりの key 付きの作成・検証台帳の作成など）のどれかを、新しい検査が誤って結果不明にしないかを、サーバのコードを読んで 1 つずつ確かめてください。正常な実機の応答を誤りにするものは BLOCKER です。
見送ろうとしている NICE-TO-HAVE のうち、正常な入力や正常な相手の応答で誤りになる・記録が壊れるものは BLOCKER として挙げること。

レビュー方針:
- 指摘は [BLOCKER] / [NICE-TO-HAVE] にラベル分けすること。
- [BLOCKER] がなければ verdict は APPROVE。[NICE-TO-HAVE] のみで差し戻さない。
- 現行スタック（Go の標準の HTTP サーバ / PostgreSQL と pgvector / Garage / React と TypeScript の SPA / @ai-education/ui）は変えない前提。
  代替ライブラリや全面的な作り直しは指摘しない（レビューのスコープを絞るための線引きで、これらの設計を優遇する意味ではない）。
- 当 PR で変更されていない既存コードの bad practice は指摘しない。
- Review file 末尾に verdict (APPROVE / NEEDS WORK / BLOCKED) を 1 行で明示すること。

## 返すもの
ファイルは書かず、判定の表・指摘事項の表・実装レビュー・検証・末尾の verdict の 1 行を日本語で返す（実装者が Review ファイルに貼る）。
```

## 判定

| 項目 | 判定 | スコープ / 意味 |
|---|---|---|
| 最終判定 | APPROVE | この Review 全体として次工程へ進めるか |
| Plan 判定 | N/A | Plan を作らない小さな修正。P-0001 の「操作の ID」・503 との突き合わせは実装レビューの (d) |
| 実装判定 | APPROVE | BLOCKER なし |
| 記録整理 | FOLLOW-UP | 見送った件の起票 I-new-cli-proxy-503-unknown-note が P-0001 の判断ログに無い（N1） |

## 指摘事項

| 重大度 | ファイル / 領域 | 指摘 | 推奨修正 |
|---|---|---|---|
| [NICE-TO-HAVE] Low N1 | [outputs/plans/P-0001-extract-issueflow.md](../plans/P-0001-extract-issueflow.md)（判断ログ）・R-new3 の `## 対応` | 実装レビューの (d) で見送った代理の 503 の件は Review の `## 対応` に起票の ID があるが、P-0001 の判断ログに行が無い（足した 1 行は I-0111・I-0112 の件だけ）。agent-orchestration.md §1 は両方に書くことを求める | 判断ログに 1 行足す。理由欄に、二重には入らず案内が欠けるだけであることと、直すと 503 の分け方が変わることを書く |
| [NICE-TO-HAVE] Low N2 | [cmd/issuehub/write.go](../../cmd/issuehub/write.go)（`expectedResult` の `store.ChangesetInput` の枝） | 変更のまとまりで key を付けて作る分岐を確かめる試験が無い。今のコマンドから changesets へ送るのは delete と update だけなので、実機の正常な応答を誤らせることは無いが、key 付きの作成を送るコマンドを足すとこの枝が初めて使われる | DB の要らない表駆動の試験で、key 付きの create（issue と ledger）・key 無しの create・update・delete の期待を確かめる |

## 実装レビュー

### サーバの正常な成功の応答の洗い出し

サーバのコードを読み、実際に返る成功の応答を 1 つずつ新しい検査に当てた。誤って結果不明になるものは無かった。

| 応答 | サーバの作り | 状態 / dryRun | created | 検査の結果 |
|---|---|---|---|---|
| 起票（`issues new`・`notes promote`） | create.go:50-51（Key `issue`）。最小のフローは key が無いので created に入らない | 201 / false | `{"issue":"I-…"}` | 一致 |
| メモの作成 | create.go:73-74（Key `note`） | 201 / false | `{"note":"N-…"}` | 一致 |
| Plan・Audit・Flow の作成 | create.go:242-243（Key は `in.Kind`） | 201 | `{"plan":"P-…"}` など | 一致 |
| RecordInput の issue・review | `CreateIssue`・`CreateReview`（Key `issue`・`review`） | 201 | Kind と同じ key | 一致 |
| 操作（row・step・skip・priority など） | key 付きの作成は ng-issue だけ | 201 | `{}` | 一致 |
| ng-issue の新しい起票 | ops.go:240（Key `issue`） | 201 / 200 | `{"issue":"I-…"}` | 一致 |
| ng-issue の既にある起票の再利用 | ops.go:216・260-261（版は 1 以上・`DryRun: meta.DryRun`・`Records: []string{}`） | 201 / 200 | `{"issue":"I-…"}` | 一致 |
| 削除（`notes rm`） | changeset の delete | 201 | `{}` | 一致 |
| `records push` / `--dry-run` | `?dryRun=1`。dryRun の版は今 + 1 | 200 / true、201 / false | `{}` | 一致 |
| 保存済みの結果の再生 | write.go:316-327。dryRun は保存しない。Created と Records は非 nil で保存。世代は今の世代 | 201 / false | 保存したときの key | 一致 |
| 変更のまとまりの key 付きの作成・検証台帳の作成 | write.go:567-612（台帳の ID は `V`。接頭辞は見ない） | 201 / 200 | key → ID | 期待どおり。今のコマンドからは送らない（N2） |

成功ならどの口も `writeResult`（internal/api/write.go:259-264）を通るので、dryRun なら 200、ほかは 201。OpenAPI の WriteResult は 5 つの欄をどれも required にしていて、検査の必須の欄と一致する。

- (a) 計算量と上限: `expectedResult` は変更の数に比例、`checkResult` は created の数に比例し、どちらも 1 回の送信ごとに 1 回。送信の上限（3 回）と待ちは変わらない
- (b) 同時実行: 新しい共有状態は無い。`want` は送信の前に 1 度作って読むだけ。使い切った失敗では空の res を返し、合わなかった応答の値を呼び出し元へ漏らさない
- (c) 応答が崩れる場合: 欄の欠けや null・版 0・世代が空・dryRun の食い違い・状態と dryRun の食い違い・created の key の過不足・接頭辞の違いを、どれも `postUnknown` にして同じ opId で送り直し、使い切ったら案内を付けて終了コード 2 で終える。本文が途中で切れる場合は既存のとおり。知らない欄は無視するので前向きの互換を保つ
- (d) Plan との突き合わせ: 「操作の ID」の再生の応答はこの形のまま検査を通り、送り直しは同じ opId を使い続けるので二重に入らない。503（deadlock・shutting_down）の扱いは変わらない。代理の 503 で案内が欠ける件の起票での見送りは妥当（判断ログへの記載だけ N1）
- (e) 公開スキーマと 3 つの口: 必須の欄・状態・dryRun の受け方（`1` か `true`）は OpenAPI と実装に合う。MCP の道具はサーバの中で store を呼ぶので影響しない。コマンドが postJSON に渡す要求はどれも値の型で、型の switch が外れて期待が空になる経路は無い。`store.KindPrefix` は今ある表を読むだけ

## 検証

- `go test ./cmd/issuehub -run 'TestWriteRejectsSuccessNotForTheRequest|TestOpBaseFlags|TestWriteErrorDetailsOnlyWhenPresent|TestWriteRetry' -count=1` → ok（DB は使っていない）
- `go vet ./cmd/issuehub ./internal/store` → 出力なし
- 流していないもの: `TestWriteAcceptsEveryServerSuccess`（DB が要る）・全体の `go test`・`-race`・`pnpm issueflow check`。正常な応答の洗い出しはサーバのコードを読んで行った

## 対応

取り込む側（実装担当の Claude Code）が書く。

- N1: 直した。P-0001 の判断ログに、代理の 503 の件を I-new-cli-proxy-503-unknown-note に起票して見送った 1 行を足した
- N2: 直した（3d28ddc9）。`TestExpectedResultCreatedKeys` で、起票・メモ・Review の作成・変更のまとまり（key 付きの issue と ledger の作成・key 無しの作成・update・delete と dryRun）・ng-issue・ほかの操作の期待を固定した

APPROVE
