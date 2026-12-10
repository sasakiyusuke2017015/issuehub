# Review: 課題の記録を issuehub の DB だけで持つ Plan（計画レビュー・Codex の 34 回目のレビュー）

| 項目 | 値 |
|---|---|
| レビュー ID | extract-issueflow-codex-review-34-1b1a6d81 |
| 作成日時 | 2026-12-08 16:32 JST |
| レビュアー | Codex |
| レビュー種別 | 計画 |
| ブランチ | `feature/extract-issueflow-pr3` |
| 対象版 | 1b1a6d81ba4534b2d92c606d75e90aeb42a37dde |
| 関連 PR | TBD |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0001 | v34。前回 v33（NEEDS WORK）の B1 と、Claude Code の途中のレビュー 3 回の指摘を直した版 |

## 依頼

計画レビューをしてください。

- 作業ディレクトリは issuehub のリポジトリで、レビュー対象のブランチ feature/extract-issueflow-pr3 をチェックアウトしています
- 手順と観点は .claude/commands/issue-plan-review.md に従ってください（ai_edu から写したルールです。ai_edu の構成（pnpm verify・apps/web・Gitea・develop など）を指す箇所は、このリポジトリ（GitHub・基準のブランチ main）に読み替えてください）
- 対象: outputs/plans/P-0001-extract-issueflow.md
- 前回の Codex のレビューは outputs/reviews/R-0056-extract-issueflow-review.md（v33・NEEDS WORK・対象版 6aafde32bd638154f8e7c1a960aac45ce4f5e3bb）です。その指摘（B1）への対応が十分か、対応で新しい穴ができていないかを確かめてください。その後に Claude Code の途中のレビューを 3 回はさみ（outputs/reviews/R-new4-・R-new5-・R-0059-extract-issueflow-review.md。どれも NEEDS WORK）、指摘をすべて直しました。対応は各 Review の末尾の「対応」の節と、Plan の判断ログの末尾の行にあります。前回の対象版からの差分は git diff 6aafde32bd638154f8e7c1a960aac45ce4f5e3bb 1b1a6d81ba4534b2d92c606d75e90aeb42a37dde -- outputs/plans で見られます。PR 2 の実装は main にあります（internal/・cmd/issuehub・migrations/）。ai_edu の記録はこのリポジトリの隣の ../ai_edu にあります（読むだけ）
- 保存先: outputs/reviews/R-0060-extract-issueflow-review.md（この依頼文を書いた下書きです。`## 依頼` は残し、判定と指摘を同じファイルに書いてください。仮の名前のまま、番号は振らないでください）
- 対象版: 1b1a6d81ba4534b2d92c606d75e90aeb42a37dde
- 同じ対象・同じ対象版・同じ種類で、レビュアー欄が Codex の判定付き Review が既にあれば、レビューし直さずに「済み · <既存 Review のパス> · <verdict>」と返し、保存先にも同じ判定を書いてください（判定の表を同じ値で埋め、指摘の欄に「既存 Review <ID> を再利用」、末尾の verdict も同じ値）。レビュアー欄が別の製品（Claude Code など）の Review は、同じ対象版でも済みにせずレビューしてください
- Review はこの保存先のファイルに判定を書いて完了です（「済み」も同じ）。チャットへの返答だけでは完了になりません。最後に保存先に判定があることを確かめてください
- Review のレビュアー欄は Codex と書いてください
- 指摘には下のレビュー方針の [BLOCKER] / [NICE-TO-HAVE] を付け、ファイルの末尾に verdict を 1 行で書いてください
- 書いてよいのは保存先の Review ファイル（下書き）だけです。ほかのファイルは変更・作成・削除しないでください。git の commit もしないでください
- コマンドからのネットワークは使えません。PR の画面や GitHub の API ではなく、手元のブランチを見てください

