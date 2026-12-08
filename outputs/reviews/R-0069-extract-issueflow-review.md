# Review: 課題の記録を issuehub の DB だけで持つ Plan（計画レビュー・Claude Code の途中のレビュー 7 回目）

| 項目 | 値 |
|---|---|
| レビュー ID | extract-issueflow-claude-review-v40-4-0e2e0ffe |
| 作成日時 | 2026-12-08 19:10 JST |
| レビュアー | Claude Code（code-reviewer。同じ製品の途中のレビューで、最後の APPROVE に数えない） |
| レビュー種別 | 計画 |
| ブランチ | `feature/extract-issueflow-pr3` |
| 対象版 | 0e2e0ffe98a541ce0541c34743ba195580b34716 |
| 関連 PR | TBD |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0001 | Claude Code の途中のレビュー 6 回目（R-new15）の指摘を直した版 |

## 依頼

写しとバックアップと復元（`export` の tar.gz・`manifest.json`・`restore-snapshot`・`backups create/restore`・世代・履歴なしの上限・依頼中の Review の対象版）と、ai_edu の切り替え・戻し方（切り替えの 1〜5・戻し方・検証 1a・1d・1f・1g・3a・3b）を見る。manifest にプロジェクトの設定を足したことが取り込み・`parity`・`export --legacy`・PR 2 の Manifest・検証 1d と食い違わないか、手順のコマンドが書かれたとおりに流せるか（前提の値・前の行で作ったもの・PowerShell 5.1）。失敗の筋書きが書けるものだけを指摘にする。

## 判定

| 項目 | 判定 | スコープ / 意味 |
|---|---|---|
| 最終判定 | NEEDS WORK | BLOCKER 3 件 |
| Plan 判定 | NEEDS WORK | 復元のコマンドが依存先の migrate を先に流す・branch protection を Gitea に当てる段が無い・切り替えの 4 で流し直す 1f の前提が無い |
| 実装判定 | N/A | 計画レビューのため |
| 記録整理 | OK | R-new13〜R-new15 の対応は判断ログのとおりに反映されている |

## 指摘事項

| 重大度 | Plan 内位置 | 指摘 | 推奨修正 |
|---|---|---|---|
| [BLOCKER] B1 | 209・510〜512・759・765・769 | compose の issuehub は `depends_on: migrate` を持ち、`docker compose run` は `--no-deps` が無いと依存先を起動する。`down -v` → `up -d postgres storage` → `run --rm issuehub issuehub backups restore` では、migrate が空の DB に表を作り、復元は「DB に issuehub の表が無い」の確かめで止まる。検証 1d の 5・11・14 行目が通らない。Garage の初期化をどこで行うかも無い | 復元の手順と 1d を `run --rm --no-deps` にし、storage の初期化の置き場を書く |
| [BLOCKER] B2 | 529・546・556〜562・814 | ai_edu の branch protection は JSON を merge した後に `apply.sh` で当てる（`.gitea/branch-protection/README.md`）。切り替えの 4 にも戻し方にも当てる段が無い。切り替えの後に `outputs/` を外した保護が当たった状態で戻すと、戻し方の 4 で棚の検証の保存（develop への直 push）が保護に弾かれる。誰も当てなければ、切り替えの後も `outputs/` の直 push の例外が残る | 切り替えの 4 と戻し方の後に `apply.sh` を流して GET で確かめる段を足し、3a と 1f に確かめる行を足す |
| [BLOCKER] B3 | 547・805・806・818 | 切り替えの 4 は「検証 1f の (A) の 3・4 行目」を流し直すが、その前提の書き出し（(A) の 2 行目）と `ai-edu-rb`（1f の最後で drop 済み）がその時点で無く、どの sha で取り込み・clone をどこにするかも無い | 流し直しの手順（`$S`・`$P7`・`$RB` の値・1f の前提と (A) の 1〜4 行目・終わったら drop）を書く |
| [NICE-TO-HAVE] N1 | 911 | 開発 PC（PowerShell 5.1）の行で `curl -s` を使っている。`curl` は `Invoke-WebRequest` の別名で `-s` がエラーになる | `curl.exe -s` にする |
| [NICE-TO-HAVE] N2 | 400・624・761 | manifest の最上位のキーの名前が決まっていない。1d の 7 行目は最上位の `generation` を除いて比べるので、世代を別の所に置くか書き出しの時刻を足すと落ちる。通常の書き出しのメモの置き場も無い | 最上位のキーと、書き出しの時刻を持たないことと、メモの置き場を書く |
| [NICE-TO-HAVE] N3 | 403〜408・509・766〜768 | 写しからの復元の 1〜5 に、記録の画像を storage に戻す段が無い（509 は戻せると書く）。画像を参照する記録への書き込みが、画像の参照の検査で 422 になる | 画像を storage に置く段を足す |
| [NICE-TO-HAVE] N4 | 512・765 | 「復元に失敗」の印の置き場が無い。`up -d issuehub` では migrate が先に走り、途中まで戻した DB で失敗して issuehub が起動せず、`logs issuehub` に「復元に失敗」が出ない | 印を `/backup` のファイルにし、migrate も見て止まる。1d の 11 行目を `logs migrate issuehub` にする |
| [NICE-TO-HAVE] N5 | 806 | 1f は 1a の `$S`（PR 6 の頃の develop）を取り込み、clone は新しい develop の上の `$RB` の issueflow で `check` を流す。その間に issueflow の規則が足されると、戻し方と関係の無い理由で赤くなる | 1f の `$S` を PR 7 が分かれた develop の commit にする |
| [NICE-TO-HAVE] N6 | 534・556〜560 | 戻すためのブランチは切り替えの 4 の版の上に積んだままで、切り替えの後に issuehub を前提にした変更が develop に入ると、戻す PR が衝突するか、戻した後の develop に issuehub を呼ぶ規約やスクリプトが残る | 戻し方の 3 の前に、develop の先頭に積み直し、issuehub 依存の変更を一覧にして戻すかを決める段を足す |

