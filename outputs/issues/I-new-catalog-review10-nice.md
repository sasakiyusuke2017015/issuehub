# I-new-catalog-review10-nice: 道具の棚の Plan の細部 4 件（検証 1 の grant・検証 2 の例・matcher の無い登録の組・検証 4 の欠けの言い方）を検証 1 と PR 3 の前に決める

| 項目 | 値 |
|---|---|
| 優先度 | P2 |
| 状態 | 未着手 |
| 作成日時 | 2026-12-21 17:00 JST |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 派生元 | P-new-agent-catalog | Claude Code の計画レビュー（R-new10-agent-catalog-plan-review・APPROVE）の NICE-TO-HAVE 4 件。APPROVE の後に本文を変えると計画レビューを取り直すので、本文を直さずに起票した |

P-new-agent-catalog の次の 4 件を、その行の PR か検証に着手する前に決めて Plan に書く（Plan を直したら計画レビューを取り直す）。I-new-catalog-review4-nice・I-new-catalog-review6-nice と同じ扱い。

1. **検証 1 の grant**（検証 1）: 検証 1 は `--for <自分>` の token と `--as <自分>` の管理のコマンドを使うが、その前に `tools` へ自分を `users grant` する手順が無い。grant されていない人の `--for` の token は作れず、`--as` も止まる。検証 1 の前置きに、`tools` を作った直後に `users grant <forge>:<自分> tools` を流すと書く（検証 2〜4 もこれを使う）
2. **検証 2 の 5 行目の例**（検証 2）: `update-docs` は本文で `.env.example` を読み、`$IH` 21516d5f には `.env.example` が無い。検証 1 の 3 行目の決まり（道具でないファイルは `file`）のとおりに書くと、検証 2 の 1 行目で欠けに出て外れる。例を `learn` だけにするか、`update-docs` に「`.env.example` を `file` で書けば外れる」と添える
3. **matcher の無い登録の組**（PR 3）: `$AI` 243759e43 の `settings.json` の `UserPromptSubmit` と `SessionEnd` の組は `matcher` のキーを持たない。「設定への登録」に、matcher の無い組を `## 登録` の表でどう持つか（空の欄か印か）と、書き出しでは `matcher` のキーを持たない組と同じ組とみなし、組を作るときもキーを書かないことを書く。`""` と区別しないと、検証 4 の「`settings.json` は引き取られて変わらない」が崩れる。PR 3 の自動テストに、matcher の無い組への引き取りと追加を足す
4. **検証 4 の欠けの言い方**（検証 4）: 期待の「依存の欠けで止まったら、`$AI7` 自身の欠けなので」は、手順 3・4 で外した道具への `tool` の依存でも欠けが出る。「`$AI7` 自身の欠けか、手順 3・4 で外した道具への依存なので」とする（扱いと期待は変わらない）
