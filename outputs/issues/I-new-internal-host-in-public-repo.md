# I-new-internal-host-in-public-repo: 社内の Gitea のホスト名と、アカウント名・defaultOwner の本名が公開のリポジトリに出ている

| 項目 | 値 |
|---|---|
| 優先度 | P1 |
| 状態 | 未着手 |
| 作成日時 | 2026-12-14 21:47 JST |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 派生元 | — | 2026-12-14 の全体のレビュー（main c934d716 を 5 つの観点で Claude Code が読んだ）。観点: 認証と秘密 |

## 経緯

- 社内の Gitea のホスト名が、公開のリポジトリのファイルに書いてある。場所（行は main c934d716）: [.claude/commands/issue-code-review.md](../../.claude/commands/issue-code-review.md) の 39 行と [outputs/plans/P-0002-issuehub-cutover.md](../plans/P-0002-issuehub-cutover.md) の 174 行
- git の履歴にも残っているので、今のファイルから消しても履歴からは読める
- アカウント名と、`defaultOwner` の本名も公開になっている（`defaultOwner` は [issueflow.config.json](../../issueflow.config.json) の 4 行。アカウント名は [HANDOVER.md](../../HANDOVER.md) の 44 行と [P-0001](../plans/P-0001-extract-issueflow.md) の複数の行）。どちらも連絡先ではない
- この起票には値そのものを書かない

## 決めること

- 公開のままにするか（値を消すか、別の書き方にするか）を人が決める
- 履歴をどうするか（そのままにするか、書き換えるか）を人が決める

## 確からしさ

- 読み手が読んだ。写しの行もまとめと同じ（値は起票に写さない）

## いつ

切り替え（P-0002）の前に直す。
