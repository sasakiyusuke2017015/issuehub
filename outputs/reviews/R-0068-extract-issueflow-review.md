# Review: 課題の記録を issuehub の DB だけで持つ Plan（計画レビュー・Claude Code の途中のレビュー 6 回目）

| 項目 | 値 |
|---|---|
| レビュー ID | extract-issueflow-claude-review-v40-3-7bec1690 |
| 作成日時 | 2026-12-08 17:46 JST |
| レビュアー | Claude Code（code-reviewer。同じ製品の途中のレビューで、最後の APPROVE に数えない） |
| レビュー種別 | 計画 |
| ブランチ | `feature/extract-issueflow-pr3` |
| 対象版 | 7bec16900272887437e95ab8a98525b7dcb70b2c |
| 関連 PR | TBD |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0001 | Claude Code の途中のレビュー 5 回目（R-new14）の指摘を直した版 |

## 依頼

1. 直前の 2 回で足した所（`ISSUEHUB_PROJECT`・`restore-snapshot` の既存プロジェクト・manifest を PR 6 で広げる・`pr_states` の範囲・webhook の秘密と登録・戻すためのブランチの積み直し・`pr_files` のマージの時刻と期間の終わり）が新しい矛盾を生んでいないか
2. PR 3 を作る人が、PR 3 の節と、それが依る節だけを読んで迷わず作れるか（決まっていない値・PR 3 と PR 3b 以降の境目）

失敗の筋書きが書けるものだけを指摘にする。

## 判定

| 項目 | 判定 | スコープ / 意味 |
|---|---|---|
| 最終判定 | NEEDS WORK | BLOCKER 2 件 |
| Plan 判定 | NEEDS WORK | kit の push が対象を古い本文で上書きしうる・版の口の値が設計と検証 3b で食い違う |
| 実装判定 | N/A | 計画レビューのため |
| 記録整理 | OK | R-new13・R-new14 の対応は判断ログのとおりに反映されている |

## 指摘事項

| 重大度 | Plan 内位置 | 指摘 | 推奨修正 |
|---|---|---|---|
| [BLOCKER] B1 | 420・421・438・442・766・767 | kit を push したときに何を送るかが決まっていない。kit には対象の指定の改訂（今より古いことがある）・過去の Review・起票・フローが入り、`records push` が変更を何と比べるかが無い。今の本文と比べる実装では、検証 1d の 13 行目で棚の Plan が改訂 1 の本文で上書きされ、`base` は kit の版なので 409 にならない。14 行目は今の改訂が 3 以上かだけを見るので、上書きでも通る | kit からは下書きの Review だけを送り、ほかのファイルが変わっていたら止める。checkout と kit の状態に取り出した本文の SHA-256 を控えて比べる。PR 3 の試験と 1d に、push の後も対象の改訂と本文が同じことを足す |
| [BLOCKER] B2 | 242・922 | 版の口は設計と migration の CHECK で `api`・`mcp`・`web`・`import` だが、検証 3b の 4 行目は `/issue-sync` の後の口を `ops` と期待している。設計どおり作ると 3b が必ず落ち、`ops` を足すと CHECK と棚の保存の口が決まらない | 口の値を 1 か所で列挙し、3b を `api` に直す（または `ops` を足して migration と棚の保存の口を書く） |
| [NICE-TO-HAVE] N1 | 425・591・599・691・701〜703・745・855・360 | `turn list`・`audit list`・`records line`・`reviews list` の絞り込みをどの PR で作るかが無い。PR 3b の試験は `audit list` を前提にしている | PR 3 の作業に足す（PR を見る指摘は PR 3b） |
| [NICE-TO-HAVE] N2 | 256・264・682・700 | 空のプロジェクトでの検証台帳（ID `V`）の作り方が無く、「作成の要求に ID を書いたら 422」をそのまま当てると検証 1b の `ledger.json` が 422 になる | 台帳はプロジェクトに 1 件で、ID を書かずに送るとサーバが `V` にし、2 件目は 409 と決める |
| [NICE-TO-HAVE] N3 | 320・754・545・548・574 | token の名前の一意の範囲が無く、`tokens revoke <名前>` はプロジェクトを取らない。`ai-edu` と `issuehub` に同じ名前を作ると、作れないか、取り消しが両方に効く | 一意を `(project, name)` にし、`revoke --project <id> <名前>` にする |
| [NICE-TO-HAVE] N4 | 331・332 | `row` は台帳を `V` で指すのに、`step` は `V-NNN` を記録の位置で取り、API のパスで 404 になる | `step` も `V` と `V-NNN` の形に揃える |
| [NICE-TO-HAVE] N5 | 332・336・472・723・729 | サーバが入れる日付のタイムゾーンと、`作成日時` を誰が書くかが無い。UTC で入ると朝の手順の日付が前日になり、`pr_files` の判定もずれる | Asia/Tokyo と書き、`作成日時` が無ければサーバが入れると書く |
| [NICE-TO-HAVE] N6 | 775・789 | `dev sign-webhook` がプロジェクトを取らず、プロジェクトごとの秘密のどれで署名するかが決まらない。秘密の無いプロジェクトへの配信の扱いも無い | `--project` を取り、秘密の無いプロジェクトへの配信は 401 と書く |
| [NICE-TO-HAVE] N7 | 506・525・910 | 日の最初の 1 回だけ写しを取る印がプロジェクトごとでないと、同じ日に `ai-edu-copy` で始めていたとき、切り替えの日の 3a の 6 行目が落ちる | 日の印をプロジェクトと接続先ごとに持つ |
| [NICE-TO-HAVE] N8 | 254・357・404・678・766・779 | `code` の語が決まっているのは 409 の 4 つと `generation_required` だけで、「対象の固定」「履歴なし」「ID をサーバが振る」は説明だけ | `code` の一覧を書き、検証の期待もその語で書く |