## 確かめたこと

- 読んだもの: Plan の記録の持ち方・世代・取り込みと書き出し・写しからの復元・Review の対象版・コマンド・バックアップと復元・ai_edu の切り替え・PR 2〜PR 7・検証 1a〜1g・2a・3a・3b、R-new13・R-new15 の `## 対応`、PR 2 のコード（`internal/store/{export,import,store,read}.go`・`internal/api/api.go`・`migrations/0001_records.sql`・`cmd/issuehub/projects.go`）、ai_edu `243759e4` の `outputs/` の記録でないファイル・`gitea-store.mjs`・`.gitea/branch-protection/README.md`
- 食い違いが無かったもの: manifest の設定と PR 2 の `Manifest.project`・`projects` の列・取り込みの設定、`--legacy` は manifest を書かない、`parity` は manifest を使わない、1d の 13 行目の改訂と上限と `code`、1a の件数の正規表現、戻し方の 3 のファイルの一覧、API の `charset=utf-8`
- 確かめていないもの: compose の実際のファイル（PR 6 でできる）

NEEDS WORK

## 対応

取り込む側（Claude Code）の対応。すべて反映した（見送りなし）。

- B1: 復元の手順と検証 1d を `docker compose run --rm --no-deps` にし、理由を書いた。Garage の layout・バケット・鍵は `issuehub serve` と `backups restore` が始めに admin API で用意する（初期化の別のサービスは置かない）
- B2: 切り替えの 4 のマージの後に `.gitea/branch-protection/apply.sh` を流して GET で確かめる段、戻し方の 4 にマージの後の `apply.sh` と GET の確かめを足した。検証 3a の 3 行目に保護の GET を、1f の「戻す変更を当てる」に `develop.json` の `outputs/` の 2 つの確かめを足した
- B3: 切り替えの 4 の流し直しを、`$S`（切替元）・`$P7`（取り込んだ後の PR 7）・`$RB`（積み直した先頭）で 1f の前提と (A) の 1〜4 行目を流し、終わったら `ai-edu-rb` を drop する、と書いた
- N1: `curl.exe -s` に直した
- N2: PR 6 に manifest の最上位のキー（`project`・`settings`・`generation`・`version`・`nextNumbers`・`records`・`revisions`・`notes`・`attachments`・`files`）と、書き出しの時刻を持たないこと、通常の書き出しもメモを `notes/` に置くことを書いた
- N3: 写しからの復元の 4 に、記録の画像を storage に置く段（キーは SHA-256、manifest の `files` と照らす）を足した
- N4: 復元は始める前に `/backup/restore-failed` を書き、終わったら消す。`migrate` とサーバはその印で止まる。1d の 11 行目を `logs migrate issuehub` にした
- N5: 1f の `$S` を PR 7 が分かれた develop の commit（`merge-base $P7 origin/develop`）にし、1a の「`$S` を控える」の行は使う所が無くなったので消した
- N6: 戻し方の 3 の始めに、戻すためのブランチを develop の先頭に積み直し、切り替えの後に入った issuehub 依存の変更を一覧にして戻すかをレビュアーと決める段を足した
