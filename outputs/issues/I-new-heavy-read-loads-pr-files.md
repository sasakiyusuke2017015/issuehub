# I-new-heavy-read-loads-pr-files: 重い読みのたびに、プロジェクトの pr_files を全部読む

| 項目 | 値 |
|---|---|
| 優先度 | P3 |
| 状態 | 未着手 |
| 作成日時 | 2026-12-15 00:20 JST |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 派生元 | — | 2026-12-14 の PR 3b の差分の読み直し（Claude Code の読み手 4 人） |

## 経緯

- [internal/store/read.go](../../internal/store/read.go) の `loadCurrent` は、記録を読むたびに `loadPRView` で `pr_states`・`pr_files`・期間を全部読む。`pr_files` を使うのは棚卸し（audit）と backlog の疑いの候補だけで、ほかの重い読み（line・turn など）では使わない
- ai_edu の規模で `pr_files` は約 19,000 行の見積もり

## 直し方の方向

- `pr_files` と期間は audit と backlog のときだけ読む

## いつ

切り替え（P-0002）の後でよい。
