# Review: 課題の記録を issuehub の DB だけで持つ Plan（計画レビュー・Claude Code の途中のレビュー 8 回目）

| 項目 | 値 |
|---|---|
| レビュー ID | extract-issueflow-claude-review-v41-1-98a1d15e |
| 作成日時 | 2026-12-08 19:35 JST |
| レビュアー | Claude Code（code-reviewer。同じ製品の途中のレビューで、最後の APPROVE に数えない） |
| レビュー種別 | 計画 |
| ブランチ | `feature/extract-issueflow-pr3` |
| 対象版 | 98a1d15e3eff0551580ff3294de2b2ef292363e1 |
| 関連 PR | TBD |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0001 | Codex の v40（NEEDS WORK）の指摘を直した版 |

## 依頼

PR 3 の書き込みの口と認証まわり（変更のまとまり・`{{id}}`/`{{new:<key>}}`・人が書く状態・検査・409/422 と `code`・`dryRun`・上限・凍結・token・users と権限・ログイン・操作の口・MCP・review-kit と `records push`・メモ）と、それを確かめる検証 1b・1c・1g・2a・2b を見る。節どうしの値の食い違い、PR の境目で後の PR の物に依る試験、検証の行の依存、PowerShell 5.1 で流せるか。失敗の筋書きが書けるものだけを指摘にする。

## 判定

| 項目 | 判定 | スコープ / 意味 |
|---|---|---|
| 最終判定 | NEEDS WORK | BLOCKER 3 件 |
| Plan 判定 | NEEDS WORK | 棚の保存に要る操作が操作の口に無い・画像の送り方と操作の ID が無い・slug の形を検査しない |
| 実装判定 | N/A | 計画レビューのため |
| 記録整理 | OK | R-new13〜R-new17 の対応は判断ログのとおりに反映されている |

## 指摘事項

| 重大度 | Plan 内位置 | 指摘 | 推奨修正 |
|---|---|---|---|
| [BLOCKER] B1 | 329-346・384・610・613・734-736 | 棚の保存は操作の口を使うとあるのに、今の棚の `/api/priority`・`/api/issue/update`・`/api/issue`（`from`）・`/api/check` の skip と due に当たる操作が表に無い。PR 5 の試験（課題の編集・優先度）と 1c の 16〜18 行目（不具合の手順から起票し、`派生元` と手順の欄を 1 つの版で書く）が、OpenAPI にも MCP にも無い口に依る | `priority`・`issue-update`・`ng-issue`（手順に ID が既にあればその ID を返す）・`skip`・`due` を表に足す |
| [BLOCKER] B2 | 315・319・320・353・607・614・714-715・730・897 | 画像を JSON に入れるのか別の口かが無い。2b の 6 行目の 2MB の画像 5 枚は JSON に入れると 5MB の上限で 413。PR 4 の試験の「同じ操作の ID で別の画像は 409」の操作の ID が設計に無く、409 の `code` は 4 つとある。今の棚の `opId` による二重の保存の防ぎがサーバで消える | 画像の口と、要求の大きさの上限、操作の ID（同じ中身は前の結果、違う中身は 409 `op_id_reused`・保持期間・表）を書く |
| [BLOCKER] B3 | 234・342・419・399-401・423・563・818・879 | slug の形を検査しない。題名だけの起票の slug の決め方も無い。棚から日本語の題名で起票すると、戻し方の `export --legacy` が `I-08xx-<日本語>.md` を書き、旧 issueflow の `check`（`SLUG` の形）で落ちて戻せない。`/`・`..` を含む slug は書き出しと checkout のパスを外へ出せる。1f の (B) は CLI の ASCII の slug なので気づけない | slug を `SLUG` の形に限り 422（`invalid_slug`）、長さの上限、題名だけの起票は `memoSlug` の規則で作る。1f の (B) に日本語の題名だけの起票を足す |
| [NICE-TO-HAVE] N1 | 385・465・595・605 | `confirmable` を返す口が棚（PR 5）だけで、PR 3b の試験が確かめる口が無い。PR 3 の `confirm` の forge のあるプロジェクトでの振る舞いが決まらない | PR 3 の `records line --json` と `turn --json` に載せ、PR 3 では forge のあるプロジェクトの `confirm` を 422 にする |
| [NICE-TO-HAVE] N2 | 350・780・787・789-793 | 1e が引く `prs/<n>`、`issues`・`notes` が資源の一覧に無い。状態の語が `merged` と「未取得」で混ざる | 一覧に足し、状態の語を揃える |
| [NICE-TO-HAVE] N3 | 683・687・741・780・714・762 | `curl.exe` の UTF-8 を CP932 の画面で読むと崩れる。JSON を `Set-Content -Encoding UTF8` で書くと BOM が付き 400 になる | 出力の文字コードを UTF-8 にし、BOM なしで書く。サーバと `records push` は BOM を取り除く |
| [NICE-TO-HAVE] N4 | 700 | `Measure-Command` は中の出力を捨て、ID の並びを見られない | 測った後に `issues list --json` で見る |
| [NICE-TO-HAVE] N5 | 341・691 | `wontdo` の理由が必須の位置引数で、`--undo` だけでは引数の検査に落ちる | `--undo` のときは理由を取らない |
| [NICE-TO-HAVE] N6 | 689-690 | 変更の残った `C:/issuehub-work` に取り出し直す扱いが無い | 前提で無いことを確かめ、取り出し直す前に消す |
| [NICE-TO-HAVE] N7 | 204・391・894 | TLS はサーバの前で終えるので、`Secure` を付ける判断の元が無い | `ISSUEHUB_PUBLIC_URL` が `https` なら付ける。OAuth の戻り先もこの値から組む |
| [NICE-TO-HAVE] N8 | 778 | `dev sign-webhook` が `.env` をどこから読むかが無く、署名が合わず 401 になりうる | 流す場所と読むファイルを決める |
| [NICE-TO-HAVE] N9 | 647・808 | 1f の新しい `$S` が 1a の取り込みの clone に無く、取り込みが止まる | 1f の前提で fetch する |
| [NICE-TO-HAVE] N10 | 388・431・549・552 | `users grant` を取り消す口・一覧が無く、`tokens` も一覧が無い | `users revoke`・`users list`・`tokens list` を足す |
| [NICE-TO-HAVE] N11 | 322 | SIGTERM の後に 30 秒待つが、compose の既定の停止の猶予は 10 秒 | `stop_grace_period: 35s` |
| [NICE-TO-HAVE] N12 | 729 | 「チェックを付け直して」の印が決まらず、OK にすると後の行の期待が崩れる | 印と備考を明示する |
| [NICE-TO-HAVE] N13 | 221・231 | `base` の版で導出した値と比べるのに、`derived` は今の版だけを持つ | 比べる相手と作り方を決める |

