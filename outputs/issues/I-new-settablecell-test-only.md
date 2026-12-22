# I-new-settablecell-test-only: setTableCell が本番のコードから呼ばれず、照合の試験だけが使う

| 項目 | 値 |
|---|---|
| 優先度 | P3 |
| 状態 | 未着手 |
| 作成日時 | 2026-12-22 16:42 JST |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 派生元 | R-new38-extract-issueflow-code-review | Claude Code の途中のコードレビューの NICE-TO-HAVE N2 |

## 経緯

- 進捗表と論点の行の操作を、読む側と同じ節の最初の表で探す形（`writeRowCells`）にしたので、[core/table.go](../../core/table.go) の `setTableCell`（節全体で行を探す）を呼ぶ本番のコードが無くなった。呼ぶのは issueflow との照合の fixture（`core/fixture_test.go` の `setTableCell` の操作）と、台帳の試験の期待の組み立て（`core/ops_test.go`）だけ
- 本番のコードの誤りではない。節全体で探す関数が本番のコードに残っていると、次に表の行を書く所を足すときに、読む側と違う範囲で探す関数を選びうる

## 直し方の方向

- `setTableCell` を `_test.go` に移す。照合の対象として本番のコードに残すなら、試験だけが使う理由と、操作の口からは使わないことを説明に書く
