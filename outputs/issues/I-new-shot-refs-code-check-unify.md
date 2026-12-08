# I-new-shot-refs-code-check-unify: 画像の参照の判定を 1 つにそろえる（書き込みの images の照合と検証の画像の検査。PR 4）

| 項目 | 値 |
|---|---|
| 優先度 | P2 |
| 状態 | 未着手 |
| 作成日時 | 2026-12-09 08:17 JST |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 派生元 | R-new14-extract-issueflow-code-review | P-0001 の PR 3 のコードレビュー（Claude Code の 8 回目）の N35（NICE-TO-HAVE・見送り） |

画像の参照の判定が 2 つある。書き込みの `images` の照合（[core/write.go](../../core/write.go) の `ShotRefs`）は、行をまたぐインラインのコードの中の参照を除く。
`## 検証` の画像の検査（[core/assets.go](../../core/assets.go) の `withoutCode`。issueflow と同じ行ごとの判定）は、行をまたぐコードを除かない。
手順の続きの行の画像が行をまたぐコードに入ると、`ShotRefs` は参照なし、検査は参照ありと読み、reviews kit が「画像の参照なし」として送った書き込みが検査で 422 になりうる。

PR 3 では起きない: 書き込みは画像の参照のある本文を必ず 422 にする（画像の対応を保存する表が無い）。

直し方（PR 4。I-new-write-check-files-from-stored-images と同じ直しで）: 画像を受けるときに、書き込みの照合と検査が同じ判定を使うようにそろえる（どちらに寄せるかは、issueflow の検査と結果を同じに保つかで決める）。
PR 4 の試験で、行をまたぐコードの中の画像の参照を持つ本文を、照合と検査が同じに読むことを確かめる。
