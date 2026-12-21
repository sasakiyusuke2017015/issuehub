# Review: Codex のコードレビュー 8 回目の B1・B2・N1 の直し（コードレビュー・Claude Code）

| 項目 | 値 |
|---|---|
| レビュー ID | ledger-op-and-cli-5xx-claude-code-review-28-f32d6ab4 |
| 作成日時 | 2026-12-19 12:20 JST |
| レビュアー | Claude Code（general-purpose） |
| ブランチ | `fix/ledger-op-and-cli-5xx` |
| 対象版 | f32d6ab4016480c9111b6d06f395a47743fc2c6f |
| レビュー種別 | 実装 |
| 対象行 | P-0001 の「検証台帳の行」（計画 v32・承認済み）の実装への、R-new27 の指摘の直し |
| 比較元 | 1a6513d（直しの差分は `git diff 1a6513d f32d6ab`） |
| 関連 PR | TBD |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0001 | R-new27 の B1・B2・N1 の直し |

## 依頼

```text
コードレビューをしてください（Claude Code の同じ製品のレビュー。最後の APPROVE ではない）。

- 作業ディレクトリ: /home/sdt_op/issuehub（ブランチ fix/ledger-op-and-cli-5xx）。手順と観点は .claude/commands/issue-code-review.md に従う。Review の書式は outputs/reviews/_template.md と、既存のコードレビュー outputs/reviews/R-new26-extract-issueflow-code-review.md を手本にする
- 対象: Codex のコードレビュー 8 回目 outputs/reviews/R-new27-extract-issueflow-code-review.md（NEEDS WORK）の B1・B2・N1 の直し。対象版: f32d6ab4016480c9111b6d06f395a47743fc2c6f
- 差分: git diff 1a6513d f32d6ab（516210f が B1: core/build.go の ledgerPromotion・planPromotion と core/promotion_target_test.go。ba55296 が B2: cmd/issuehub/write.go の postOnce と refusedCodes、cmd/issuehub/write_test.go。d33953f が N1: core/plan.go の ledgerLines が分けたセルを返し、core/ops.go・core/steps.go がそれを使う。89dce5b と f32d6ab は記録だけ）
- 見てほしいこと: 1. B1: 昇格を元の本文と違う本文に当てるとき、昇格するか・実施記録（参照）・位置・閉じた Plan かを、すべて書き込み先の本文から決めているか。元の本文と同じときの結果が前と変わらないか。同じ仲間（判定と書き込み先の食い違い）がほかの out.put の呼び出しに残っていないか 2. B2: issuehub が入れる前に断ったと言える 503 だけを断られた失敗にし、ほかの 503 を入ったか分からない失敗にしているか。使い切ったら確かめる案内が出て、送り直しの opId がそろうか。5xx の後に確かめずに流し直せる経路がほかに残っていないか 3. N1: ledgerLines の書き換えが前の見分けと同じ行を台帳の行・表の外の行にするか（最初の見出しの行より前の候補の振り分け・セルの無い行・フェンス） 4. 試験が直す前の実装で落ちる形か（実装者は B1 の 7 件と B2 の 3 件が直す前に落ちることを確かめた）
- 検査は手元で go build ./...・go vet ./...・go test ./core/ と go test ./cmd/issuehub -run TestWrite を流してよい。DB を使う試験は流さない（実装者が DB ありの go test ./... を流して緑）
- 保存先: outputs/reviews/R-new28-extract-issueflow-code-review.md（仮の名前のまま）
- 書いてよいのは保存先の Review ファイルだけ

レビュー方針:
- 指摘は [BLOCKER] / [NICE-TO-HAVE] にラベル分けすること。
- [BLOCKER] がなければ verdict は APPROVE。[NICE-TO-HAVE] のみで差し戻さない。
- 現行スタックは変えない前提。代替ライブラリや全面的な作り直しは指摘しない。
- 当 PR で変更されていない既存コードの bad practice は指摘しない。
- Review file 末尾に verdict (APPROVE / NEEDS WORK / BLOCKED) を 1 行で明示すること。
```

## 判定

| 項目 | 判定 | スコープ / 意味 |
|---|---|---|
| 最終判定 | APPROVE | R-new27 の B1・B2・N1 の直し（`git diff 1a6513d f32d6ab`）に BLOCKER なし |
| Plan 判定 | N/A | 計画は見ていない |
| 実装判定 | APPROVE | BLOCKER 0 件・NICE-TO-HAVE 0 件 |
| 記録整理 | OK | R-new27 の `## 対応` と P-0001 の判断ログの 2 行は差分と合う |

## 指摘事項

指摘なし（[BLOCKER] 0 件・[NICE-TO-HAVE] 0 件）。

## 実装レビュー

### 1. B1（昇格を書き込み先の本文から決める）

