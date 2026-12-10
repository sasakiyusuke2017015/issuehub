# I-new-pre-migration-project-guidance: フローの無いまま起票があるプロジェクトと題名だけの Plan の案内が、issuehub に無い issueflow のコマンドを指す

| 項目 | 値 |
|---|---|
| 優先度 | P3 |
| 状態 | 未着手 |
| 作成日時 | 2026-12-10 12:34 JST |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 派生元 | R-new44-extract-issueflow-code-review | P-0001 の PR 3 の Claude Code のコードレビュー 37 の B79 の直しで、あわせて確かめた形 |

フローが 1 本も無く起票だけがあるプロジェクト（フローの無い記録を取り込んだもの。issueflow の `flows migrate` の前の形）では、issuehub の書き込みは issueflow の `assign` と同じく、フローを作らずに入れる（起票の口で作った起票もフローなしで入り、メモ・操作の口も通る）。
issueflow は「フローが 1 本も無い (issueflow flows migrate の前) ので、フローは作らずに番号だけを振る」と知らせるが、issuehub の応答は何も知らせない。

案内の文も issuehub の手順になっていない:

- `records line <project> <起票の ID>` は「どのフローにも入っていない（移行の前の記録なら issueflow flows migrate、仮の名前の起票なら issueflow assign がフローを作る）」と出す（[core/line.go](../../core/line.go)）。issuehub に `flows migrate` は無く、`assign` は書き込みの中で流れる
- `backlog list --by flow` は「フローが 1 本も無い (Plan の単位の一覧は --by flow を外す)」の 422
- 記録 0 件のプロジェクトに題名だけの Plan を送ると「どの起票の線にも乗っていない。起票 (outputs/issues/I-new-<slug>.md) を作り、## 系譜 に「回収 | I-new-<slug>」を書く」の 422。ファイルと仮の名前の手順で、issuehub では「起票を作り、その ID を 回収 に書いた本文を --from で送る（同じまとまりなら起票の key を指す語で書く）」になる

決めること: フローの無いプロジェクトへの書き込みを、issuehub では止めて案内するか、issueflow と同じく入れて応答で知らせるか。フローの無い記録を issuehub の中でフローへ移す手段（`flows migrate` に当たる口）を作るか。
案内の文は core の検査（issueflow と同じ文）にあるので、文を替えるなら issuehub が案内を差し替えるか、issueflow と同時に変える。
