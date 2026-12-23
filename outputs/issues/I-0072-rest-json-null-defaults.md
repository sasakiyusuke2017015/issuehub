# I-0072: REST の JSON の本文で null を入れた欄が省いたのと同じに扱われ、MCP と検査が食い違う

| 項目 | 値 |
|---|---|
| 優先度 | P2 |
| 状態 | 未着手 |
| 作成日時 | 2026-12-14 16:40 JST |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 派生元 | P-0001 | PR 3b のコードレビュー R-0184 の B1 の同じ形の調査 |

## 経緯

- REST の書き込みの本文（changesets・records・notes・issues・ops）は decodeStrict で読む。Go の JSON の復号は null を誤りにせず既定値のままにするので、null を入れた欄は欄を省いたのと同じになる
- 意味が変わる欄:
  - ChangesetInput と OpInput の base に null → 版の照合をしないで書く（同時の書き込みの検出が外れる）
  - OpInput の undo に null → false になり、取り消しの戻しではなく withdraw・wontdo が走る
  - Ref・Title・Body（ポインタの欄）に null → 変えない扱い
- 誤りにはなるが理由が null と分からない欄: 変更の body に null → 422「作る記録に本文が無い」、images の値に null → 422
- MCP は PR 3b で、欄の深さによらず null を 400 にした（R-new7 の B1）。REST を直すまで、同じ操作で MCP は 400・REST は受ける（または別の理由の 422）の食い違いが残る
- 書き込みの経路は PR 3 のコードで、PR 3b では変えていない

## この PR で直さない理由

PR 3b の差分の外（REST の書き込みの口は PR 3 でマージ済み）で、REST の利用者（コマンド・棚の画面）が null を送っていないかを確かめてから直す。

## 直すとき

- decodeStrict の前に、MCP と同じ null の検査（nullPath）を本文に掛けて 400 にする。欄を省くのが既定値という決まりを REST と MCP で揃える
- OpenAPI の入力の形に nullable が無いことを試験で固定する
- 試験: base・undo・dryRun・Title に null を入れた本文が 400 になり、記録・版・改訂が増えない

## 対応

- 2026-12-23 P-0005 の PR 1b（53dee720）: 道具と構成の 7 つの操作（`tool-state`・`tool-scope`・`tool-delete`・`kit-add`・`kit-remove`・`kit-pin`・`kit-value`）は、REST でもどの欄の `null` も 400 にした（Codex のコードレビュー R-new2-agent-catalog-pr1b-code-review の B2。`internal/api/write.go` の `checkOpFields` が `nullPath` を掛ける）。道具と構成の作成の `title` の `null` も 400（`checkCatalogTitle`）
- 残りの範囲: P-0001 の 13 の操作・changesets・records（道具と構成の `title` のほか）・notes・issues。前からある口の受け方を変えるので、次を一緒に決める
  - P-0001 の判断ログの「`images` の `null` は欄が無いのと同じに扱う」を変えるか
  - README の「API の本文の `null` は、欄を省いたのと同じに扱う」と、OpenAPI の説明
  - 直したら、道具と構成の 2 つの検査（`checkOpFields` の `null` と `checkCatalogTitle`）は、口の入口の 1 つにまとめる
