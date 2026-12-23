# I-new-catalog-pr1b-review-nice: 道具の棚の PR 1b のコードレビューの細部 6 件（0005 をデータのある DB に当てる試験・値の変わらない操作の改訂・試験の足し・Gitea の組織名・コメント）を直すかを決める

| 項目 | 値 |
|---|---|
| 優先度 | P2 |
| 状態 | 未着手 |
| 作成日時 | 2026-12-23 23:10 JST |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 派生元 | P-0005 | Claude Code のコードレビュー（R-new-agent-catalog-pr1b-code-review・APPROVE）の NICE-TO-HAVE N1〜N6。対象版を動かさずに Codex のコードレビューへ進むため、取り込まずに起票した |

Codex のコードレビューの結果と一緒に、PR 1b のマージの前に取り込むか、PR 2 に送るかを決める。2 と 5 のほかは、試験とコメントだけの直し。

1. **0005 をデータのある DB に当てる試験**（N1）: 0004 まで当たっていて token・版・`user_grants` の行がある DB に `0005_principals.sql` を当てる試験が無い。レビューの使い捨ての試験では壊れなかったが、後で既定値や NOT NULL を足し間違えても落ちない。`internal/store/catalog_test.go` の `TestCatalogMigrationOnExistingTools` の形で、行を置いてから当てる試験を足す
2. **値の変わらない操作の改訂**（N2）: 今と同じ値への `tool-state`・`tool-scope`・`kit-pin`・`kit-value` も新しい改訂になる。素の token で `採用` の道具に `tool-state 採用` を送ると通り、改訂と版の遅れが 1 つ進む（中身は変わらないので、人の門は破れない）。今のままにするか、422 で断るか、改訂を足さずに返すかを決める。決めたら P-0005 に書く（人の判断が要る）
3. **門の試験の組**（N3）: token の `tool-delete` が 403 になる試験は `採用` だけで、`廃止` と `共通` が無い。`--as` の `tools delete` が通るコマンドの試験も無い（store の試験はある）。足りない組を足す
4. **410 の `code`**（N4）: 本文が失われた改訂の `/pins?at=` の試験は 410 だけを見る。`revision_unavailable` も見る
5. **Gitea の組織名**（N5）: 人の利用者かの確かめは、応答に `type` のある GitHub でだけ効く。Gitea が組織も利用者の口で返すなら、`users grant gitea:<組織名>` が通る（打てるのはコンテナに入れる人だけで、組織はログインしない）。Gitea の実物で 1 回確かめ、通るなら組織の口で断るか README に書く
6. **コメントの「PR 1b」**（N6）: `internal/store/catalog_ops_test.go` と `internal/store/principal_test.go` のコメントに PR の行 ID が残る。「（P-0005）」だけにする
