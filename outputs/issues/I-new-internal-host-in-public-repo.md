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

## 決定

問い: 公開のままにするか、履歴をどうするか。2026-12-14 に人が決めた（D30）。

- いまの版の 2 か所（[.claude/commands/issue-code-review.md](../../.claude/commands/issue-code-review.md) の 39 行と [outputs/plans/P-0002-issuehub-cutover.md](../plans/P-0002-issuehub-cutover.md) の 174 行）は、置き換えの表記（例 `<Gitea の URL>`）に直す
- git の履歴は書き換えない。社内からしか届かないアドレスで、公開済みの履歴を強制で書き換えるほうが害が大きい
- アカウント名と `defaultOwner` は今回は変えない（決めていない。連絡先ではない）
- 着手は PR 3b のマージの後。`.claude/` を変えるので PR で出し、別の製品の APPROVE が要る

## 確からしさ

- 読み手が読んだ。写しの行もまとめと同じ（値は起票に写さない）

## いつ

切り替え（P-0002）の前に直す。
