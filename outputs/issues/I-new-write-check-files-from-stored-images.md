# I-new-write-check-files-from-stored-images: 書き込みの検査の Files を、保存済みの画像の対応から引く（PR 4）

| 項目 | 値 |
|---|---|
| 優先度 | P2 |
| 状態 | 未着手 |
| 作成日時 | 2026-12-09 02:56 JST |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 派生元 | R-new5-extract-issueflow-code-review | P-0001 の PR 3 のコードレビュー（Claude Code の 4 回目）の N18（NICE-TO-HAVE・見送り） |

書き込みの検査（[internal/store/write.go](../../internal/store/write.go) の `render`）は、変更を当てた全件を `Strict` で `core.Render` に渡し、`Files` にはこの変更の `images` の対応だけを入れる（`mappedFiles`）。
そのため、`## 検証` に画像を持つ別の Plan がプロジェクトにあると、その Plan の画像が `Files` に無く「ファイルが無い」で落ち、そのプロジェクトのすべての書き込みが 422 になる。

PR 3 では起きない: 書き込みは画像の参照のある本文を必ず 422 にし（画像の対応を保存する表が無い）、取り込みも画像の置き場にファイルがあれば止める。

直し方（PR 4。P-new-issuehub-storage-search の画像の口）: `Files` を、この変更の `images` の対応と、変えない記録の保存済みの画像の対応（今の改訂の名前ごとのキー）の和から引く。
PR 4 の試験で、`## 検証` に画像を持つ Plan のあるプロジェクトで、その Plan に触らない書き込みが通ることを確かめる。
