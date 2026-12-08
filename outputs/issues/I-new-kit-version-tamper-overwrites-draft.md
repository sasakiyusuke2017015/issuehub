# I-new-kit-version-tamper-overwrites-draft: 一式の版を、レビュアーの書けない所から決める

| 項目 | 値 |
|---|---|
| 優先度 | P3 |
| 状態 | 未着手 |
| 作成日時 | 2026-12-09 05:30 JST |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 派生元 | R-new9-extract-issueflow-code-review | P-0001 の PR 3 の Claude Code のコードレビュー 06 の N26 |

一式（`reviews kit`）からの `records push`（[cmd/issuehub/files.go](../../cmd/issuehub/files.go) の `checkKitState`）は、控えの全記録の版が `kit.json` の版と同じことを確かめる。
`kit.json` はレビュアーが書ける所にあるので、`kit.json` の版と全記録の版を一緒に上げる書き換えは通る。

- 送れるのは `--draft` に渡した下書きの Review だけで、判定の無い Review であることはサーバで確かめるので、別の Review・Plan には書けない
- 残るのは、一式を取った後に下書きへ入った判定の無い変更（依頼文の直しなど）を、`base` を上げて競合なしに上書きすること

直すなら、一式の版を起動する側が決める（例: `reviews kit` が出す push のコマンドに `--base <版>` も入れ、push は `kit.json` の版でなくその値を `base` にする）。
