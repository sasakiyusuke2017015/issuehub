# I-0092: P-0001 の本文と表の、コードと食い違う書き方を直す（書き出しの API の担当・OpenAPI・題名だけの plans new）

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

全体のレビューで、Plan の文がコードや Plan のほかの所と食い違う点が 3 つ挙がった。行は main c934d716。

- D5: 書き出しの API の担当
  - P-0001 の 530 行と P-0004 の 24 行は、書き出しの API（tar.gz と manifest.json）を P-0004（PR 6）に移したと書く。P-0001 の 642 行は PR 2 が作ると書く。コードには既にある（[internal/api/api.go](../../internal/api/api.go) の 67 行・395 行）
  - manifest（[internal/store/export.go](../../internal/store/export.go) の 18〜35 行）に、P-0001 の 370 行が求める世代（generation）と、573 行が求める依頼中の印が無い
- D6: P-0001 の 483 行は OpenAPI の文書から型や検査を作ると書くが、判断ログの 2026-12-08（PR 2 の API の定義）は手で書いて埋め込むと決めている。コードは手書きを埋め込む（[internal/api/api.go](../../internal/api/api.go) の 23 行）
- D7: P-0001 の 542 行のコマンドの表は、題名だけで `plans new` ができる書き方。651 行とコマンドの案内（[cmd/issuehub/main.go](../../cmd/issuehub/main.go) の 42〜43 行）は、題名だけの Plan はどのフローにも入らないので 422 とする。I-0039（題名だけの Plan の案内が issuehub に無いコマンドを指す）と一部重なる
- 2026-12-28 に足した分（P-0005 の計画レビュー R-new2-agent-catalog-plan-review の N3 から）: P-0001 の「書き込み」（522 行）は、変更のまとまりを「記録の作成・更新・削除と、メッセージ 1 行」と書く。コードは UTF-8 と NUL だけを見て、複数行の `message` も受ける（[internal/store/write.go](../../internal/store/write.go) の `write`）

## 直し方の方向

- どれも、今のコードと決めた担当に合わせて Plan の文を直す（D5 の manifest の欄は、要るなら実装の起票に分ける）

## 確からしさ

- 読み手が読んだ。写しの行も読み手の報告と同じ

## いつ

切り替え（P-0002）の後でよい。
