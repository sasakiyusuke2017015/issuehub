# I-new-catalog-pr1b-review-nice: 道具の棚の PR 1b のコードレビューの細部 10 件（0005 をデータのある DB に当てる試験・値の変わらない操作の改訂・試験の足し・Gitea の組織名・コメント・ヘッダ表の見出しの検査）を直すかを決める

| 項目 | 値 |
|---|---|
| 優先度 | P2 |
| 状態 | 未着手 |
| 作成日時 | 2026-12-23 23:10 JST |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 派生元 | P-0005 | Claude Code のコードレビュー（R-new-agent-catalog-pr1b-code-review・APPROVE）の NICE-TO-HAVE N1〜N6。対象版を動かさずに Codex のコードレビューへ進むため、取り込まずに起票した。7・8 は、同じ PR の 3 回目のコードレビュー（R-new4-agent-catalog-pr1b-code-review・APPROVE）の N1・N2。9 は、6 回目（R-new9-agent-catalog-pr1b-code-review・APPROVE）の N1。10 は、8 回目（R-new12-agent-catalog-pr1b-code-review・APPROVE）の N1 |

Codex のコードレビューの結果と一緒に、PR 1b のマージの前に取り込むか、PR 2 に送るかを決める。2・5・8 のほかは、試験とコメントだけの直し。7 と 8 は、Codex のコードレビューでコードを直すことになれば一緒に入れ、直さなければ PR 2 の着手の前までに決める。

1. **0005 をデータのある DB に当てる試験**（N1）: 0004 まで当たっていて token・版・`user_grants` の行がある DB に `0005_principals.sql` を当てる試験が無い。レビューの使い捨ての試験では壊れなかったが、後で既定値や NOT NULL を足し間違えても落ちない。`internal/store/catalog_test.go` の `TestCatalogMigrationOnExistingTools` の形で、行を置いてから当てる試験を足す
2. **値の変わらない操作の改訂**（N2）: 今と同じ値への `tool-state`・`tool-scope`・`kit-pin`・`kit-value` も新しい改訂になる。素の token で `採用` の道具に `tool-state 採用` を送ると通り、改訂と版の遅れが 1 つ進む（中身は変わらないので、人の門は破れない）。今のままにするか、422 で断るか、改訂を足さずに返すかを決める。決めたら P-0005 に書く（人の判断が要る）
3. **門の試験の組**（N3）: token の `tool-delete` が 403 になる試験は `採用` だけで、`廃止` と `共通` が無い。`--as` の `tools delete` が通るコマンドの試験も無い（store の試験はある）。足りない組を足す
4. **410 の `code`**（N4）: 本文が失われた改訂の `/pins?at=` の試験は 410 だけを見る。`revision_unavailable` も見る
5. **Gitea の組織名**（N5）: 人の利用者かの確かめは、応答に `type` のある GitHub でだけ効く。Gitea が組織も利用者の口で返すなら、`users grant gitea:<組織名>` が通る（打てるのはコンテナに入れる人だけで、組織はログインしない）。Gitea の実物で 1 回確かめ、通るなら組織の口で断るか README に書く
6. **コメントの「PR 1b」**（N6）: `internal/store/catalog_ops_test.go` と `internal/store/principal_test.go` のコメントに PR の行 ID が残る。「（P-0005）」だけにする
7. **構成の `?at=0` の試験**（R-new4 の N1）: P-0005 は、読めない `?at=`（空・`0`・`x`）を構成の `/pins` でも 400 とする。今のコードは `0` も 400 を返すが、`TestPins`（`internal/api/catalog_pins_test.go`）の表で構成にあるのは空と `x` だけ。表に `{core.CatalogProject, kit, "?at=0", 400}` を 1 行足す
8. **ヘッダ表の見出しの行が `状態` で始まる道具**（R-new4 の N2）: 検査を通って作れるが、`tools new --as` で `採用` として作ると、その後に状態を変えられない（`tool-state` は 422、見出しを直す更新は token で 403・人でも 409 `use_proposal`）。抜けるには、構成から外して `tools delete --as` で消し、作り直す。値を取り違えずに断るのでデータは壊れず、わざと崩した文書でだけ起きる。道具と構成の検査（`core/catalog.go` の `readCatalogDoc`）で見出しの行が `項目`・`値` であることを見て、違えば 422 で断る。先に、今ある文書に違う見出しが無いことを確かめる
9. **余りのセルの中の空白の試験**（R-new9 の N1）: `採用` の道具の `状態` と `範囲` の行の、余りのセルの中の空白を変える更新（`甲 乙` を `甲  乙` にする）は、今の実装では人の門で止まるが、それを見る試験が無い。セルの中の空白を落として比べるように壊しても、core の試験は通る。`TestCatalogAdoptedFieldRows`（`core/catalog_test.go`）の断る側の表に 1 行足す
10. **断りの文の試験**（R-new12 の N1）: 構成の操作が、フェンスと関係のない理由（書いた行を読み戻せない）で断るときの文は「本文の形を直してから行う」。`editCatalogRow`（`core/catalog_ops.go`）を、いつも「フェンスが閉じていないので、閉じてから行う」と言うように壊しても、core の試験は通る。今の文は正しい。`TestKitOpsMakeSections`（`core/catalog_ops_test.go`）の改行の入った日付の組で、文も見る

## 対応

- 2026-12-23 実装者（Claude Code）: 人の決定 D132 = a（1 と 6 も PR 1b の直しに入れる）で、1・3・4・6 を PR 1b で直した（53dee720）。3 と 4 は、Codex のコードレビュー（R-new2-agent-catalog-pr1b-code-review）の B3・B4 と同じ指摘
  - 1: `TestPrincipalMigrationOnExistingRows`（`internal/store/catalog_test.go`）。0004 まで当てた DB に、token（有効・期限付き・期限切れ・取り消し済み・読むだけ）・版・権限の行を置いて `0005` を当て、前からある列が同じ・足した列が空・前の token で今までどおり書ける・前の権限で代理の token を作れることを見る
  - 3: `TestManagerAs`（コマンド）と `TestCatalogOpsHumanGate`（store）
  - 4: `TestPins`
  - 6: コメントから PR の行 ID を消した
- 2026-12-23 人の決定 D133 = c: 2（値の変わらない操作の改訂）は、改訂を足さずに今の状態を返す。D134 = a で、Plan への反映と実装を PR 1b に入れる。細部は D135 で決まり、P-0005 の「値の変わらない操作」に書いた。実装は計画レビューの APPROVE の後。汎用の書く口に同じ本文を送ったときの改訂は I-new-catalog-same-body-update
- 2026-12-24 実装者（Claude Code）: 2 を実装した（e50689e4）
- 2026-12-24 実装者（Claude Code）: 7 と 8 を直した（bf79873b）。8 は Codex のコードレビュー 2 回目（R-new5-agent-catalog-pr1b-code-review）の B1 と同じ原因
  - 7: `TestPins` の表に行を足した
  - 8: 案に書いた見出しの検査は入れない（前からある文書に効かず、検査の決まりが増える）。代わりに、状態と範囲の操作が、読んだデータの行だけを書き換える
- 2026-12-24 実装者（Claude Code）: 9 の試験を足した（cef0f056）。`TestCatalogAdoptedFieldRows` に、余りのセルの中の空白を変える・消す組を足した。セルの中の空白を落として比べるように壊すと落ちる
- 残り: 5（Gitea の組織名。Gitea の実物で 1 回確かめる）と、10（断りの文の試験。PR 1b のコードをまた直すことになれば一緒に入れ、直さなければ PR 2 の着手の前までに足す）
