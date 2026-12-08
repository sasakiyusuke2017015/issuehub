# Review: 課題の記録を issuehub の DB だけで持つ Plan（計画レビュー・Claude Code の途中のレビュー 1 回目）

| 項目 | 値 |
|---|---|
| レビュー ID | extract-issueflow-claude-review-v33b-1-5451cb7e |
| 作成日時 | 2026-12-08 16:16 JST |
| レビュアー | Claude Code（code-reviewer。同じ製品の途中のレビューで、最後の APPROVE に数えない） |
| レビュー種別 | 計画 |
| ブランチ | `feature/extract-issueflow-pr3` |
| 対象版 | 5451cb7e55d0d5d6daa40a40dca66ff883329ebf |
| 関連 PR | TBD |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0001 | Codex の v33（NEEDS WORK）を直した版。v30 の APPROVE からの差分を中心に見た |

## 依頼

v30 APPROVE（5335cef3）からの Plan の差分と、それが触る節（取り込みと書き出し・ai_edu の切り替えと途中で止めるとき・戻し方・PR 3・検証 1a・1b・1f・2a・3a）を、PR 2 の実装と ai_edu の 243759e4 に照らして計画レビューする。Codex の v31〜v33 がまだ見つけていない穴を探す。手順のコマンドが PowerShell 5.1 と bash で動くか、実装の出力・終了コード・状態コード・URL と合うか、途中で止まる・誤って合格と扱う経路が無いかを見る。BLOCKER は実際に止まる・誤った結果になるものに絞り、根拠のファイルと行を付ける。

## 判定

| 項目 | 判定 | スコープ / 意味 |
|---|---|---|
| 最終判定 | NEEDS WORK | BLOCKER 2 件 |
| Plan 判定 | NEEDS WORK | 切り替えの 3 の止める経路が、どの PR にも決まっていない `projects drop` の振る舞いに頼っている。検証 1f の手順はそのままでは通らない |
| 実装判定 | N/A | 計画レビューのため |
| 記録整理 | FOLLOW-UP | 判断ログの理由の欄が空・ヘッダの `関連 PR` が一部抜けている（N5） |

## 指摘事項

| 重大度 | Plan 内位置 | 指摘 | 推奨修正 |
|---|---|---|---|
| [BLOCKER] B1 | 527・533（切り替えの 3 と「途中で止めるとき」）・574（PR 3）・412（コマンドの表） | 止める経路は「`projects drop ai-edu` で GET が 404 に戻り、同じ ID へもう一度 `import` できる」ことを前提にしているが、実装計画のどの PR にも `drop` が無く、振る舞いも自動テストも決まっていない。`records` には `deleted` の列があり（`migrations/0001_records.sql:46`）、論理削除で作ると `Import` の空の判定（削除済みも数える。`internal/store/import.go`）と `loadProject`（`internal/store/store.go:163-178`）で止まる。前のプロジェクトの token・権限が残ると、作り直した `ai-edu` に同じ token で書ける | `drop` を受け持つ PR（PR 3）を本文に書き、プロジェクトの行・記録・改訂・版・番号・導出の表・token・付けた権限を物理的に消して同じ ID を空にする振る舞いに決める。自動テスト: `drop` の後に GET が 404・同じ ID への `import` が通る・前の token は 401 |
| [BLOCKER] B2 | 789（検証 1f の (A) の 3 行目） | 作るファイルの名前が `` ai_edu の起票 `I-new-rb-check`.md `` になっている。issueflow の仮の名前は `^[PRIAF]-new…-<slug>\.md$` の形だけ（ai_edu 243759e4 の `packages/issueflow/lib/record-id.mjs`）で、`assign` は番号を振らず、`check` は `fileErrors` で落ちる（`outputs-sync.mjs:222-251`） | `outputs/issues/I-new-rb-check.md` にする |
| [NICE-TO-HAVE] N1 | 632・633（検証 1a） | `curl.exe` の生の JSON を PowerShell 5.1 で読むと、コードページ 932 で `❌ 撤回`・`やらない` が文字化けし、`body` も `\n` を含む文字列として読むことになる（不具合と取り違える方向） | `(Invoke-RestMethod <URL>).body -split "\`n" \| Select-Object -First 1` の形にする |
| [NICE-TO-HAVE] N2 | 635（検証 1a） | `C:/issuehub-export` が既にあると `docker compose cp` は `C:/issuehub-export/export/` に入り、やり直しで古い結果と比べうる。`--stat` は長いパスを切る | 前提に、始める前に `C:/issuehub-export` とコンテナの `/tmp/export` を消すと足し、比較は `--name-status` にする |
| [NICE-TO-HAVE] N3 | 782・788（検証 1f） | 「検証 1a と同じ `$S`」は、別の日の PowerShell では消えている（止まる方向） | 1a で `$S` の 40 桁を控え、1f の前提で入れ直すと書く |
| [NICE-TO-HAVE] N4 | 527（切り替えの 3） | `docker compose exec` の接続だけが切れても、コンテナの中の `import` は動き続けうる（次の 3 の事前の 404 の確かめで止まる） | 片付けで 404 を見る前に、コンテナの中に `issuehub projects import` が残っていないことを確かめる |
| [NICE-TO-HAVE] N5 | 12・1257〜1259 | ヘッダの `関連 PR` に #2 が無い。判断ログの v31〜v33 の行に `理由` の欄が無い | `#1 · #2 · #3 · #4` にし、3 行に理由の欄を足す |
| [NICE-TO-HAVE] N6 | 629（検証 1a） | `docker compose ps` は終わった migrate を出さない | `docker compose ps -a` にする |

