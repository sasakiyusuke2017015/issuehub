# Review: 台帳の行でない ID の操作とコマンドの書き込みの 5xx の直し（コードレビュー・Claude Code の途中のレビュー 6 回目・Codex 3 回目の BLOCKER の直しの確認）

| 項目 | 値 |
|---|---|
| レビュー ID | ledger-op-and-cli-5xx-claude-code-review-06-fbe4b1a6 |
| 作成日時 | 2026-12-16 08:11 JST |
| レビュアー | Claude Code（code-reviewer） |
| ブランチ | `fix/ledger-op-and-cli-5xx` |
| 対象版 | fbe4b1a636388552583fadc2a91d2393b53910b8 |
| レビュー種別 | 実装 |
| 対象行 | Plan を作らない小さな修正（起票 I-0087・I-0073） |
| 比較元 | add1e80818d6348c7ff727b35057b6d81b2d17ea（Codex 3 回目の対象版 064ddec4 の後の判断ログの commit） |
| 関連 PR | TBD |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0001 | Plan を作らない修正（I-0087・I-0073）。Codex 3 回目（R-new8-extract-issueflow-code-review・NEEDS WORK）の BLOCKER の直しの確認 |
| 派生先 | I-new-ledger-header-row-read | 生成 |

## 依頼

```text
コードレビューの依頼です（読むだけ・ファイルを書かない・git に書かない・DB を使う試験は流さない（別に全体の試験が DB で走っている）。DB を使わない試験 PATH=$HOME/sdk/go/bin:$PATH go test ./core -run 'TestRowOps|TestLedgerRowOps' -count=1 などは流してよい）。

- リポジトリ: /home/sdt_op/issuehub（Go）。ブランチ fix/ledger-op-and-cli-5xx。対象版 fbe4b1a（git -C /home/sdt_op/issuehub rev-parse HEAD で 40 桁を確かめて）
- 差分: git -C /home/sdt_op/issuehub diff add1e80818d6348c7ff727b35057b6d81b2d17ea HEAD。コードは 34ee122（core/ops.go の ledgerRow・ledgerCell と SetRow・SetDue の台帳の分岐、core/table.go の setRowCell の切り出し、試験 core/ops_test.go の TestRowOpsRefuseNonRowIDs と TestLedgerRowOpsWriteDataRows、cmd/issuehub/files_test.go の TestLedgerOpCommandsRefuseNonRowIDs と、TestWriteRetriesAfter5xx・TestWriteAcceptsEveryServerSuccess の同期）。記録は fbe4b1a（outputs/reviews/R-new8-extract-issueflow-code-review.md の Codex の指摘と ## 対応、outputs/issues/I-new-ledger-header-row-read.md、P-0001 の判断ログの 1 行）
- 背景: Codex 3 回目（R-new8）の BLOCKER。台帳の行の操作（row・skip・due）が、別の表の見出しの行（| V-999 | 参考情報 | … | の次が区切りの行）を V-NNN の行として書き換えた。直しは、存在の確かめと書き換えの位置を ledgerRow の 1 つにし、表の見出しの行（| の行の塊の先頭で次が区切りの行）を行にしない。読む側（core/plan.go の parseLedger）・導出・render・parity は変えない方針
- 必ず見る観点:
  1. 【最重要】正常な台帳の行を 404（や 422）にしないか。今まで受けていた形（台帳の表・Archive の表の本文・列の数が違う行・フェンスの外の行・CRLF の本文・先頭に空白のある | の行・BOM を外した本文・表の直前に空行の無い場合など）を、core/table.go の setTableCell・sectionTables、core/plan.go の parseLedger、ai_edu の実データの台帳（/home/sdt_op/ai_edu/outputs/verification-ledger.md を読むだけ。書かない）と比べて確かめる
  2. 存在の確かめと書き換えの位置が同じか（参照付きの row で 2 セルを書く場合も含む）。同じ値のときに本文を変えないか。列が足りないときの 422 の扱い
  3. 直す前と比べた振る舞いの変化（同じ ID の 2 行・フェンスの中だけの行（I-0111）・V-NNN でない ID）と、R-new8 の ## 対応 の記述が事実と合うか
  4. 試験が今の仕様を固定しているか（.claude/rules/testing.md）。同期の直しに漏れが無いか。コメントは WHY だけか
- レビュー方針:
  - 指摘は [BLOCKER] / [NICE-TO-HAVE] にラベル分けすること。
  - [BLOCKER] がなければ verdict は APPROVE。[NICE-TO-HAVE] のみで差し戻さない。
  - 現行スタック（Go の標準の HTTP サーバ / PostgreSQL と pgvector / Garage / React と TypeScript の SPA / @ai-education/ui）は変えない前提。代替ライブラリや全面的な作り直しは指摘しない。
  - 当 PR で変更されていない既存コードの bad practice は指摘しない。
  - 末尾に verdict (APPROVE / NEEDS WORK / BLOCKED) を 1 行で明示すること。
- 返すもの（日本語・Markdown）: 判定の表（| 項目 | 判定 | スコープ / 意味 | で 最終判定・Plan 判定（N/A）・実装判定・記録整理（OK / FOLLOW-UP / NEEDS WORK / N/A））、指摘事項の表（| 重大度 | ファイル / 領域 | 指摘 | 推奨修正 |、無ければ「なし」の 1 行）、実装レビュー、検証（流したコマンドと結果、流さなかったもの）、末尾に verdict だけの 1 行。
```

## 判定

