# Review: P-0001 検証台帳の行の作り替えの設計（計画 v32・Claude Code・R-new36 の N1 の取り込みの確かめ）

| 項目 | 値 |
|---|---|
| レビュー ID | extract-issueflow-claude-code-計画-v32-3427e7b3 |
| 作成日時 | 2026-12-18 14:17 JST |
| レビュアー | Claude Code（general-purpose） |
| ブランチ | `fix/ledger-op-and-cli-5xx` |
| 対象版 | 3427e7b3e4f356ff3f5ad18cc1fa06b3a835f4a3 |
| レビュー種別 | 計画 |
| 関連 PR | TBD |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0001 | 検証台帳の行の作り替えの設計（R-new36 の N1 の取り込み。同じ製品の途中のレビューで、最後の APPROVE ではない） |

## 依頼

```text
計画レビューの取り直し（Claude Code の同じ製品のレビュー。最後の APPROVE ではない）。

- 作業ディレクトリ: /home/sdt_op/issuehub（ブランチ fix/ledger-op-and-cli-5xx）。手順と観点は .claude/commands/issue-plan-review.md。書式は R-new36-extract-issueflow-plan-review を手本にする
- 対象: outputs/plans/P-0001-extract-issueflow.md。対象版: 3427e7b3e4f356ff3f5ad18cc1fa06b3a835f4a3
- 範囲: 前回の Claude Code の計画レビュー R-new36（対象版 930f83fb・APPROVE・NICE-TO-HAVE N1）の後の直しだけ（git diff 930f83fb 3427e7b3 -- outputs）。R-new36 の「## 対応」と P-0001 の判断ログの最後の行
- 見てほしいこと: 1. R-new36 の N1（期限の切れた token を作り直さない・期限のある token は残りの日数を切り上げて --expires に渡す）と GET /api/v1/projects の頁送りの記述が今のコード（cmd/issuehub/admin.go の tokens create の --expires・internal/store/admin.go の ListTokens と CreateToken・internal/api/api.go の一覧の頁送り）と合うか 2. 範囲の外のもの（D64 b の外: projects rederive・凍結の控えと戻し・P-0004 本体の変更）が入り込んでいないか。決まったことそのものは指摘しない
- 保存先: outputs/reviews/R-new37-extract-issueflow-plan-review.md（仮の名前のまま）。ほかのファイルは変えない。commit・push・codex の起動・sync はしない

レビュー方針:
- 指摘は [BLOCKER] / [NICE-TO-HAVE] にラベル分けすること。
- [BLOCKER] がなければ verdict は APPROVE。[NICE-TO-HAVE] のみで差し戻さない。
- 現行スタック（Go の標準の HTTP サーバ / PostgreSQL と pgvector / Garage / React と TypeScript の SPA / @ai-education/ui）は変えない前提。
  代替ライブラリや全面的な作り直しは指摘しない（レビューのスコープを絞るための線引きで、これらの設計を優遇する意味ではない）。
- 当 PR で変更されていない既存コードの bad practice は指摘しない。
- Review file 末尾に verdict (APPROVE / NEEDS WORK / BLOCKED) を 1 行で明示すること。
```

## 判定

| 項目 | 判定 | スコープ / 意味 |
|---|---|---|
| 最終判定 | APPROVE | BLOCKER なし・NICE-TO-HAVE 1 件 |
| Plan 判定 | APPROVE | R-new36 の N1 は指摘どおりに取り込まれ、token の作り直しと一覧の頁送りの記述は対象版のコードと合う |
| 実装判定 | N/A | 計画レビュー |
| 記録整理 | OK | 差分は P-0001（手順の 3 の 2 行・判断ログ 1 行・進捗表の参照・系譜の生成行）と R-new36 の追加だけで、範囲の外のものは入っていない |

## 指摘事項

### [NICE-TO-HAVE] N1. 手順の 3 の控えの文の細部（頁の大きさと期限のずれ）