## 検証

- `git diff 5335cef3 HEAD -- outputs/plans/P-0001-extract-issueflow.md` の全体と、触る節を読んだ
- PR 2 の実装（`cmd/issuehub/`・`internal/api/api.go`・`internal/store/`・`internal/parity/parity.go`）と手順を照らした。`parity` の最後の行は `違い N 件`、違いか読めないファイルで終了コード 1。無いプロジェクトの GET は 404。コマンドに `drop` はまだ無い
- ai_edu の 243759e4 で、種類ごとの記録の数え方が plan 435・review 2243・issue 732・audit 36・flow 702 になること、`git grep` の 1 本目が P-0012（`❌ 撤回`）と I-0005（`やらない`）であること、記録でないファイルが `_template.md` 5 本と証跡 6 本であることを確かめた
- `git diff --no-index --ignore-cr-at-eol --stat` は改行の違いだけのファイルを出さないことを手元で確かめた
- `pnpm issueflow check --draft` は緑

NEEDS WORK

## 対応

取り込む側（Claude Code）の対応。すべて反映した（見送りなし）。

- B1: 実装計画の PR 3 に、プロジェクトの管理のコマンド（`projects create`・`freeze`・`unfreeze`・`drop`）を作ると書いた。`drop` は、プロジェクトの行と記録・改訂・版・番号・導出の表・メモ・token・付けた権限をすべて物理的に消し、同じ ID を空に戻す。PR 3 の自動テストに「`drop` の後に `GET /api/v1/projects/<id>` が 404・同じ ID への `import` が通る・消す前の token は 401」を足した
- B2: 検証 1f の (A) の 3 行目のファイル名を `outputs/issues/I-new-rb-check.md` にした
- N1: 検証 1a の 4・5 行目は `(Invoke-RestMethod <URL>).body -split "`n" | Select-Object -First 8` で `body` を取り出して見る
- N2: 検証 1a の前提に、始める前に `C:/issuehub-export` とコンテナの `/tmp/export` を消すと足し、比較を `--name-status` にした
- N3: 検証 1a の前提で `$S` の 40 桁を控え、検証 1f で `$S = "<控えた 40 桁>"` と入れ直す（検証 2a は stg で自分の `$S` を入れる）
- N4: 切り替えの 3 の片付けの前に、`docker compose exec issuehub ps -ef` でコンテナの中の `issuehub projects import` が残っていないことを確かめ、残っていれば終わるまで待つ
- N5: ヘッダの `関連 PR` を `#1 · #2 · #3 · #4` にし、判断ログの v31〜v33 の行に理由の欄を足した
- N6: 検証 1a の 1 行目を `docker compose ps -a` にした