| 項目 | 判定 | スコープ / 意味 |
|---|---|---|
| 最終判定 | APPROVE | BLOCKER なし。Codex 3 回目（R-new8）の BLOCKER を解消している |
| Plan 判定 | N/A | Plan を作らない修正（I-0087・I-0073）の続き |
| 実装判定 | APPROVE | `ledgerRow` で存在の確かめと書き換えの位置を 1 つにした。正常な台帳の行は今までどおり書ける |
| 記録整理 | OK | R-new8 の `## 対応`・I-new-ledger-header-row-read・P-0001 の判断ログと系譜の 1 行は、どれも事実と合う |

## 指摘事項

| 重大度 | ファイル / 領域 | 指摘 | 推奨修正 |
|---|---|---|---|
| [NICE-TO-HAVE] LOW | [core/ops.go](../../core/ops.go) `ledgerRow` | 字下げした表では見出しの行を見分けられない。`isSeparatorRow` の正規表現は行頭の空白を許さないので、字下げした区切りの行が区切りの行として読まれず、字下げした別の表の見出しの `V-NNN` は今も `due` で書き換えられる（overlay の試験で再現）。`parseLedger`・`setTableCell` も同じ正規表現で、今の表の読み方とは一貫している。今回の BLOCKER と同じ種類だが、入力は通常でない | 見出しの判定（と区切りの行を飛ばす判定）で行頭の空白を外してから見る。または I-new-ledger-header-row-read に書き足して読む側とまとめて扱う |
| [NICE-TO-HAVE] LOW | [core/ops_test.go](../../core/ops_test.go) | 台帳の経路の 2 つの振る舞い（同じ ID の本文の行が 2 つあるときの 422・同じ値を書いたときに本文を変えないこと）が試験で固定されていない。どちらも今の振る舞いは正しいことを overlay の試験で確かめた | `TestLedgerRowOpsWriteDataRows` に、重複の行は `OpError`、同じ値なら本文が変わらないことを足す |

## 実装レビュー

- 正常な台帳の行を 404 / 422 にしないか（最重要）: `ledgerRow` が書く先として拾うのは、フェンスの外で `startsWithPipe`（行頭の空白を許す）・区切りの行でない・ID の列が `rowID`・表の見出しの行でない行。台帳の表と Archive の表のデータの行は直前が区切りの行かデータの行なので見出しにならない。区切りの行の無い `|` の塊の先頭の行もデータの行として残る。列の多い行は元の列数のまま書く。CRLF の本文（改行の数を保つ）・表の直前に段落があって空行が無い場合・末尾に改行の無い本文・字下げしたデータの行は、overlay で差し込んだ試験で書けることを確かめた。台帳の行は本文の 1 行目に来ないので BOM は関わらない。ai_edu の実データの台帳を同じ見分け方で読む模擬では、`V-NNN` のデータの行が 11 行・見出しとして外れる行 0・フェンスの中の行 0・重複 0・最小の列数 6 で、正常な行を落とす経路は無かった
- 確かめと書き換えの位置: `ledgerRow` が返す `(d, at)` に `ledgerCell` → `setRowCell` で書く。参照付きの `row` も同じ `at` に 2 セルを書く。同じ値なら行を変えず、`d.String()` は元のバイト列を継ぐので本文は変わらない。列の不足は `ledgerCell` が `OpError`（422）に包み、途中まで書いた本文は返さない。状態の値の検査より先に 404 を返す順は直す前と同じ。`setTableCell` から `setRowCell` を切り出したことによる既存の呼び出し元の変化は無い
- 直す前からの変化: 別の表の見出しの行は書き換え → 404。見出しが ID の形の表の本文の行は 2 行に当たって 422 → 本文の行に書く。フェンスの中だけの行は前後とも 404。同じ ID の本文の行が 2 つは前後とも 422。`V-NNN` でない ID は前後とも 404。R-new8 の `## 対応` の記述と合う。読む側の食い違いは I-new-ledger-header-row-read に起票され、判断ログに理由がある
- 試験・同期・コメント: 足した試験は今の仕様を固定し、過去との差を固定する形ではない。`TestLedgerOpCommandsRefuseNonRowIDs` は前提（参考の表が取り込まれていること）も確かめる。`TestWriteRetriesAfter5xx` の `status` と `ids` はハンドラ側と本体側のどちらも mutex の下で読み書きし、照合は写しで行う。`TestWriteAcceptsEveryServerSuccess` の `posts` は `atomic.Int32` で、2 か所とも置き換わっている。追加したコメントは仕様と WHY だけ

## 検証

- `git rev-parse HEAD` → fbe4b1a636388552583fadc2a91d2393b53910b8
- `go build ./...`・`go vet ./core ./cmd/...` → 成功
- `go test ./core -count=1` → ok
- `go test ./cmd/issuehub -run 'TestLedgerOpCommandsRefuseNonRowIDs|TestWriteRetriesAfter5xx|TestWriteAcceptsEveryServerSuccess' -count=1` → DB が無いので SKIP
- `go test -overlay` で試験を 1 本だけ core に差し込んで流した（リポジトリには書いていない）。CRLF を保つ・同じ値なら本文が変わらない・重複の行は `OpError`・字下げしたデータの行は書ける・段落の直後の表と末尾に改行の無い本文は書ける・列の不足に参照を付けると `OpError`・字下げした別の表の見出しの行は書き換わる（NICE-TO-HAVE の 1 件目）
- ai_edu の台帳を読むだけの模擬（上の結果）
- 流さなかったもの: DB を使う試験・`go test ./...` の全体と `-race`・`pnpm issueflow check`

## 対応

取り込む側（実装担当の Claude Code）が書く。

- [NICE-TO-HAVE] 2 件（字下げした表の見出しの行・行の操作の試験の不足）: 見送り、I-new-ledger-header-row-read に書き足した（同じ表の読み方の件として、読む側とまとめて扱う）。正常な台帳の行を誤らず、字下げした表は今の表の読み方とも一貫している

APPROVE
