# I-new-catalog-kits-new-placeholder: `kits new` の入れ先の名前に `{{id}}` があると、別の名前の構成ができる

| 項目 | 値 |
|---|---|
| 優先度 | P3 |
| 状態 | 未着手 |
| 作成日時 | 2026-12-28 23:58 JST |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 派生元 | P-0005 | PR 1b の `kits new` |
| 派生元 | R-new2-agent-catalog-plan-review | B1（取り込みの `--from` の名前）と同じ形の穴を、ほかの口で探していて見つけた |

## 何が起きるか

`issuehub kits new <入れ先の名前>` は、名前を H1 と `入れ先` に書いた本文を組んで、記録の作成の口へ送る（`cmd/issuehub/catalog.go` の `cmdKitsNew`・`core/catalog_ops.go` の `NewKitText`）。作成の口は、本文の中の `{{id}}` を割り当てた ID に置き換える（`internal/store/write.go` の `placeholders`）。`NewKitText` は制御文字と前後の空白だけを断るので、置き換えの形は通る。

| 渡した名前 | できる構成 |
|---|---|
| `repo-{{id}}`（`--slug` を付ける。付けないと slug の形の断りで止まる） | `入れ先` が `repo-K-0001`。何も知らせない |
| `{{new:kit}}`（同じ） | `{{id}}` と同じに自分の ID に替わり、`入れ先` が `K-0001`。何も知らせない（記録の作成の口が、作る記録の key に種類の名前 `kit` を付けるため。`internal/store/create.go` の `CreateRecord`） |
| `{{new:x}}`（`kit` のほかの key。同じ） | 作成が 422（解決できない置き換え）で、何もできない |
| UTF-8 でない字を含む名前（同じ） | 書く要求を送る前の確かめ（`cmd/issuehub/write.go` の `checkUTF8`）で止まり（終了コード 2）、何もできない |

4 行とも、計画レビュー（R-new4-agent-catalog-plan-review）が、サーバを立てて `kits new` を流して確かめた。

## 害の大きさ

小さい。プロジェクトの名前に `{{id}}` を書くことはまず無く、できた構成は `kits get` で読めば違う名前だと分かり、作り直せる。

## 直し方の案

- **a（推奨）**: PR 2b で作る `--from` の名前の確かめ（P-0005 の「取り込みと育てる」。作成時の置き換えとセルの読み戻しを通しても、入力した名前がそのまま保存される）と同じ関数を、`NewKitText` でも使う。試験は `kits new` の誤りの文に 1 つ足す
- b: 今のまま変えない

## いつまでに

急がない。PR 2b で確かめの関数を作るときに一緒に直すのが小さい。
