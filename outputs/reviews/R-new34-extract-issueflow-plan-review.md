# Review: P-0001 検証台帳の行の作り替えの設計（計画 v32・Claude Code・範囲を絞った版）

| 項目 | 値 |
|---|---|
| レビュー ID | extract-issueflow-claude-code-計画-v32-e0e6076b |
| 作成日時 | 2026-12-18 12:19 JST |
| レビュアー | Claude Code（general-purpose・計画レビュー） |
| ブランチ | `fix/ledger-op-and-cli-5xx` |
| 対象版 | e0e6076beb8dbbfba554c3959668a10f69e84f08 |
| レビュー種別 | 計画 |
| 関連 PR | TBD |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0001 | 検証台帳の行の作り替えの設計（Codex の R-new33 の対応と、入れてよいデータを絞った人の決定の後） |

## 依頼

```text
issuehub リポジトリ（ブランチ fix/ledger-op-and-cli-5xx）の計画レビュー（Claude Code）。手順は .claude/commands/issue-plan-review.md、書式は .claude/rules/plan-review-workflow.md と review-roles.md。

対象: outputs/plans/P-0001-extract-issueflow.md（対象版 e0e6076beb8dbbfba554c3959668a10f69e84f08）
範囲: 節「### 検証台帳の行」（とくに「置き場所ごとの結果」の注と「前の版で保存した台帳」（入れてよい条件・足すもの・入れる手順・入れた後に見つかったとき）・試験の方針の (7) と (10)）、論点 21、判断ログの 2026-12-18 の行、進捗表の「計画 v32」の行、起票 outputs/issues/I-new-restore-ledger-rederive.md（P-0004 への申し送り）。ほかの節は食い違いを見るためにだけ読む。前回の版からの差分は git diff 44d952193c989a3b54245e8b2a59d7e1739dca17 e0e6076beb8dbbfba554c3959668a10f69e84f08 -- outputs。

背景: Codex の計画レビュー 3 回目 outputs/reviews/R-new33-extract-issueflow-plan-review.md（対象版 44d95219・NEEDS WORK・BLOCKER 2・NICE 2）を取り込んだ（同じファイルの「対応」の節）。人の決定（2026-12-18）: この版を入れてよいのは git から取り込み直せるデータ（今は開発 PC の写しだけ）だけにし、改訂の履歴を持つデータ（復元したバックアップ・これからの stg と prod）への当て方（凍結の控えと戻し・導出の表の作り直し・上限を超える台帳の直し方・復元のとき）は P-0004 で決める申し送りにする。projects check は残し、表の外の行が見つかれば取り込み元の台帳を直して取り込み直す。projects rederive と凍結の適用の手順は作らない。論点 19・20・21 は人の決定。決まったことそのものは指摘しない。

とくに見てほしいこと: 1. 入れてよい条件が閉じているか（どのデータが条件に当たり、当たらないデータにこの版が入らないことが手順と P-0004 への申し送りで保たれるか。P-0004 がこの版より先にデータを置く場合） 2. 入れる手順（projects check → 取り込み元の台帳を直して commit → 前の版を止めて drop と取り込み直し → 新しい版を起こす）が、今のコード（internal/store/import.go・admin.go の drop・cmd/issuehub の projects の口）で書いたとおりに通るか、導出の表のずれが取り込み直しで消えるか 3. R-new33 の B1・B2・N1 が I-new-restore-ledger-rederive に漏れなく申し送られているか、N2 の取り込み 4. 範囲を絞った後に、rederive や凍結の手順の名残が本文・試験・論点に残っていないか 5. 試験 (10) の期待が今のコードの判定に合うか

保存先: outputs/reviews/R-new34-extract-issueflow-plan-review.md（この依頼文を書いた下書き。「## 依頼」は残し、判定と指摘を同じファイルに書く。仮の名前のまま）。ほかのファイルは変えない。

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
| Plan 判定 | APPROVE | 入れてよい条件は閉じていて、入れる手順は今のコードで通る。申し送りに R-new33 の B1・B2・N1 が漏れなく入っている |
| 実装判定 | N/A | 計画レビュー |
| 記録整理 | OK | `rederive` と凍結の手順の名残は判断ログ（経緯）にだけあり、本文・試験・論点には残っていない |

## 指摘事項

### [NICE-TO-HAVE] N1. 入れる手順の 3（`drop` して取り込み直す）で、`drop` が消すものと止まる形を一言ずつ書く

[入れる手順](../plans/P-0001-extract-issueflow.md#L599)（対象版の L599〜L604）は今のコードで通るが、`drop` と取り込みのコマンドの形から、書いておくと迷わない点が 3 つある。

- **凍結中のプロジェクト**: `DropProject` は凍結中なら 423（`frozen`・「先に unfreeze」）で止まる（[internal/store/admin.go:211-213](../../internal/store/admin.go#L211-L213)）。凍結の手順は範囲の外にしたので、3 に「凍結しているプロジェクトは `projects unfreeze` で解いてから `drop` する（取り込み直したプロジェクトは凍結していない）」と書く。もとの凍結に戻すかは、開発の写しなら要らないと書けば足りる
- **`drop` で消えて、取り込みで戻らないもの**: `drop` は `projects` から辿れる行を全部消す（token・権限・メモ・`op_results`・PR の状態の表）。取り込みは git の記録だけを入れ、プロジェクトの設定は `projects import` の `--name`・`--forge`・`--repo` で渡し直す（[cmd/issuehub/projects.go:98-132](../../cmd/issuehub/projects.go#L98-L132)）。入れてよい条件の「その後に issuehub へ書いた改訂を残さなくてよい」はメモと改訂の失われ方を含むが、token と設定は改訂でないので、3 か 4 に「取り込みは前と同じ `--name`・`--forge`・`--repo` で流し、使っていた token は `tokens create` で作り直す（MCP とコマンドの設定の token を差し替える）」と書く
- **2 に戻った後の 3**: 取り込みが検査で断られたときは、そのプロジェクトはもう `drop` 済みで、前の版のサーバも止まっている。2 に戻って直した後の 3 は「止める」と「`drop`」を飛ばし、取り込みだけを流し直すと書く（`drop` は無いプロジェクトに誤りを返す）

## 妥当性レビュー

- **入れてよい条件**: 「データがすべて git から取り込み直せる環境だけ」「改訂の履歴を持つデータがある環境には入れない」「P-0004 がこの版より先に stg か prod にデータを置くときは、入れる前に P-0004 で当て方を決める」の 3 つで閉じている。バックアップと stg・prod は PR 6（P-0004）で入るので、この修正が先に入れば、それらは最初から新しい読みで作られる。逆の順のときの決めごとも申し送りの前提の行と合う（人の決定そのものは指摘しない）
- **入れる手順と今のコード**: 1 の `projects check` は読むだけで、前の版のサーバを止めずに新しい版のバイナリで流せる。3 の取り込みは新しい版の検査を通るので（取り込みが `check_failed` で断られることは試験 (a) が固定する）、表の外の行とフェンスの中だけの ID の参照は入らず、`saveDerived` が全部の導出の表を新しい読みで作る（[internal/store/derive.go:12](../../internal/store/derive.go#L12)）。誤りの無いプロジェクトも「ほかは前と同じ commit から」取り込み直すので、R-new29 で見た `ledger_rows` のずれ（本文の変わらない記録の導出の表が前の版の読みのまま）も消える。前の版のサーバを止めてから `drop` するので、止めている間に書き込みは入らない。凍結・`rederive` が要らなくなったので、R-new29〜R-new33 の凍結の控えとサーバのメモリのモデルの穴は、この環境では生まれない
- **申し送り**: [I-new-restore-ledger-rederive](../issues/I-new-restore-ledger-rederive.md) に、R-new33 B1（複数プロジェクトで控えの凍結に戻す・A と B の例）・B2（5MiB を超える台帳を改訂の履歴を保って直す）・N1（復元の後に起動の前の `projects check` だけが落ちたときの行き先）と、R-new29 B1（`restore-failed` の印がある状態）・版を進めない作り直しとサーバのメモリのモデルが、P-0004 で決めることとして並んでいる。R-new33 N2 は置き場所ごとの結果の注（同じ ID の行がフェンスの外の台帳の表にもあれば参照と手順の見出しと昇格はその行に当たる）と試験 (7) に入っていて、[core/steps.go](../../core/steps.go) の `validateLedgerSteps` が `ledger.Rows` を引く読みと合う
- **名残**: `rederive` は本文に「作らない（取り込み直しで作り直す）」の 1 か所だけで、試験・論点 21・置き場所の表には残っていない。凍結の控えの語は、範囲の外にしたものを並べる文（L595）と申し送りにだけある。判断ログの 2026-12-17〜2026-12-18 の `rederive` を含む行は、そのときの経緯の記録で、2026-12-18 の人の決定の行と R-new33 の取り込みの行が後に続くので、読み違えない
- **試験 (10)**: 前の版の台帳を直接入れたプロジェクトで、`projects check` が V-002（表の外の行）と V-003（台帳に無い ID）を出して終了コード 1・何も書かない、関係の無い書き込みが全体の検査で 422（[internal/store/write.go:974-1011](../../internal/store/write.go#L974-L1011)。凍結していないので 423 より先に落ちない）、V-002 への操作が行を探す段で 404、直した台帳での `drop` と取り込み直しで `projects check` が 0 件・`ledger_rows` が V-001〜V-003、は今のコードの判定と合う
- 論点 19〜21 の決定・見出しの行の無い本文の扱い・2026-12-18 の範囲の絞り込み（人の決定）は指摘しない。進捗表の計画 v32 の行と判断ログの最後の 2 行は、本文と合う

## 検証

- 読んだもの: 依頼の範囲（対象版の P-0001 の「検証台帳の行」L556〜L608・論点 21・判断ログ 2026-12-17〜2026-12-18・進捗表）・R-new33 の指摘と対応・起票 I-new-restore-ledger-rederive・`git diff 44d95219 e0e6076b -- outputs`
- 照らしたコード: internal/store/admin.go（`DropProject` の凍結の判定）・cmd/issuehub/projects.go（`projects import` の引数と出力）・internal/store/derive.go（`saveDerived`）・internal/store/write.go（全体の検査）・core/steps.go（手順の見出しの不在の誤り）
- 同じ対象・対象版・製品の判定付き Review は無かった
- していないこと: Go の試験・DB の試験・実際の `drop` と取り込み直し・parity

APPROVE

## 対応

取り込む側（Claude Code・2026-12-18）が書く。判定と指摘は書き換えない。NICE-TO-HAVE の 1 件を P-0001 に取り込んだ（見送りなし・起票なし）。

- N1: 入れる手順の 3 に、凍結しているプロジェクトは `drop` の前に解く（写しは作り直すのでもとの凍結は戻さない）、`drop` は token・メモ・設定も消すので前と同じ `--forge`・`--repo` で取り込み、要る token は `tokens create` で作り直す、取り込みが断られて 2 に戻ったときは取り込みだけを流し直す、の 3 つを書いた。入れてよい条件に、git に無いメモと token を残さなくてよいことを足した
