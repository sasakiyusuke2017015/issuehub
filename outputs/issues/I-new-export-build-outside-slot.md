# I-new-export-build-outside-slot: export の tar.gz の組み立てが重い読みの枠の外で走り、同時の export の数だけメモリと CPU を使う

| 項目 | 値 |
|---|---|
| 優先度 | P3 |
| 状態 | 未着手 |
| 作成日時 | 2026-12-10 02:31 JST |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 派生元 | R-new33-extract-issueflow-code-review | P-0001 の PR 3 の Claude Code のコードレビュー 26 の N70（NICE-TO-HAVE・見送り） |

export の口（[internal/store/export.go](../../internal/store/export.go) の `ExportTar`・[internal/api/api.go](../../internal/api/api.go) の `export`）は、重い読みの枠を取って本文を読み、枠を返してから tar.gz を組み立てる。
全部の本文・gzip の結果・応答の写しは枠の外で持つので、同時に流した export の数だけ組み立てが並ぶ（枠 2 で 12 本を流すと 12 本が同時に組み立てた）。
DB の接続は枠の中だけで使うので使い切らない。ai_edu の記録では 1 本が約 4 秒・tar.gz が約 11MB で、認証の要らない GET。

置き場を外に出す前（デプロイの Plan の前）に直す。直し方の案: tar.gz の組み立てまでを枠の中に入れる（`heavyRead` の compute で作る）。
試験は、枠より多い export を同時に流し、組み立ての同時の数が枠を超えないことを数える。