[入れる手順の 3](../plans/P-0001-extract-issueflow.md#L608)（対象版の L608・L613）の 2 か所は、コードと食い違わないが言い切りが少し強い／足りない。

- 「一覧は 1 ページ 50 件までなので」: 50 は `limit` を省いたときの既定で、`?limit=` で 1〜100 を選べる（[internal/api/api.go:30-31](../../internal/api/api.go#L30-L31)・[L221-L227](../../internal/api/api.go#L221-L227)）。「既定で 1 ページ 50 件なので」とすると正確になる。`nextCursor` を辿れば件数によらず漏れないので、手順の結果は変わらない
- 「日数を切り上げて `--expires <日数>` に渡す」: `CreateToken` は作った時刻から日数 × 24 時間を期限にする（[internal/store/admin.go:59-62](../../internal/store/admin.go#L59-L62)）ので、作り直した token の期限はもとの `expiresAt` より最大 1 日遅くなる。R-new36 の N1 で添えた「期限は日の単位でずれる（遅い側に）」の 1 句を足すと、控えと作り直した後の `tokens list` を比べた人が戸惑わない

## 妥当性レビュー

- **期限の切れた token を作り直さない**: 合う。`ListTokens` は取り消していない token を期限で絞らずに返し（[internal/store/admin.go:100-104](../../internal/store/admin.go#L100-L104)）、`TokenInfo` の `expiresAt` は JSON で出る（[L28-L35](../../internal/store/admin.go#L28-L35)）。手順の「`tokens list` は期限の切れた token も出すので、`expiresAt` が今より前の token は作り直さない」はこの挙動どおりで、期限切れの token が期限なしで生き返る経路を塞いでいる
- **残りの日数を切り上げて `--expires` に渡す・省くか 0 は期限なし**: 合う。`tokens create` の `--expires` は整数の日数で既定 0（[cmd/issuehub/admin.go:85](../../cmd/issuehub/admin.go#L85)）、`CreateToken` は 0 を期限なし・1〜36500 を受ける（[internal/store/admin.go:43-62](../../internal/store/admin.go#L43-L62)）。切り上げにより残りが 1 日未満でも 1 になり、期限のある token が 0（期限なし）に化けない。もとの token も 36500 日以内で作られているので上限も越えない。ずれの向きだけ上の N1
- **`GET /api/v1/projects` の頁送り**: 合う。ルートは `pageKeys`（`limit`・`cursor`）を受け（[internal/api/api.go:44](../../internal/api/api.go#L44)・[L51](../../internal/api/api.go#L51)）、`ListProjects` は `Paged[Project]` を返し、`nextCursor` は JSON の名前どおり（[internal/store/read.go:212](../../internal/store/read.go#L212)）。「`nextCursor` があれば `?cursor=` で続きを読む」はそのまま流せる。既定 50 の言い方だけ上の N1
- **値の扱い**: 作り直した値は標準出力に 1 回だけ出る（[cmd/issuehub/admin.go:97-99](../../cmd/issuehub/admin.go#L97-L99)）ことと「値を記録や出力に残さない」は R-new36 のときから変わらず合う
- **範囲（D64 b）**: 差分は手順の 3 の控えの文（頁送りの 1 句）と token の行の書き換え、判断ログの 1 行、進捗表の計画 v32 の参照への R-new36 の追加、系譜の生成行、R-new36 の追加だけ。`projects rederive` は本文で「作らない（取り込み直しで作り直す）」の 1 か所のまま（L603）で、凍結の控えと戻しは「P-0004 で決める」（L598）のまま、手順の 3 の `unfreeze` も「もとの凍結は戻さない」のまま。P-0004 本体と起票 I-new-restore-ledger-rederive は変わっていない
- **判断ログ・対応の節**: 判断ログの最後の行と R-new36 の「## 対応」は本文の直しと合い、見送りなし（起票なし）・APPROVE の後に変えたので取り直す、も CLAUDE.md の「APPROVE の後に Plan を変えたら、計画レビューを取り直す」と合う。進捗表の計画 v32 の行は `レビュー待ち` のままで、Codex の最後の APPROVE がまだ無いことと合う
- 決まったこと（論点 19〜21・D64 b・GFM との違いの定義）は指摘しない

## 検証

- 読んだもの: `git diff 930f83fb 3427e7b3 -- outputs` の全体・R-new36 の指摘と「## 対応」・対象版の P-0001 の L596〜L613 と判断ログの最後の行・`rederive` と凍結の控えの語の出現箇所
- 照らしたコード（対象版）: cmd/issuehub/admin.go（`cmdTokensCreate`）・internal/store/admin.go（`TokenInfo`・`CreateToken`・`ListTokens`）・internal/api/api.go（`defaultLimit`・`maxLimit`・`pageKeys`・`page`・`GET /api/v1/projects`）・internal/store/read.go（`ListProjects`・`Paged` の `nextCursor`）
- 同じ対象・対象版・製品の判定付き Review は無かった
- していないこと: Go の試験・DB の試験・実際の `drop` と取り込み直し・token の作り直し・`pnpm issueflow sync` と `check`（依頼どおり流していない）

APPROVE

## 対応

取り込む側（Claude Code）が書く。上の判定と指摘は書き換えない。

- N1: 取り込んだ。P-0001 の入れる手順の 3 を「既定で 1 ページ 50 件」に直し、作り直した token の期限が作り直した時刻から日数 × 24 時間で、もとの `expiresAt` より最大 1 日遅い側にずれることを書いた（言い回しだけの直しなので、Claude Code の計画レビューは取り直さず、Codex の計画レビューの対象版に含める）
- 見送りなし（起票なし）
