# I-new-control-chars-and-newlines: 題名・token の名前の制御文字を断らず、step と confirm の備考で改行の扱いが違う

| 項目 | 値 |
|---|---|
| 優先度 | P3 |
| 状態 | 未着手 |
| 作成日時 | 2026-12-14 21:47 JST |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 派生元 | — | 2026-12-14 の全体のレビュー（main c934d716 を 5 つの観点で Claude Code が読んだ）。観点: 入力の扱い |

## 経緯

どちらも表や 1 行の書式に入る文字列で、扱いがそろっていない。場所の行は main c934d716。

- C7: 記録の題名と token の名前に、制御文字を入れられる
  - [internal/store/store.go](../../internal/store/store.go) の 106〜115 行（`twoPart`）。UTF-8・NUL・空白は弾くが、制御文字は見ない
  - [core/ops.go](../../core/ops.go) の 291 行（confirm の記録）。担当をそのまま記録に入れる。206 行（`SetStep`）は担当を `unsafeLineValue` で見るので、扱いが違う
  - [cmd/issuehub/client.go](../../cmd/issuehub/client.go) の 90 行・159 行（一覧の出力）と 122 行（records get）。題名・メッセージ・本文をそのまま端末に出す
- C8: 備考の改行の扱いが違う
  - [core/ops.go](../../core/ops.go) の 189 行: step の備考は改行を空白に潰す
  - [core/ops.go](../../core/ops.go) の 287 行: confirm の備考は `cellValue` で改行を 422 にする

## 直し方の方向

- 1 行に入る文字列の検査を 1 つの関数にまとめ、題名・token の名前・担当・備考で同じに使う（制御文字を断る・改行を同じに扱う）
- 端末に出すときは制御文字を出さない

## 確からしさ

- 読み手が読んだ。写しの行も読み手の報告と同じ

## いつ

切り替え（P-0002）の後でよい。