## 確かめたこと

- 読んだもの: Plan の記録の持ち方・番号・検査・書き込み・操作の口・API の決まり・Review の対象版・メモ・写しからの復元・コマンド・forge・切り替え・PR 2〜PR 6・検証 1b・1d・1e・1g・3a・3b・進捗表、R-new13・R-new14 の `## 対応`、PR 2 のコード（`migrations/0001_records.sql`・`cmd/issuehub/main.go`・`internal/api/api.go`）
- 食い違いが無かったもの: `restore-snapshot` が既存のプロジェクトで止まることと 1d（`down -v` の後に流す）、manifest を PR 6 で広げることと世代の運ぶ所、`pr_states` の範囲と照会と PR 3b、webhook の秘密の変数名（ID は `[a-z0-9-]` なので衝突しない）、切り替えの 3 の登録と 3a、戻すためのブランチの積み直し、`pr_files` のマージの時刻と期間の終わり、計画行を変える呼び出し側
- 確かめていないもの: ai_edu の記録、`issueflow backlog` の区分の中身

NEEDS WORK

## 対応

取り込む側（Claude Code）の対応。すべて反映した（見送りなし）。

- B1: `kit.json` に下書きの Review の ID と記録ごとの取り出した本文の SHA-256 を持ち、`records push` は一式から下書きの Review だけを送る（ほかのファイルが変わっていれば何も送らずに止まる）。`checkout` の `state.json` も本文の SHA-256 を控え、変更はそれと比べて決める（今のサーバの本文とは比べない）。PR 3 の自動テストと検証 1d に、push の後も対象の今の改訂と本文が変わらないことを足した
- B2: 版の口を `api`・`mcp`・`web`・`import` と列挙し、呼んだ口で数える（コマンドから呼んだ操作の口は `api`、棚の保存は `web`）と書いた。検証 3b の 4 行目を `api` に直した
- N1: PR 3 の作業に `turn list`・`audit list`（PR を見る指摘は PR 3b）・`records line`・`reviews list` の絞り込み・`backlog list` を足した
- N2: 検証台帳はプロジェクトに 1 件で、ID を書かずに種類 `ledger` を作るとサーバが `V` にする（2 件目は 409）と書いた。検証 1b の `ledger.json` は台帳をこの形で作る
- N3: token の名前はプロジェクトの中で一意にし、`tokens revoke --project <id> <名前>` にした（検証 1d・2a の取り消しも直した）
- N4: `step` を `<Plan の ID か V> <検証の ID（V のときは V-NNN）>` にした
- N5: サーバが書く日付と時刻は Asia/Tokyo（`time/tzdata` を埋め込む）で、作成の要求に `作成日時` が無ければサーバが入れると書いた
- N6: `dev sign-webhook --project <id>` にし、秘密の変数が無いプロジェクトへの配信は空の鍵で照らさずに 401 と書いた
- N7: セッションの開始の写しの日の印を、プロジェクトと接続先ごとに持つと書いた
- N8: `code` の一覧（`id_assigned_by_server`・`target_fixed`・`revision_unavailable`・`generation_required` と 409 の 4 つ）を書き、検証の期待をその語に直した
