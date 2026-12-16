# I-new-ledger-header-row-read: 検証台帳の読みが、別の表の見出しの行の V-NNN も台帳の行として数える

| 項目 | 値 |
|---|---|
| 優先度 | P3 |
| 状態 | 未着手 |
| 作成日時 | 2026-12-16 08:06 JST |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 派生元 | R-new8-extract-issueflow-code-review | Codex のコードレビュー 3 回目の BLOCKER を、行の操作の経路だけで直したときに残した読みの側 |
| 派生元 | R-new9-extract-issueflow-code-review | Claude Code の途中のコードレビュー 6 回目の NICE-TO-HAVE 2 件（字下げした表の見出しの行・行の操作の試験の不足）。どちらも Codex 4 回目（R-new10-extract-issueflow-code-review）の対応で行の操作の側を直した |

## 経緯

- 行の操作（row・skip・due）は、[core/ops.go](../../core/ops.go) の `ledgerRow` で表のデータの行だけを台帳の行にする。GFM の表の見出しの行として読める行（`tableHeaders`。字下げした表・外側の縦棒を省いた区切りの行・整列のコロン・1 個のハイフンの区切りの行も含む）は、`V-NNN` の形でも 404 にする
- 読む側の [core/plan.go](../../core/plan.go) の `parseLedger` は、見出しの行とデータの行を区別せずに `V-NNN` で始まる行を数える。別の表の見出しが `| V-998 | … |` の台帳では、導出・棚・`check` がその見出しを台帳の行として読み、行の操作は 404 を返す
- 手順の昇格（`promoteLedgerSteps`）が書くときに使う `setTableCell` も見出しの行を区別しない
- 読む側を変えると導出・render・parity（ai_edu の実データとの一致）の結果が変わりうるので、行の操作の直しでは変えていない。フェンスの中の行の食い違い（I-0111）と同じ仲間

## 直し方の方向

- `parseLedger` と手順の昇格の書き換えでも、表の見出しの行を台帳の行にしない（`ledgerRow` の `tableHeaders` と同じ見分け方にそろえる）。移植元の issueflow と結果が変わるので、parity の扱いと合わせて決める
