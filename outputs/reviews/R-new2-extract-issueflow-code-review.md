# Review: 台帳の行でない ID の操作とコマンドの書き込みの 5xx の直し（コードレビュー・Claude Code の途中のレビュー 2 回目・1 回目の N2 の直しの確認）

| 項目 | 値 |
|---|---|
| レビュー ID | ledger-op-and-cli-5xx-claude-code-review-02-ce088771 |
| 作成日時 | 2026-12-15 20:50 JST |
| レビュアー | Claude Code（code-reviewer） |
| ブランチ | `fix/ledger-op-and-cli-5xx` |
| 対象版 | ce0887714bbee7bea38b3258aa8106e7121fc3e4 |
| レビュー種別 | 実装 |
| 対象行 | Plan を作らない小さな修正（起票 I-0087・I-0073） |
| 比較元 | 前回の対象版 cd82183df64790fc8269a6f78cebad9bb910d125（全体は origin/main 21516d5fccb4113a98a05eb34e5ec02c1730f7a1 から） |
| 関連 PR | TBD |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0001 | Plan を作らない修正（I-0087・I-0073）。1 回目（R-new-extract-issueflow-code-review）の N2 の直しの確認 |

## 依頼

```text
再レビューの依頼: 前回の N2 を直した版 ce0887714bbee7bea38b3258aa8106e7121fc3e4 を同じ方針で見てください（読むだけ・ファイルを書かない・DB を使う試験は流さない）。

- 前回の対象版 cd82183d からのコードの差分は git -C /home/sdt_op/issuehub diff cd82183df64790fc8269a6f78cebad9bb910d125 3f02ca113070d2b96db740c312327e0d71748402 -- . ':!outputs'（core/ops.go の SetRow の台帳の分岐で ledgerRowError を状態の語彙の確かめより前に移した・core/ops_test.go に行と値の両方が誤った要求の試験を足した）。3f02ca11 から ce088771 の差は outputs/ だけ（前回の Review の記録と対応。N1・N3 は既にある起票 I-0111・I-0112 が扱うとして見送り、新しい起票は作らない、と書いた）。
- 見る項目は前回と同じ (a)〜(e) と、N1・N3 の見送りの判断（正常な入力や正常な相手の応答で誤りになる・記録が壊れるものなら BLOCKER）。outputs/reviews/R-new-extract-issueflow-code-review.md の ## 対応 も読んでよい。
- レビュー方針は前回の依頼のブロックのまま（[BLOCKER] / [NICE-TO-HAVE]・BLOCKER が無ければ APPROVE・現行スタックは変えない前提・当 PR で変えていない既存コードの bad practice は指摘しない・末尾に verdict を 1 行）。
- 返すものも前回と同じ形（判定の表・指摘事項の表・実装レビュー・検証・末尾の verdict の 1 行）。
```

## 判定

| 項目 | 判定 | スコープ / 意味 |
|---|---|---|
| 最終判定 | APPROVE | この Review 全体として次工程へ進めるか |
| Plan 判定 | N/A | Plan を作らない小さな修正 |
| 実装判定 | APPROVE | コードは 3f02ca11 と同じ |
| 記録整理 | FOLLOW-UP | 3f02ca11 から ce088771 までの差は outputs/ だけ。判断ログへの 1 行は下の N1 |

## 指摘事項

| 重大度 | ファイル / 領域 | 指摘 | 推奨修正 |
|---|---|---|---|
| [NICE-TO-HAVE] Low N1 | [outputs/plans/P-0001-extract-issueflow.md](../plans/P-0001-extract-issueflow.md)（判断ログ） | 1 回目の N1・N3 を既にある起票 I-0111・I-0112 に預けて見送ったことは Review の `## 対応` には書いてあるが、P-0001 の判断ログには無い。規約（agent-orchestration.md §1）は、見送った指摘を預けた起票の ID を Plan の判断ログにも書くことを求めている | 判断ログに「I-0087・I-0073 のコードレビューの N1・N3 は I-0111・I-0112 が扱う」の 1 行を足す |

## 実装レビュー

- N2 を直した所: 台帳の分岐の `SetRow` は、`ledgerRowError` を状態の語彙の確かめより前に置いた。行と値の両方が誤った要求は、台帳も進捗表も 404 になる。`cellValue`（`|` と改行）だけは今までどおり行の確かめより前にあり、両方の側で同じ順なので食い違わない。`SetDue` は台帳も Plan も期限の形を先に確かめる順で揃っていて、手を入れなくてよい。足した試験は台帳と Plan の両方を確かめている
- 1 回目の N1・N3 を見送った判断: 妥当。N1 は、フェンスの中にしか無い行が今の作りでも 404 になり、何も書かない。違うのは誤りの文言だけで、正常な入力で誤りになることも記録が壊れることも無い。N3 は、I-0111（`parseLedger` もフェンスの中の行を除く。直せば `ledgerRowError` も揃う）と I-0112（`mustSet` の panic が 422 にならない）が同じ根と同じ場所を書いている。どちらも当 PR より前からある
- (a) 計算量: 変化なし。行の確かめは memo を引く O(行数) を 1 回で、並びを替えただけ
- (b) 同時実行: 変化なし（`projects` の FOR UPDATE と `op_results` で 1 回だけ入る）
- (c) 外部の応答: cmd/issuehub/write.go は前回の対象版から変わっていない。503 でない 5xx を `postUnknown` に倒す作りはそのまま
- (d) P-0001: 「操作の ID」と 503 の決まりとの対応は前回のとおり。P-0001 の系譜に Review の 1 行が足されたのは記録の生成の行
- (e) 3 つの口: REST・MCP・コマンドは同じ `core.SetRow` を通るので、台帳の行と値の両方が誤った要求も 3 つとも 404 `not_found` になる。openapi.json は変わっていない

## 検証

- `git diff cd82183d 3f02ca11 -- . ':!outputs'` を読んだ（core/ops.go と core/ops_test.go だけ）
- `git diff 3f02ca11 ce088771 -- . ':!outputs'` は 0 行。`--stat` は P-0001 の 1 行と Review ファイルだけ
- I-0111・I-0112 と、1 回目の Review の `## 対応` を読んだ
- ce088771 を `git archive` でスクラッチに展開し、`go test ./core -count=1` → ok（66s）。`go vet ./core` → 出力なし
- 流していないもの: DB を使う試験、cmd/issuehub と internal/api の試験（どちらも当版で変わっていない）、-race

## 対応

取り込む側（実装担当の Claude Code）が書く。

- N1: このブランチでは P-0001 の本文（判断ログを含む）を変えない決まりで作業しているので、判断ログへの 1 行は足さず、司令塔に案として渡した。案: 「2026-12-15 | 起票 I-0087・I-0073 を Plan を作らずに直したコードレビューの 1 回目の N1・N3（台帳の読みがフェンスの中の行を数える食い違い）は、既にある起票 I-0111・I-0112 が扱う | 同じ根と同じ場所を書いた起票が既にあり、今の作りでも 404 で何も書かない」。正常な入力で誤りにも記録の破損にもならないので見送る。足すかは司令塔が決める

APPROVE