前回（v33・NEEDS WORK）からの変更（すべて反映。見送りなし）:
1. v33 の B1: 切り替えの 3 は、流す前に GET /api/v1/projects/ai-edu が 404 であることを確かめ、止めるときは import の終了コードで片付けを決めず、同じ GET が 200 なら projects drop して 404 になってから棚を起動し直す
2. Claude Code の途中のレビュー 1 回目: projects create・freeze・unfreeze・drop を PR 3 で作ると書き、drop はプロジェクトの全部を物理的に消して同じ ID を空に戻す。検証 1f の仮の起票のファイル名を直した。検証 1a の body を Invoke-RestMethod で読む・書き出しの置き場を始める前に消す・控えた $S を 1f で入れ直す・片付けの前に中の import が残っていないことを確かめる
3. 2 回目: プロジェクトに世代（projects.generation）を持たせた。drop は --confirm で ID を 2 回求め、凍結中は止まる。drop が消す表と ON DELETE CASCADE。切り替えの 3 の確かめは docker compose top
4. 3 回目: 世代を運ぶ所（版を返す所はすべて世代も返し、書き込みは base と baseGeneration）と照らし方（無ければ 422 generation_required・違えば 409 generation_mismatch・今の版より大きい base は 409 base_ahead）を決めた。backups restore と restore-snapshot は新しい世代を振る。409 の code を並べた。PR 3 の migration の中身を並べた。検証 1d の復元の後の期待を世代が変わる形にした

特に見てほしい点: 前回の指摘が解消したか。2〜4 で足した drop と世代の設計が、Plan のほかの所（API の決まり・操作の口・MCP・棚・バックアップと復元・切り替えと戻し方・検証の手順）と食い違わないか。BLOCKER は、実装や切り替えが実際に止まる・誤った結果になるものに絞ってください。

レビュー方針:
- 指摘は [BLOCKER] / [NICE-TO-HAVE] にラベル分けすること。
- [BLOCKER] がなければ verdict は APPROVE。[NICE-TO-HAVE] のみで差し戻さない。
- 現行スタック（Go の標準の HTTP サーバ / PostgreSQL と pgvector / Garage / React と TypeScript の SPA / @ai-education/ui）は変えない前提。
  代替ライブラリや全面的な作り直しは指摘しない（レビューのスコープを絞るための線引きで、これらの設計を優遇する意味ではない）。
- 当 PR で変更されていない既存コードの bad practice は指摘しない。
- Review file 末尾に verdict (APPROVE / NEEDS WORK / BLOCKED) を 1 行で明示すること。

## 判定

| 項目 | 判定 | スコープ / 意味 |
|---|---|---|
| 最終判定 | NEEDS WORK | 同じ ID を再利用した場合の書き込み権限と、復元・取り込みの検証手順を修正する |
| Plan 判定 | NEEDS WORK | v33 の B1 は解消。今回の指摘は下記の 4 件 |
| 実装判定 | N/A | PR 2 の実装を計画の前提として参照した |
| 記録整理 | OK | 過去の判定と各指摘への対応を Review と判断ログで追える |

## 指摘事項

