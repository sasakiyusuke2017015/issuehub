# Review: 課題の記録を issuehub の DB だけで持つ Plan（計画レビュー・Claude Code の途中のレビュー 5 回目）

| 項目 | 値 |
|---|---|
| レビュー ID | extract-issueflow-claude-review-v40-2-a1ed0fca |
| 作成日時 | 2026-12-08 17:40 JST |
| レビュアー | Claude Code（code-reviewer。同じ製品の途中のレビューで、最後の APPROVE に数えない） |
| レビュー種別 | 計画 |
| ブランチ | `feature/extract-issueflow-pr3` |
| 対象版 | a1ed0fca6036042ee61eef57d75f65decb3423d9 |
| 関連 PR | TBD |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0001 | Claude Code の途中のレビュー 4 回目（R-new13）の指摘を直した版 |

## 依頼

1. 直した所（manifest のプロジェクトの設定・`restore-snapshot`・`pr_files` の列・期間の終わり）が、書き出し（`--legacy` を含む）・parity・`backups restore`・PR 2 の Manifest・検証 1d・PR 6 と矛盾しないか
2. ai_edu の切り替え（1〜6・戻し方・検証 1f・1g・3a・3b）を上から順に流したとき、前の行が作った状態と次の行の期待が合うか（プロジェクトの ID・token・世代・凍結・forge・基準ブランチ）

失敗の筋書きが書けるものだけを指摘にする。

## 判定

| 項目 | 判定 | スコープ / 意味 |
|---|---|---|
| 最終判定 | NEEDS WORK | BLOCKER 1 件 |
| Plan 判定 | NEEDS WORK | PR 7 のフック・スクリプト・コマンドがどのプロジェクトを使うかが決まっていない |
| 実装判定 | N/A | 計画レビューのため |
| 記録整理 | OK | R-new13 の対応は判断ログのとおりに反映されている |

## 指摘事項

| 重大度 | Plan 内位置 | 指摘 | 推奨修正 |
|---|---|---|---|
| [BLOCKER] B1 | 410・521〜526・835・839〜846・901・909・916 | `issuehub` のコマンドはプロジェクトを引数で取るが、PR 7 で書き換える `/ask-codex pr`・`session:handover`・セッションの開始の写し・`review-queue` がプロジェクトをどこから得るかが無い。`ai-edu` 固定で作ると、開発 PC（`ai-edu-copy` だけ）の検証 1g で P-0440 が 404 になり Review も下書きも出ない。`ai-edu-copy` に向けると、切り替えの後の 3a の写しと 3b が通らない | 環境変数 `ISSUEHUB_PROJECT`（未設定なら止まる）をフック・スクリプト・コマンドの手順が読むと書き、1g の前提に `ai-edu-copy`、3a・3b と切り替えの 6 の配り方に `ai-edu` を足す。`docs/` の 1 ページにも入れる |
| [NICE-TO-HAVE] N1 | 398・400 | `restore-snapshot` に、同じ ID のプロジェクトが既にあるとき（空でも）の扱いが無い。先に `projects create`（`--base-branch` を省くと `main`）を流した後、既存の行の設定を残す実装だと基準ブランチが `main` のままになる。作る設定の一覧に「名前」が無い | 既にあれば止まる、と書く。設定の一覧に名前を足し、PR 6 に既存の空のプロジェクトへの試験を足す |
| [NICE-TO-HAVE] N2 | 587・591・622 | PR 2 の `Manifest` は `project`・`version`・`nextNumbers`・`records`・`files` だけで、プロジェクトの設定・世代・依頼中の印・`revisions/`・メモを足す PR が書かれていない | PR 6 の作業に manifest を広げることを書き、`project` キーの形も決める |
| [NICE-TO-HAVE] N3 | 466〜471 | 「`pr_states` は行が指す PR だけを持つ」と、webhook はどの PR でも読み直して `pr_states` を直すことが食い違う。行より先にマージの webhook が届くと、前者に合わせた実装では反映が次の定期の照会まで遅れる | どちらかに揃える（webhook で受けた PR は書いてよい、など） |
| [NICE-TO-HAVE] N4 | 467・527・543〜547 | `ai-edu` の webhook の秘密の変数名・stg の `.env` に入れて起動し直す段・Gitea に登録する段が切り替えの順に無い。3b の 3 行目は定期の照会で通るので、webhook が効いていないことに気づけない | 変数名の決まりを書き、切り替えの 3 の後に秘密の投入と登録を足す。3a に webhook の配信が 200 の行を足す |
| [NICE-TO-HAVE] N5 | 532・545・554〜558・800 | 戻すためのブランチは 1 の時点の PR 7 の先頭から切るが、4 で PR 7 に develop を取り込む。1 と 4 の間に develop が PR 7 の触るファイルを変えると、戻す commit がその直しを含まない | 4 のマージの前に戻すためのブランチを積み直し、取り込みで直したファイルにも戻す commit を足して、1f の予行の一部を流し直す |

## 確かめたこと

- 書き出しと写しからの復元: PR 2 の `internal/store/export.go`（`Manifest`・`--legacy` は manifest を出さない）と `migrations/0001_records.sql` の `projects` の列を照らした。manifest に足す設定は列と一対一で、`--legacy` と検証 1a・1f の比べ方は manifest を見ないので影響しない
- 検証 1d: 7 行目（`generation` だけを除く比べ方）・11 行目（`--base-branch main`）・13 行目の後に `$W` と `$C` が残ること
- `pr_files` と期間の終わり: 検証 1e の 13・14 行目と PR 3b の試験で候補の期待が一意に決まる。`drop` と PR 3b の migration も合う
- 切り替えの順と戻し方: 取り込みが ai_edu の `issueflow.config.json`（`baseBranch: develop`）を入れること、3 の grant と token が 3a・3b に繋がること、戻し方の freeze → `--legacy` → 記録でないファイルを足す流れが 1f と同じであること

NEEDS WORK

## 対応

取り込む側（Claude Code）の対応。すべて反映した（見送りなし）。

- B1: ai_edu の PR 7 のフック・スクリプト・コマンドの手順は、プロジェクトを環境変数 `ISSUEHUB_PROJECT` から読む（未設定なら止まる）と「コマンドとエージェントの使い方」に書いた。`docs/` の 1 ページ・検証 1g の前提（`ai-edu-copy`）・検証 3a と 3b の前提と切り替えの 6 の配り方（`ai-edu`）に足した
- N1: `restore-snapshot` は同じ ID のプロジェクトが既にあれば（空でも）何も入れずに止まると書き、作る設定に名前を足した。PR 6 の自動テストに足した
- N2: PR 6 の作業に、PR 2 の manifest へプロジェクトの設定・世代・依頼中の印・`revisions/` の一覧・メモと添付を足すこと（`project` は ID の文字列のまま、設定は別のキー）を書いた
- N3: `pr_states` は行が指す PR と webhook で受けた PR を持つ、に揃えた（一覧で取った PR は書かない）
- N4: 秘密の変数名を `ISSUEHUB_WEBHOOK_SECRET_<ID の英字を大文字に、`-` を `_` に>` と書き、切り替えの 3 に stg の `.env` への投入・起動し直し・Gitea への登録を足した。検証 3a の 3 行目に、PR 7 のマージの配信が `200` であることを足した
- N5: 切り替えの 4 で、マージの前に戻すためのブランチを取り込んだ版の上に積み直し、取り込みで直したファイルにも戻す commit を足して、検証 1f の (A) の 3・4 行目を流し直すと書いた
