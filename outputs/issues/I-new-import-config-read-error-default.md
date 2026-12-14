# I-new-import-config-read-error-default: 取り込みで issueflow.config.json の読み出しに失敗すると、既定値に倒れる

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

- commit の issueflow.config.json を `git cat-file` で読み、失敗したら既定値を使う。ファイルが無いときだけでなく、git の失敗でも既定値になる
- 既定値の置き場などで取り込むと、黙って違う設定のプロジェクトになる
- 場所（行は main c934d716）: [internal/parity/parity.go](../../internal/parity/parity.go) の 50〜54 行

## 直し方の方向

- 「ファイルが無い」と「読めなかった」を分け、読めなかったときは誤りを返す

## 確からしさ

- 読み手が読んだ。まとめは `parity.go:50-54` とだけ書いている。写しでは internal/store/parity.go にも同じ名前のファイルがあり、そちらの 50〜54 行は別の処理。指摘にあたるのは internal/parity/parity.go の 50〜54 行

## いつ

切り替え（P-0002）の後でよい。
