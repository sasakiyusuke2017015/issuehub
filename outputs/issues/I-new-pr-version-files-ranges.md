# I-new-pr-version-files-ranges: pr_files と取り終えた期間が増えても prVersion が進まない

| 項目 | 値 |
|---|---|
| 優先度 | P2 |
| 状態 | 未着手 |
| 作成日時 | 2026-12-15 00:20 JST |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 派生元 | — | 2026-12-14 の PR 3b の差分の読み直し（Claude Code の読み手 4 人） |

## 経緯

- [internal/store/prs.go](../../internal/store/prs.go) の `savePRsTx` は、PR の状態（行・状態・マージの時刻・head の sha）が変わったときだけ `pr_version` を 1 進める。マージ済みの PR の変えたファイル（`pr_files`）と取り終えた期間（`pr_file_ranges`）が増えても進めない
- 疑いの候補（`suspects`）は `pr_files` と期間から作るので、`prVersion` を見て読み直す画面は、ファイルが増えても候補を読み直さない

## 決めること

- 画面（P-0001 の PR 5）が疑いの候補を `prVersion` で読み直すかを決める。読み直すなら、`pr_files` か期間が増えたときも `pr_version` を進める

## いつ

画面（PR 5）を作る前。