| 重大度 | Plan 内位置 | 指摘 | 推奨修正 |
|---|---|---|---|
| [BLOCKER] B1 | [書き込み 1〜3](../plans/P-0001-extract-issueflow.md#L293)・[操作の口](../plans/P-0001-extract-issueflow.md#L334)・[PR 3 の drop](../plans/P-0001-extract-issueflow.md#L583) | 書き込み権限の確認がプロジェクト行のロックより先にある。旧世代の token で権限が確認された要求が待っている間に、別プロセスで `drop` と同じ ID への `import` が完了すると、要求は新世代の行をロックする。作成だけの変更や一部の操作では `base` を省けるため、世代比較が働かず、旧世代の権限で新しいプロジェクトへの書き込みが通りうる。`drop` 後に旧 token で新しい要求を送るだけの試験では、この経路を確認できない。 | ロックしたプロジェクトの世代に対して token と書き込み権限が有効であることを、同じトランザクション内で確認する。旧世代で権限確認済みの要求をロック前で待たせ、drop と再作成の後に再開しても、新世代の版と記録が変わらないことを、`base` なしの要求で確かめる。 |
| [BLOCKER] B2 | [検証 1d の復元後の比較](../plans/P-0001-extract-issueflow.md#L749)・[検証 1d の最終行](../plans/P-0001-extract-issueflow.md#L758) | 正常に復元すると、二つの比較が不合格になる。最初の復元の後は、`--legacy` なしの CLI 書き出しが置く `manifest.json` に世代差が出るため、書き出し先全体を比較すると差分が出る。最後に同じバックアップから復元し直した後も新しい世代が振られるため、`ai-edu-copy` の GET は 4 行目の応答と完全には一致しない。[世代の規則](../plans/P-0001-extract-issueflow.md#L244)・[PR 2 の CLI 書き出し](../../internal/store/export.go#L75) | 記録のファイルを比較し、manifest は世代以外の値が一致することと、世代が変わったことを別々に確かめる。最後の GET も世代以外を 4 行目と比較し、世代は初回の復元時とも異なることを確かめる。 |
| [BLOCKER] B3 | [PR 3 の自動テスト](../plans/P-0001-extract-issueflow.md#L589)・[PR 6 の実装範囲](../plans/P-0001-extract-issueflow.md#L614) | PR 3 の自動テストに `backups restore` と `restore-snapshot` の実行後に世代が変わることが追加されたが、どちらの復元経路も PR 6 で作る計画になっている。現行の分担では PR 3 でこの合格条件を満たせない。 | PR 3 で世代の照合、drop 後の再作成、旧世代の書き込みの拒否を自動テストする。二つの復元コマンドが新しい世代を振り、旧世代の `base` を拒否する通しのテストは PR 6 に置く。 |
| [BLOCKER] B4 | [検証 1a の撤回・やらないの確認](../plans/P-0001-extract-issueflow.md#L644) | 手元の ai_edu の `origin/develop`（`243759e4`）で指定の `git grep` が選ぶ最初の Plan は `P-0012-pgbouncer-tls-proxy.md`。そのヘッダの `ステータス` が 14 行目にあるため、`Select-Object -First 8` では正しく取り込まれていても確認対象の値が表示されない。 | 本文から見出し直後のヘッダ表を取り出し、`ステータス` と `状態` のキーで対象行を選ぶ。値が無い場合や、本文中の別の表にだけ値がある場合も判別できるようにする。 |

## 前回と途中レビューの指摘への対応

| 指摘 | 確認結果 |
|---|---|
| Codex v33 B1 | 解消。手順 3 は取り込み前に 404 を確かめ、中断時はコンテナ内の import が終了するまで待つ。その後の GET が 200 なら drop し、404 が確認できてから旧棚と書き込みを再開する。PR 2 の import はプロジェクト作成を含めて一つのトランザクションで行い、GET はプロジェクトが無ければ 404 を返す。[切り替え手順 3](../plans/P-0001-extract-issueflow.md#L535)・[PR 2 の import](../../internal/store/import.go#L59)・[GET が参照する行](../../internal/store/store.go#L163) |
| Claude Code 1 回目 | 管理コマンドの担当 PR と物理削除が定義され、検証 1f の起票も旧 issueflow の仮ファイル名の形になった。検証 1a の GET の確認に残る問題は今回の B4 に記載した。[PR 3](../plans/P-0001-extract-issueflow.md#L583)・[検証 1f](../plans/P-0001-extract-issueflow.md#L800) |
| Claude Code 2 回目 | 同じ ID と版を再利用しても、世代でモデルと `base` を識別できる。PR 2 の migration では既存のカウンタ・記録・版・改訂・導出表が `ON DELETE CASCADE` でつながっている。新しい表にも適用する方針で、凍結した戻し元は drop を拒む。進行中の要求の権限は今回の B1 に記載した。[世代](../plans/P-0001-extract-issueflow.md#L244)・[PR 2 の migration](../../migrations/0001_records.sql#L19)・[切り替え後の戻し方](../plans/P-0001-extract-issueflow.md#L547) |
| Claude Code 3 回目 | REST・操作の口・MCP・棚・`checkout` とレビュー一式に世代を渡す規則が入り、写しの目録と一覧の cursor も世代を持つ。二つの復元経路に新しい世代を振る規則は整合している。検証への反映漏れは今回の B2・B3 に記載した。[世代](../plans/P-0001-extract-issueflow.md#L244)・[API](../plans/P-0001-extract-issueflow.md#L337)・[棚](../plans/P-0001-extract-issueflow.md#L372)・[レビュー一式](../plans/P-0001-extract-issueflow.md#L429)・[MCP](../plans/P-0001-extract-issueflow.md#L441) |

## 妥当性レビュー

- DB を正本にする範囲、既存の番号を保つ条件、ai_edu の運用切り替えとロールバックの境界が明記されている。マージ前の片付けでは同じ ID を空け、マージ後に戻すときは書き出し後も凍結したプロジェクトを残す。[スコープ](../plans/P-0001-extract-issueflow.md#L112)・[中断と戻し方](../plans/P-0001-extract-issueflow.md#L541)

## 過去事例からの教訓

- ai_edu の `243759e4` で P-0440 は進捗と F-0732 の対応を持ち、設計と手順を P-0001 に委ねている。DB の外部公開を撤回した P-0012 の方針とも整合し、P-0001 では DB のポートを外へ出さず、issuehub の入口を社内 LAN に限る。[記録の持ち方](../plans/P-0001-extract-issueflow.md#L567)・[構成](../plans/P-0001-extract-issueflow.md#L168)・[論点](../plans/P-0001-extract-issueflow.md#L954)

## 検証

- HEAD と作業ツリーの Plan は指定版と一致。ローカルの Review と参照の履歴に、同じ対象・同じ版・同じ種別の判定付き Codex Review は見つからなかった。
- 対象 Plan、v33 からの差分、前回と途中 3 回の Review および対応、判断ログを照合した。対象差分の `git diff --check` は通った。
- ローカルの `main` は PR 2 のマージ前だったため、PR #4 を含むローカルの `origin/main`（`a681e186`）を照合に使った。対象版との間で `internal/`・`cmd/issuehub/`・`migrations/` に差分はなかった。
- DB の復元、PowerShell・Compose の検証、実際の切り替えは未実施。判定は手元の文書・Git オブジェクト・実装の読み取りに基づく。

NEEDS WORK

## 対応

取り込む側（Claude Code）の対応。すべて反映した（見送りなし）。

- B1: 書き込みの 2 で、`projects` の行のロックを取った後に、1 で確かめた token（ブラウザのログインなら付けた権限）が今の世代のプロジェクトに対して有効で書けることを、同じトランザクションの中で確かめ直す。`drop` は token と権限ごと消すので、待っている間に `drop` と同じ ID への `import` が入ると 401 / 403 になる（`base` を付けない作成や操作の口でも同じ）。PR 3 の自動テストに「1 の認証を通った後にロックの前で待たせた `base` なしの書き込みを、`drop` と取り込み直しの後に再開しても 401 で、新しい世代の版と記録が変わらない」を足した
- B2: 検証 1d の 7 行目は、`outputs/` の比較と、`generation` を除いた `manifest.json` の比較（`Compare-Object`）に分け、`generation` だけが違うことを見る。6 行目は `generation` を控え、最後の行の GET は `generation` を除いて 4 行目と比べ、`generation` が 4 行目とも 6 行目とも違うことを見る
- B3: 復元で世代が変わり前の世代の `base` が 409 になる自動テストを、PR 3 から PR 6（復元のコマンドを作る PR）に移した。PR 3 には世代の照合・`drop` と取り込み直し・前の世代の書き込みの拒否のテストが残る
- B4: 検証 1a の 4・5 行目は、本文を行に分けて `Select-String -Pattern '^\| (ステータス|状態) \|'` でヘッダの表の行を選ぶ（進捗表の見出しは `| 種類 |` で始まるので当たらない。行が出なければ不具合）
