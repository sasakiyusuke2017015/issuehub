# I-new-export-legacy-notes-dir: export --legacy がメモを notes/ に分けず、outputs/ の直下に書く

| 項目 | 値 |
|---|---|
| 優先度 | P1 |
| 状態 | 未着手 |
| 作成日時 | 2026-12-14 21:47 JST |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 派生元 | — | 2026-12-14 の全体のレビュー（main c934d716 を 5 つの観点で Claude Code が読んだ）。観点: Plan との食い違い |

## 経緯

- P-0001 の 529 行は、`--legacy` が記録を `<ディレクトリ>/outputs/` に、メモを別の `<ディレクトリ>/notes/` に書き出すと決めている（メモはリポジトリに入れない）
- コードは記録とメモを区別せず、すべて `OutputsName` の下に置く。メモが outputs/ の直下に出る
- 場所（行は main c934d716）: [internal/store/export.go](../../internal/store/export.go) の 65〜70 行
- `--legacy` は切り替えを戻すときの形なので、戻したリポジトリにメモが入る

## 直し方の方向

- legacy の書き出しでは、メモを notes/ に分ける（Plan のとおり）

## 確からしさ

- 読み手が読んだ。写しの行もまとめと同じ
- 未確認: outputs/ の直下に出たメモで、旧 issueflow の check が止まるか

## いつ

切り替え（P-0002）の前に直す。
