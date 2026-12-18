# Review: P-0001 検証台帳の行の作り替えの設計（計画 v32・Claude Code・Codex 4 回目の取り込みの確かめ）

| 項目 | 値 |
|---|---|
| レビュー ID | extract-issueflow-claude-code-計画-v32-930f83fb |
| 作成日時 | 2026-12-18 14:20 JST |
| レビュアー | Claude Code（general-purpose） |
| ブランチ | `fix/ledger-op-and-cli-5xx` |
| 対象版 | 930f83fb3d400c81e7015ba5027c1a2a5ccd7ec6 |
| レビュー種別 | 計画 |
| 関連 PR | TBD |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0001 | 検証台帳の行の作り替えの設計（Codex の R-new35 の B1・N1・N2 の取り込み。同じ製品の途中のレビューで、最後の APPROVE ではない） |

## 依頼

```text
計画レビュー（Claude Code の同じ製品のレビュー。最後の APPROVE ではない）。

- 作業ディレクトリ: /home/sdt_op/issuehub（ブランチ fix/ledger-op-and-cli-5xx）。手順と観点は .claude/commands/issue-plan-review.md。書式は outputs/reviews/_template.md と R-new34-extract-issueflow-plan-review を手本にする
- 対象: outputs/plans/P-0001-extract-issueflow.md。対象版: 930f83fb3d400c81e7015ba5027c1a2a5ccd7ec6
- 範囲: 前の対象版 9f94ffa8512f3c23dc40945c7afcd5de4494b97e からの今回の直しだけ（git diff 9f94ffa8 930f83fb -- outputs）。Codex の計画レビュー R-new35-extract-issueflow-plan-review の B1・N1・N2 とその「## 対応」、P-0001 の判断ログの最後の 2026-12-18 の行、起票 I-new-restore-ledger-rederive の足した行
- 見てほしいこと: 1. B1・N1・N2 が指摘どおりに直っているか 2. 書いたコマンドと引数・API が今のコード（cmd/issuehub/main.go の使い方・projects.go の import・admin.go の drop と tokens create・internal/api/api.go の GET /api/v1/projects・internal/store/read.go の Project）と合うか 3. 試験 (10) の V-004 の期待が「置き場所ごとの結果」の注と食い違わないか 4. 範囲の外のものが入り込んでいないか（D64 b。projects rederive や凍結の控えと戻しの手順を戻していないか・P-0004 本体を直していないか）。決まったこと（論点 19〜21・D64 b・GFM との違いの定義）は指摘しない
- 保存先: outputs/reviews/R-new36-extract-issueflow-plan-review.md（仮の名前のまま）。ほかのファイルは変えない。commit・push・codex の起動はしない。保存後に pnpm issueflow check --draft が通ることを確かめる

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
| Plan 判定 | APPROVE | B1・N1・N2 は指摘どおりに直っている。書いたコマンドと API は対象版のコードと合い、試験 (10) の V-004 は置き場所の注と合う |
| 実装判定 | N/A | 計画レビュー |
| 記録整理 | OK | 差分は P-0001・申し送りの起票・R-new35 の 3 本だけで、P-0004 本体・`rederive`・凍結の控えと戻しの手順は戻っていない |

## 指摘事項

### [NICE-TO-HAVE] N1. 入れる手順の 3 の token の作り直しで、期限の日数の出し方と期限切れの token の扱いを書く

[入れる手順の 3](../plans/P-0001-extract-issueflow.md#L606)（対象版の L606〜L612）の token の行は「控えた token ごとに … `--expires <日数>`（期限があれば）」だが、控えと作り直しの単位が違う。

- 控えの `tokens list --project <id> --json` が出すのは期限の時刻（`expiresAt`。[internal/store/admin.go:29-35](../../internal/store/admin.go#L29-L35)）で、`tokens create --expires` が受けるのは今からの日数（0 は期限なし・1〜36500。[internal/store/admin.go:43-60](../../internal/store/admin.go#L43-L60)）。日数の出し方（残りの日数を切り上げる、など）が書かれていない
- `ListTokens` は取り消していない token を期限で絞らずに返す（[internal/store/admin.go:101-102](../../internal/store/admin.go#L101-L102)）。もう期限の切れた token も控えに載り、残りの日数が 0 以下になる。`--expires 0` と読み替えると期限なしの token として生き返る

「期限の切れた token は作り直さない。期限のある token は残りの日数を切り上げて `--expires` に渡す（期限は日の単位でずれる）」の 1 文を足すと、書いたとおりに流せる。
あわせて、`GET /api/v1/projects` は 1 ページ 50 件の頁送り（`limit`・`cursor`。[internal/api/api.go:30-31](../../internal/api/api.go#L30-L31)・[L221-L227](../../internal/api/api.go#L221-L227)）なので、「すべてのプロジェクト」を控えるなら `cursor` で最後まで辿るか `GET /api/v1/projects/{id}` で 1 つずつ引くと書いてもよい（今の開発 PC の写しは件数が少ないので、書かなくても困らない）。

## 妥当性レビュー

- **B1（新しい版を起こす前の確かめ）**: 直っている。「入れてよい条件」（対象版の L596〜L599）に、改訂の履歴を持つデータの DB でこの版（とその後の版）のサーバを起こしてよいのは、(a) データがこの版の読みで作られた（空の DB にこの版で取り込んだか書いた）と確かめたとき、(b) P-0004 が決めた手順をその DB で実施し、すべてのプロジェクトの `projects check` が 0 件で、導出の表（`ledger_rows` を含む）を新しい読みに更新したと確かめたとき、の 2 つだけと書き、P-0004 のデプロイ（起動・版の上げ）と復元の手順に起動前の確かめを置くこと、`Warm` のログは代わりにならないことも書いた。R-new35 B1 の推奨（「決めた」ではなく「その DB で実施・合格・導出の更新を確かめた」を起動の条件にする・方法は P-0004）と一致する。申し送り [I-new-restore-ledger-rederive](../issues/I-new-restore-ledger-rederive.md) の「直し方の方向」にも同じ条件が足され、本文と申し送りの言い回し（新しい読み／この版の読み）が同じものを指している。検査 0 件でも導出のずれが残りうることを条件の 3 つ目（導出の表の更新）で拾っているので、Codex が挙げた「参照の無いフェンス内の行の古い `ledger_rows`」も漏れていない
- **N1（手順の 3 の引数と設定）**: 直っている。コードとの照合:
  - `projects unfreeze <id>`・`projects drop <id> --confirm <id>`・`tokens create --project <id> --scope … --name … [--expires <日数>]`・`tokens list --project <id> [--json]` は [cmd/issuehub/main.go:73-84](../../cmd/issuehub/main.go#L73-L84) の使い方と [cmd/issuehub/admin.go](../../cmd/issuehub/admin.go) の flag と合う。`drop` は `--confirm` が空なら使い方の誤り、ID と違えば 422、凍結中なら 423（[internal/store/admin.go:202-221](../../internal/store/admin.go#L202-L221)）で、手順の「先に unfreeze」と合う
  - `projects import <id> <clone> <commit> --name … --forge … --repo …` は [cmd/issuehub/projects.go:98-132](../../cmd/issuehub/projects.go#L98-L132) の flag と合う（`parseArgs` は位置の引数の後ろの flag を許す）。`baseBranch` は取り込む commit から読むので控えが要らないのも合う
  - `GET /api/v1/projects`（[internal/api/api.go:51](../../internal/api/api.go#L51)。読む口は認証なし）は `Project` の `name`・`forge`・`repo`・`frozen` を返す（[internal/store/read.go:93-104](../../internal/store/read.go#L93-L104)。`forge`・`repo` は null になりうるので「控えにあれば付ける」と合う）。API はサーバが要るので「サーバを止める前に控える」の順も合う
  - token の値は標準出力に 1 回だけ出る（[cmd/issuehub/admin.go:93-99](../../cmd/issuehub/admin.go#L93-L99)）ので、値を記録や出力に残さず MCP と CLI の設定を差し替える書き方は CLAUDE.md の「token の値を出力に出さない」と合う
  - 2 に戻ったときに「取り込みと token の作り直しだけを流し直す」も、`drop` 済みで token も消えているので正しい。残る細部は上の N1
- **N2（試験 (10) の V-004）**: 直っている。前の版の `ledger_rows` に V-001〜V-004 を直接入れ、`projects check` が V-002・V-003 を出して V-004 を出さず、取り込み直した後の `ledger_rows` が V-001〜V-003 になる。これは「置き場所ごとの結果」の注（対象版の L574。フェンスの中の行は置き場所によらず読まない・404・表の外の行の誤りは出ない。参照もフェンスの外の手順の見出しも無ければ台帳に無い ID の誤りにもならない）と食い違わない。V-002 は見出しの行を足して「自分の台帳の見出しの行の下」（表の最後の行・読む）、V-003 はフェンスの外の台帳の表へ移すので、どちらも取り込み直しで読まれる。検査 0 件の台帳でも取り込み直しが導出のずれを消すことを固定するという目的（R-new35 N2）を満たす
- **範囲（D64 b）**: 差分は P-0001（入れてよい条件の 3 行・手順の 3・試験 (10)・判断ログ 1 行・進捗表の参照と系譜の生成行）、起票 1 行、R-new35 の追加だけで、P-0004 本体は変わっていない。`rederive` の語は本文では「作らない（取り込み直しで作り直す）」の 1 か所のままで、導出の表の更新の方法は「P-0004 で決める」に置かれている。手順の 3 の `unfreeze` は `drop` の 423 を避けるためで、凍結の控えと戻しではない（「もとの凍結は戻さない」と明記）。控えの `frozen` は unfreeze の要否を見るためだけに使われ、範囲を広げていない
- **判断ログ・対応の節**: 判断ログの最後の 2026-12-18 の行と R-new35 の「## 対応」は本文の直しと合い、見送りなし（起票なし）も本文どおり。進捗表の計画 v32 の行の参照に R-new35 の NEEDS WORK が足されている
- 決まったこと（論点 19〜21・D64 b・GFM との違いの定義）は指摘しない

## 検証

- 読んだもの: `git diff 9f94ffa8 930f83fb -- outputs` の全体・R-new35 の指摘と「## 対応」・対象版の P-0001 の「検証台帳の行」L573〜L616 と試験 (10)（L635）・論点 21・判断ログの最後の行・起票 I-new-restore-ledger-rederive の全体
- 照らしたコード（対象版）: cmd/issuehub/main.go（使い方）・cmd/issuehub/projects.go（`cmdProjectsImport`）・cmd/issuehub/admin.go（`cmdProjectsDrop`・`cmdTokensCreate`・`cmdTokensList`）・internal/store/admin.go（`DropProject`・`CreateToken`・`ListTokens`・`TokenInfo`）・internal/api/api.go（`GET /api/v1/projects` と頁送り）・internal/store/read.go（`Project`）
- 同じ対象・対象版・製品の判定付き Review は無かった
- していないこと: Go の試験・DB の試験・実際の `drop` と取り込み直し・token の作り直し

APPROVE

## 対応

取り込む側（Claude Code）が書く。上の判定と指摘は書き換えない。

- N1: 取り込んだ。P-0001 の入れる手順の 3 に、期限の切れた token（`tokens list` が出す `expiresAt` が今より前）は作り直さないこと、期限のある token は今から `expiresAt` までの日数を切り上げて `--expires` に渡すこと（省くか 0 は期限なし）と、`GET /api/v1/projects` は 1 ページ 50 件までなので `nextCursor` で続きを読むことを書いた
- 見送りなし（起票なし）。APPROVE の後に Plan を変えたので、直した版で Claude Code の計画レビューを取り直す
