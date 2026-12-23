# I-0206: 道具の棚の Plan の細部 2 件（tool-delete を base_required の除外の列挙に足す・tools_project_only を記録を引く前に判定する）を PR 1b の前に決める

| 項目 | 値 |
|---|---|
| 優先度 | P2 |
| 状態 | 未着手 |
| 作成日時 | 2026-12-23 10:15 JST |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 派生元 | P-0005 | Claude Code の計画レビュー（R-0321・APPROVE）の NICE-TO-HAVE N1・N2。APPROVE の後に本文を変えると計画レビューを取り直すので、本文を直さずに起票した |

P-0005 の次の 2 件を、PR 1b に着手する前に決めて Plan に書く（Plan を直したら計画レビューを取り直す）。

1. **`tool-delete` の列挙**（PR 1b）: 「汎用の書く口も版と世代を必須にする」の、`base_required` を掛けない専用の操作の列挙に `tool-delete` が無い（操作の口の受け方の段落では掛からないと書いてある）。「人が読んだ版を照らす操作」の表の削除の行も、操作の口の名前でなく `tools delete` と書いている。列挙に `tool-delete` を足し、表の名前を揃える
2. **`tools_project_only` を判定する時点**（PR 1b）: 本文は `tools_project_only` を書き込みの検査の中で判定すると書くが、main の操作の口は検査の前に記録を引いて 404 `not_found` を返すので、PR 1b の試験（ほかのプロジェクトを渡した `tools state`・`tools delete` が 422）は 404 になる。操作の口 `tool-state`・`tool-scope`・`tool-delete` と `kit-*` では、記録を引く前にプロジェクトの ID で判定すると書く

## 対応

- 2026-12-23 実装者（Claude Code）: 1・2 とも Plan に書いた（D129 a）
  - 1: `base_required` を掛けない専用の操作の列挙に `tool-delete` を足し、「人が読んだ版を照らす操作」の表の削除の行を `tool-delete` にした
  - 2: 操作の口 `tool-state`・`tool-scope`・`tool-delete`・`kit-*` は、プロジェクトの ID が `tools` でなければ、P-0001 の書き込みの 1 の後・記録を引く前に 422（`tools_project_only`）で断ると書いた。PR 1b の試験を `tools scope` と `kits add|remove|pin|value` に広げた
- 2026-12-23 実装者（Claude Code）: 2 の試験は、`tools` の T-ID・K-ID・改訂と `tools` の世代を送る形に直した。判定を世代の照らしの後に置く実装は 409 `generation_mismatch` になって落ちる（R-new3-agent-catalog-plan-review の N2 (c)）
- 2026-12-23 実装者（Claude Code）: 1・2 を PR 1b で実装した。`tools_project_only` は権限を見た後・記録を引く前に、プロジェクトの ID だけで判定する。操作の口 7 つを `tools` の ID と世代で別のプロジェクトへ送る試験を `internal/store/catalog_ops_test.go`（`TestCatalogOpsOnlyInTools`）に置いた
