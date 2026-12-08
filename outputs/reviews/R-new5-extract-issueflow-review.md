# Review: 課題の記録を issuehub の DB だけで持つ Plan（計画レビュー・Claude Code の途中のレビュー 2 回目）

| 項目 | 値 |
|---|---|
| レビュー ID | extract-issueflow-claude-review-v33b-2-a495978b |
| 作成日時 | 2026-12-08 16:20 JST |
| レビュアー | Claude Code（code-reviewer。同じ製品の途中のレビューで、最後の APPROVE に数えない） |
| レビュー種別 | 計画 |
| ブランチ | `feature/extract-issueflow-pr3` |
| 対象版 | a495978bf7065c015265671235f799ce8c3c3437 |
| 関連 PR | TBD |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0001 | Claude Code の途中のレビュー 1 回目の指摘を直した版 |

## 依頼

1 回目の対応の差分（`git diff 30af34b a495978 -- outputs/plans`）が正しく、新しい穴を作っていないかを見る。とくに、PR 3 に足した `projects drop` の物理削除が Plan のほか（コマンドの表・記録の持ち方・凍結・版・戻し方・バックアップ・検証 1f と 2a）や DB のスキーマと矛盾しないか、検証 1a の `Invoke-RestMethod` の行の Markdown、切り替えの 3 の `ps -ef` が image で動くか。そのうえで v30 APPROVE からの全差分で見落としがあれば挙げる。

## 判定

| 項目 | 判定 | スコープ / 意味 |
|---|---|---|
| 最終判定 | NEEDS WORK | BLOCKER 1 件 |
| Plan 判定 | NEEDS WORK | `drop` の後に取り込み直すと、ID と版の番号だけではプロジェクトの状態を一意に指せない |
| 実装判定 | N/A | 計画レビューのため |
| 記録整理 | OK | `issueflow check --draft` は通る |

## 指摘事項

| 重大度 | Plan 内位置 | 指摘 | 推奨修正 |
|---|---|---|---|
| [BLOCKER] B1 | 576（PR 3 の `drop`）・241・299・328・405・582 | `drop` を物理削除にしたので、同じ ID を取り込み直すと版の番号が 1 から振り直しになる（`internal/store/import.go:80`）。(a) サーバのメモリのモデルが ID と版で使い回す作りだと、消す前の v1 のモデルが取り込み直した v1 に当てられる。`drop` と `import` は別のプロセスで、サーバに知らせる経路が無い。(b) 消す前に `checkout` した `base` が、取り込み直した後に同じ版の番号に届くと 409 の判定を通り、古い内容のまま上書きが入る | プロジェクトに「世代」を持たせ、メモリのモデルは ID・世代・版で照らして違えば読み直す。`base` と `state.json` にも世代を入れ、違えば 409。PR 3 の自動テストに足す |
| [NICE-TO-HAVE] N1 | 636・637（検証 1a） | `"\`n"` のバッククォートがインラインコードを閉じ、表示からコピーするとコマンドが壊れる。応答は `charset=utf-8` を付けている（`internal/api/api.go:113`） | `-split '\n'` の形にする |
| [NICE-TO-HAVE] N2 | 528・553・630 | image の実行の段のベースが決まっておらず、slim 系には `ps` が無い。1a の `rm -rf` も shell の道具を前提にする | ホストから `docker compose top issuehub` で見る。または PR 6 の Dockerfile の要件に書く |
| [NICE-TO-HAVE] N3 | 576 | `drop` が消すものの列挙に、後の PR で足す表（`pr_states`・`webhook_deliveries`・`snapshot_pulls`・`chunks`・`embeddings`・`attachments`）が無い。今の `migrations/0001_records.sql` は全部の表が `projects` から `ON DELETE CASCADE` で辿れる | プロジェクトを鍵に持つすべての表を消し、新しい表は `ON DELETE CASCADE` で辿れるようにする。storage の中身は `storage gc` が消す。PR 3b と PR 4 のテストに足す |
| [NICE-TO-HAVE] N4 | 231・253・576 | 「記録は論理削除・改訂は消さない・番号は使い回さない」と `drop` の物理削除が例外として書き分けられていない | 231 と 253 に例外を 1 文足す |
| [NICE-TO-HAVE] N5 | 413・545・576 | `drop` は確認なしで全部を消し、取り消しは全体の復元だけ。切り替えた後の凍結した `ai-edu` を打ち間違いで消せる。凍結中に消せるかも決まっていない | `drop <id> --confirm <id>` にし、凍結中は止めるかを書く。1f・2a の手順も合わせる |

## 検証

- `git diff 30af34b a495978 -- outputs/plans` で、1 回目の B1・B2・N1〜N6 の反映を確かめた
- `migrations/0001_records.sql` の全部の表が `projects` から `ON DELETE CASCADE` で辿れ、物理削除は 1 文で作れることを確かめた。`internal/store/import.go:70-76` の空の判定は論理削除の行も数える
- 検証 1a の Markdown のバッククォートの組を数えた。API は `application/json; charset=utf-8` を返す
- Dockerfile はリポジトリにまだ無く、Plan にもベースの image の指定が無い
- v30 からの全差分を読み、上のほかに止まる穴は見つからなかった。`pnpm issueflow check --draft` は通る

NEEDS WORK

## 対応

取り込む側（Claude Code）の対応。すべて反映した（見送りなし）。

- B1: 「記録の持ち方」に世代を足した。プロジェクトは作るたびに新しい世代（`projects.generation`。UUID）を持ち、版は世代と組で指す。サーバのメモリのモデルは ID・世代・版で照らし、書き込みのロックの中で世代が DB と違えば読み直す。`base`・`checkout` の `state.json`・棚の表示している版にも世代を持たせ、違えば 409（`generation_mismatch`）。PR 3 の migration 0002 で足し、自動テストに「`drop` → 同じ ID への `import` の後、消す前のモデルを使わない・消す前の世代の `base` は 409」を足した
- N1: 検証 1a の 4・5 行目を `-split '\n'` にした（バッククォートを使わない）
- N2: 切り替えの 3 の確かめを、ホストからの `docker compose top issuehub` にした。image の実行の段は `pg_dump` と shell の道具を持ち、distroless にしないと書いた（`rm -rf` を使う手順がある）
- N3: `drop` が消すのは、プロジェクトを鍵に持つすべての表の行（後の PR で足す表も挙げた）とし、新しい表は `projects` から `ON DELETE CASCADE` で辿れるようにする、storage の中身は `storage gc` が消す、と書いた
- N4: 「記録の持ち方」の `record_revisions` の行と「消した記録の番号は使い回さない」に、プロジェクトの `drop` だけは例外と書いた
- N5: `drop <id> --confirm <id>` にし、凍結中のプロジェクトでは止まると書いた。切り替えの 3・途中で止めるとき・検証 1f・2a の `drop` に `--confirm` を足した（1f は `unfreeze` の後、2a は凍結していない）。PR 3 の自動テストに「`--confirm` の ID が違う `drop` と凍結中の `drop` は何も消さない」を足した