## 確かめたこと

- 読んだもの: 98a1d15 の Plan の「書き込み」「操作の口」「API の決まり」「Review の対象版」「メモ」「棚の画面」「MCP」「forge とのつながり」「取り込みと書き出し」、PR 3〜PR 6、検証 1a〜1h・2a・2b・3a・3b、R-new13〜R-new17 の `## 対応`、PR 2 の実装（`cmd/issuehub/projects.go`・`internal/store/import.go`）、ai_edu `243759e` の `record-id.mjs` の `SLUG`・棚の README と `gitea-store.mjs` の書き込みの口と `opId`
- 食い違いが無かったもの: 409 と世代の `code`、401/403/423/429/503、添付と画像の上限・照会の間隔・棚の更新の間隔、MCP の道具の数、版の口、検証の token とプロジェクトの作成・取り消し・復元での消え方、1c と 1e の相互参照、1d の kit と `target_fixed`・`revision_unavailable`、PR 3 の試験が後の PR の物に依らないこと（N1 を除く）

NEEDS WORK

## 対応

取り込む側（Claude Code）の対応。すべて反映した（見送りなし）。

- B1: 操作の口に `priority`・`issue-update`・`ng-issue`（手順に起票の ID が既にあれば作らずにその ID を返す）・`skip`・`due` を足し、棚の保存の一覧も揃えた。MCP の道具にはせず、MCP からは `submit_changeset` で同じ変更を送れると書いた
- B2: 画像の口 `POST /api/v1/projects/<id>/images`（1 枚 2MB・SHA-256 のキー・本文はキーを参照し、5MB の上限は本文だけ）と、操作の ID（`opId`。同じ中身は前の結果、違う中身は 409 `op_id_reused`。`op_results` に 7 日・PR 3 の migration）を書いた。409 の `code` を 5 つにし、PR 4 の試験を「同じ中身の画像に同じキー」に直し、PR 3 に試験を足した
- B3: slug を `SLUG` の形・60 文字までに限り、外れたら 422（`invalid_slug`）。slug の無い題名だけの起票は `memoSlug` の規則で作り、英数字の語が無ければ `issue`。PR 3 と 1f の (B) に日本語の題名だけの起票を足した
- N1: `confirmable` を PR 3 の `records line --json` と `turn --json` に載せ、PR 3 では forge のあるプロジェクトの行は偽で `confirm` は 422 にした
- N2: 資源の一覧に `issues`・`notes`・`images`・`prs/<番号>`（PR 3b）を足し、PR の状態の語を `unfetched`・`open`・`closed`・`merged`（人が読む出力は「未取得」）にした
- N3: 検証の始めに `[Console]::OutputEncoding` を UTF-8 にし、JSON の書き換えは BOM なしの `WriteAllText`、サーバと `records push` は先頭の BOM を取り除くと書いた
- N4: 時間を測った後に `issues list --json` で ID を見る形にした
- N5: `wontdo <project> <起票の ID> (<理由> | --undo)` にした
- N6: 1b の取り出しの前に `C:/issuehub-work` が無いことを確かめ、取り出し直す前に消す
- N7: `.env` の `ISSUEHUB_PUBLIC_URL` が `https` なら `Secure`、OAuth の戻り先もこの URL から組む
- N8: `dev sign-webhook` は issuehub のリポジトリの根で流し、`./.env` を読む
- N9: 1f の前提で取り込みの clone を `fetch` する
- N10: `tokens list`・`users revoke`・`users list` を足した
- N11: compose の issuehub に `stop_grace_period: 35s` を書く
- N12: 1c の Offline の行を「不具合のまま備考を『確認用 2』に変えて保存」にした
- N13: 送られた生成物が `base` の版の値とも今の版の値とも違えば 422 にし、`base` の版の値は今の版と違うときだけ `base` の版の記録から導き直すと書いた
