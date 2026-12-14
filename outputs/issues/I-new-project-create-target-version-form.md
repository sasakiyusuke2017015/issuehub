# I-new-project-create-target-version-form: projects create で作ったプロジェクトで、Review の対象版の形を検査しない

| 項目 | 値 |
|---|---|
| 優先度 | P3 |
| 状態 | 未着手 |
| 作成日時 | 2026-12-14 21:47 JST |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 派生元 | — | 2026-12-14 の全体のレビュー（main c934d716 を 5 つの観点で Claude Code が読んだ）。観点: Plan との食い違い |

## 経緯

- P-0001 の 490 行は、コードレビューの `対象版` の形（40 桁の sha）を検査すると書いている
- `projects create` は reviewTargetSince に既定値を入れない。reviewTargetSince が空だと、対象版の検査は何もしない。書き込みの側も、改訂の形でない対象版はそのまま通す
- 場所（行は main c934d716）:
  - [internal/store/store.go](../../internal/store/store.go) の 136〜147 行（`withDefaults`。reviewTargetSince を埋めない）と 164〜166 行（そのまま入れる）
  - [core/review.go](../../core/review.go) の 259〜262 行（since が空なら検査しない）
  - [internal/store/write.go](../../internal/store/write.go) の 1141〜1143 行（改訂の形でなければ何もせず返す）

## 直し方の方向

- create でも対象版の形を検査するように既定値を入れるか、検査しないことを Plan に書くかを決める

## 確からしさ

- 読み手が読んだ。写しの行も読み手の報告と同じ

## いつ

切り替え（P-0002）の後でよい。