- [core/build.go:131-154](../../core/build.go#L131-L154) の `ledgerPromotion`・`planPromotion` は、書き込み先 `t` が元の本文と違うとき、台帳は `sharedLedger(t)`・`sharedStepSections(t, "## 手順")`、Plan は `planOf(r, t)`・`isClosedPlan`・`sharedStepSections(t, "## 検証")` で読み直す。昇格するか（状態）・実施記録（参照）・位置・閉じた Plan かのどれも、元の本文から持ち込む値が無い。`r` から使うのは ID と名前だけで、これは書き込みのキー（種類と ID）と同じ
- 元の本文と同じときは、前と同じく先に求めた `promoted` を返す。Plan の `promoted` は前と同じ `promoteMemo` の値で、閉じた Plan は `sections` が空なので前と同じく本文が変わらない。結果は前と変わらない
- 同じ仲間（判定と書き込み先の食い違い）: `out.put` の残りの呼び出しを見た。[core/build.go:299-300](../../core/build.go#L299-L300) のステータスと統合の参照は、昇格の後の Plan から導いた値を、昇格の後の本文（`put` が前の `put` の結果を渡す）へ書くので食い違わない。[core/build.go:336・353](../../core/build.go#L336) のフローと起票の `状態` は渡された本文を見ずに全文を返すが、そのキーへの最初の `put` で、`Render` は種類と ID で記録を 1 本に決める（[core/stored.go:209-212](../../core/stored.go#L209-L212)）ので、元の本文と違う本文が渡る経路は無い。どちらもこの差分で変わっていない既存のコードで、指摘にしない
- 試験 [core/promotion_target_test.go](../../core/promotion_target_test.go) は期待をリテラルの本文（`ptLedger`・`ptPlan` に状態と参照を直に書く）で持ち、昇格の関数で期待を計算していない（元の本文の昇格の確かめだけが `promoteLedgerSteps` を通すが、その結果もリテラルと比べる）

### 2. B2（issuehub が断ったと言える 503 だけを断られた失敗にする）

- [cmd/issuehub/write.go:326-339](../../cmd/issuehub/write.go#L326-L339) は、本文が issuehub の誤りの形（`error` が空でない JSON）で `code` が `shutting_down`・`deadlock` の 503 だけを `postRefused` にし、ほかの 503（JSON でない・code が違う・code が無い）と 5xx を `postUnknown` にする。サーバがこの 2 つの code を返すのは、書き込みを入れる前（[internal/store/write.go:235](../../internal/store/write.go#L235) の止まるところ・[:277](../../internal/store/write.go#L277) のデッドロックで巻き戻した後）だけで、`refusedCodes` と合う
- 使い切ったときは `unknownNote` が確かめる案内を足し（[write.go:52-70](../../cmd/issuehub/write.go#L52-L70)）、送り直しは同じ `body`（同じ opId）を送る。試験は 4 種類の 503 で案内の有無と、opId が 1 つで空でないことを見る
- ほかの経路: 書き込みのコマンド（`records` の ops・`issues`・`records`・`notes`・`changesets`・files）はすべて `postJSON` を通り、`httpClient.Do` を呼ぶのは `postOnce` だけ。5xx の後に確かめずに流し直せる経路はほかに見つからなかった

### 3. N1（`ledgerLines` のセル分けを 1 回に）

[core/plan.go:448-487](../../core/plan.go#L448-L487) を前の実装と突き合わせた。前と同じ行を台帳の行・表の外の行にする:

- 台帳の行の形の判定は、前の `ledgerIDLine`（`startsWithPipe`・区切りの行でない・最初のセルが V-NNN）と同じ条件。`|` を含まない行はセルを分けないが、その行は `startsWithPipe` で落ち、見出しの判定も 6 セルに届かないので結果は同じ
- 最初の台帳の見出しの行より前の候補: 前は、見出しがあれば `inTable` が偽なので表の外、無ければ台帳の行だった。今は `before` に溜めて、見出しがあれば表の外の先頭に、無ければ台帳の行にする。`before` はどれも最初の見出しの行より前なので、表の外の行の本文の順も崩れない
- 見出しの行と表の終わり（空白・タブだけの行・見出しの行）の判定の順は、前の見出しのある本文の順と同じ（見出しの行を先に見る）。見出しの無い本文では前も今も表の終わりを見ない。フェンスの中の行は前も今も最初に飛ばす
- 呼び出し側（`parseLedger`・`ledgerRow`・`ledgerRowIndex`）の `r.cells[0]` は、台帳の行の形の判定で最初のセルが V-NNN と分かった行だけなので、空の slice を読まない

### 4. 試験が直す前の実装で落ちるか

- B1: `go test -overlay` で `ledgerPromotion`・`planPromotion` の別の本文の側を前の作り（元の本文の台帳・手順・Plan で書く。閉じた Plan を見ない）に戻すと、7 件（台帳 3・Plan 3・統合で閉じた Plan 1）すべてが落ちた
- B2: `go test -overlay` で `cmd/issuehub/write.go` を 1a6513d の版に戻すと、案内ありの 3 件（JSON でない 503・符号の違う 503・code の無い 503）が落ちた。`deadlock` の 503 の例は前の実装でも通る（前も 503 は断られた側）

## 検証

- 対象版 f32d6ab4016480c9111b6d06f395a47743fc2c6f（`git rev-parse HEAD` で確かめた）で、`go build ./...`・`go vet ./...`・`go test ./core/`・`go test ./cmd/issuehub -run TestWrite` が通った
- 直す前の実装で試験が落ちることを、ファイルを書き換えずに `go test -overlay`（置き換えの本文は一時ディレクトリ）で確かめた（上の 4）
- DB を使う試験は流していない（`ISSUEHUB_TEST_DATABASE_URL` を使わない決まり）。代理をはさんだ実の二重登録の試験もしていない

APPROVE

## 対応

取り込む側（Claude Code）が書く。上の判定と指摘は書き換えない。

- 指摘なし。見送りなし（起票なし）。次は Codex のコードレビュー 9 回目に、この対象版を渡す
