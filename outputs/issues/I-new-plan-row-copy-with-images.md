# I-new-plan-row-copy-with-images: 画像の参照のある Plan でも、一式の判定を計画行に写す

| 項目 | 値 |
|---|---|
| 優先度 | P2 |
| 状態 | 未着手 |
| 作成日時 | 2026-12-09 01:20 JST |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 派生元 | R-new2-extract-issueflow-code-review | P-0001 の PR 3 のコードレビュー（Claude Code の 2 回目）の N11（NICE-TO-HAVE・見送り）。3 回目の N15 で中身を直した |

`records push` は一式の判定を計画行に写すとき、サーバの今の Plan の本文の計画行だけを書き換えた本文を、下書きの Review と同じ変更のまとまりで送る（[cmd/issuehub/files.go](../../cmd/issuehub/files.go) の `planRowChange`）。
書き込みの口は、送られた本文の `../shots/…` の参照（`core.ShotRefs` が拾うもの。どの節の地の文でも）ごとに画像の対応を求める。PR 4 の前は対応を付けられないので、画像の参照のある Plan の本文は送れない。
取り込みが検査するのは閉じていない Plan の `## 検証` の画像だけなので、`## 検証` の外に `../shots/…` を書いた Plan は PR 4 の前でも DB に入る。

PR 3 では、Plan の本文に画像の参照があれば計画行を変えずに判定だけを送り、案内を出す（判定は止めない）。
手で計画行を変える `issuehub records row`（操作の口）も、画像の参照を含む Plan の全文を同じ検査に通すので、PR 3 では 422 `invalid_image_ref` になる。
そのため PR 3 では、画像の参照のある Plan の計画行は一式からも手でも進められず、PR 4 で画像の対応を引き継げるようになるまで元の状態のまま残る（判定は Review に残る）。

残り（PR 4。P-new-issuehub-storage-search の画像の口）: 変えていない画像の参照に前の改訂の対応を引き継げるようになったら、画像の参照のある Plan にも計画行を写す（`planRowChange` の画像の参照での見送りを外す）。
PR 4 の試験で、画像の参照のある Plan について、一式からの判定の転記と、手での `records row` の行の更新の両方が通ることを確かめる。
