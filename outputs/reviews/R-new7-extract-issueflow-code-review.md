# Review: 台帳の行でない ID の操作とコマンドの書き込みの 5xx の直し（コードレビュー・Claude Code の途中のレビュー 5 回目・Codex 2 回目の BLOCKER の直しの確認）

| 項目 | 値 |
|---|---|
| レビュー ID | ledger-op-and-cli-5xx-claude-code-review-05-ced84b92 |
| 作成日時 | 2026-12-15 23:59 JST |
| レビュアー | Claude Code（code-reviewer） |
| ブランチ | `fix/ledger-op-and-cli-5xx` |
| 対象版 | ced84b92f193bee6b364682fc3439a513f032939 |
| レビュー種別 | 実装 |
| 対象行 | Plan を作らない小さな修正（起票 I-0087・I-0073） |
| 比較元 | a0541ff4179994ee79e83965d642b6fdb0397db5（Codex 2 回目の対象版） |
| 関連 PR | TBD |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0001 | Plan を作らない修正（I-0087・I-0073）。Codex 2 回目（R-new4-extract-issueflow-code-review・NEEDS WORK）の BLOCKER の直しの確認 |
| 派生先 | I-new-cli-result-id-shape | 生成 |

## 依頼

```text
コードレビューの依頼です（読むだけ・ファイルを書かない・git に書かない・DB を使う試験は流さない（別に全体の試験が DB で走っている）。DB を使わない試験 PATH=$HOME/sdk/go/bin:$PATH go test ./cmd/issuehub -run 'TestWriteRejects|TestExpectedResult|TestCheckResult|TestOpBaseFlags' -count=1 は流してよい）。

- リポジトリ: /home/sdt_op/issuehub（Go）。ブランチ fix/ledger-op-and-cli-5xx。対象版 ced84b9（git -C /home/sdt_op/issuehub rev-parse HEAD で 40 桁を確かめて）
- 差分: git -C /home/sdt_op/issuehub diff a0541ff4179994ee79e83965d642b6fdb0397db5 HEAD。コードは d54212f（cmd/issuehub/write.go の resultWant・expectedResult・checkResult、internal/store/write.go の IsCreatedID（KindPrefix を置き換え）、試験 cmd/issuehub/write_test.go と files_test.go の TestWriteAcceptsEveryServerSuccess）。記録は ced84b9（outputs/reviews/R-new4-extract-issueflow-code-review.md の Codex の指摘と ## 対応、outputs/issues/I-new-write-result-op-id.md、P-0001 の判断ログの 1 行）
- 背景: コマンドの書き込み（postJSON）は 5xx や応答の切れで同じ opId で送り直す。Codex は、送り直しで別の要求の正常な 201 が混ざると records の中身を見ていないので通る、と指摘した（R-new4 の BLOCKER）。直しは、要求で指定した更新・削除・操作の対象 ID と作った記録の ID が records にあること、台帳の作成 ID が V、ng-issue の再利用（空の records）を許す、baseGeneration があれば応答の世代と照らす、を足した
- 必ず見る観点:
  1. 【最重要】正常な実機のサーバの応答を誤って結果不明（postUnknown）にしないか。サーバのコード internal/store/write.go（writeTx の世代の照合と op_results の再生の順、apply の touched / deleted、commit の Records の組み方、AssignFlows）・internal/store/ops.go（Op の各操作が最後に update を送ること、ng-issue の再利用 errReuse）・internal/store/create.go・internal/api/write.go（writeResult）を読み、操作の種類ごと（作成・更新・削除・row・skip・due・step・steps・confirm・decide・log-decision・withdraw・wontdo・priority・issue-update・ng-issue の作成と再利用・notes rm・notes promote・変更のまとまり・push とその dryRun・保存済みの結果の再生）に、要求の対象・作った ID が必ず records に入るか、世代が baseGeneration と必ず一致するかを確かめる。1 つでも正常な経路で外れれば BLOCKER
  2. 直しが Codex の指摘を満たすか（取り違えた対象・短い records・[]・created の ID が records に無い・台帳の ID が V でない）
  3. expectedResult の URL の解析（プロジェクト名にエスケープされた / がある場合など）の誤り
  4. 試験が今の仕様を固定しているか（.claude/rules/testing.md）。同じ判定を 2 か所に書いていないか。コメントは WHY だけか
  5. ## 対応 と起票の書き方が事実と合うか
- レビュー方針:
  - 指摘は [BLOCKER] / [NICE-TO-HAVE] にラベル分けすること。
  - [BLOCKER] がなければ verdict は APPROVE。[NICE-TO-HAVE] のみで差し戻さない。
  - 現行スタック（Go の標準の HTTP サーバ / PostgreSQL と pgvector / Garage / React と TypeScript の SPA / @ai-education/ui）は変えない前提。代替ライブラリや全面的な作り直しは指摘しない。
  - 当 PR で変更されていない既存コードの bad practice は指摘しない。
  - 末尾に verdict (APPROVE / NEEDS WORK / BLOCKED) を 1 行で明示すること。
- 返すもの（日本語・Markdown）: 判定の表（| 項目 | 判定 | スコープ / 意味 | で 最終判定・Plan 判定（N/A）・実装判定・記録整理）、指摘事項の表（| 重大度 | ファイル / 領域 | 指摘 | 推奨修正 |、無ければ「なし」の 1 行）、実装レビュー（観点 1 は操作の種類ごとに確かめた結果を箇条で）、検証（流したコマンドと結果、流さなかったもの）、末尾に verdict だけの 1 行。
```

## 判定

| 項目 | 判定 | スコープ / 意味 |
|---|---|---|
| 最終判定 | APPROVE | BLOCKER なし。サーバの正常な成功の応答を結果不明（postUnknown）にする経路は見つからなかった |
| Plan 判定 | N/A | Plan を作らない修正（I-0087・I-0073）。P-0001 は仕様を照らすためだけに使った |
| 実装判定 | APPROVE | R-new4 の BLOCKER（取り違えた対象・短い records・`[]`・created の ID が records に無い・台帳の ID が V でない）をすべて塞いでいる |
| 記録整理 | OK | `## 対応`・起票・判断ログの 1 行・系譜の生成行は、コードの事実と合っている |

## 指摘事項

| 重大度 | ファイル / 領域 | 指摘 | 推奨修正 |
|---|---|---|---|
| [NICE-TO-HAVE] | [internal/store/write.go](../../internal/store/write.go) `IsCreatedID` | 接頭辞の一致しか見ていないので、`I-` や `I-abc` のようなサーバが振らない形も通る。サーバの `allocate` が振るのは常に `%s-%04d` | 番号の部分も照らす（`-` の後ろが 4 桁以上の数字。`core.IssueMarkOf` の `I-\d{4,}` と同じ形） |
| [NICE-TO-HAVE] | [cmd/issuehub/write_test.go](../../cmd/issuehub/write_test.go) `TestExpectedResult` | エスケープした `/` を含むプロジェクト（`p%2Fq`）は試しているが、記録の ID の部分がエスケープを含むときの `PathUnescape` の往復は固定していない | 必須ではない。今の ID の形（`P-0001`・`V`）では起きない |

## 実装レビュー

- 観点 1（正常な応答を結果不明にしないか）: サーバの `commit` は `w.order` のうち `touched || deleted` を records に入れ、`apply` は本文（`Body != nil`）か slug を受けた変更を `touched` にし、外す経路は無い。これを前提に種類ごとに確かめた
  - 作成（起票・メモ・記録・Review）: どれも本文付きの create で、作った ID は必ず records に入る。起票の最小のフローは `assignFlows` で足され、要求に無い ID として受ける側で許している。created の key と種類はクライアントの想定と合う（`RecordInput{Kind:"issue"}` は内部で `CreateIssue` の key `issue`）
  - 更新（変更のまとまり・push・kit の計画行）: update は本文か slug が必須で、どちらも `touched`。本文が同じでも立つ
  - 削除（notes rm・変更のまとまり）: `deleted` で records に入る。台帳の削除は 422 で成功の応答にならない
  - 操作（row・skip・due・step・steps・confirm・decide・log-decision・withdraw・wontdo・priority・issue-update）: `Op` は最後に必ず対象の update を出すので、本文が変わらなくても対象は records に入る。`id` は `req.PathValue("id")` そのままで、クライアントが URL から取る ID と同じ。台帳 `V` も同じ
  - ng-issue の作成（Plan・台帳）: 起票の create と対象の update の両方が `touched`。records には対象・起票・作ったフローが入る
  - ng-issue の再利用: `Records: []string{}` を返し、created の `issue` は `I-\d{4,}` なので `IsCreatedID` を通る。世代は `loadModel` の model の世代で、`writeTx` で baseGeneration と照らした後の `p.Generation` と同じ
  - 変更のまとまり: key 付きの create だけが created に入り、key の無い create は照らさない。台帳の作成は id が `V` で、`touched` なので records に入る
  - push とその dryRun: dry-run の結果は同じ `commit` で組まれ、records は入れたときと同じ。状態は 200
  - 保存済みの結果の再生: 入れたときの res（records と created）を返し、世代だけを今の世代に置き換える。その手前で baseGeneration を照らしているので一致する
  - 世代の比べ方は完全一致なので、成功の応答の世代は要求の baseGeneration と同じになる
  - 正常な経路で対象や作った ID が records から外れるもの・世代が食い違うものは見つからなかった
- 観点 2（Codex の指摘）: 取り違えた対象・短い records と `[]`（受けるのは ng-issue の再利用だけ）・created の ID が records に無い・台帳の ID の 5 つとも満たす。同じ対象・同じ種類の別の操作は I-new-write-result-op-id に起票されていて、判断ログの理由も妥当
- 観点 3（URL の解析）: `projectPath` は各部分を `url.PathEscape` するので、`EscapedPath()` を `/` で区切って末尾から数える方法は正しい。ISSUEHUB_URL にパスの前置きがあっても崩れない。dryRun は `u.Query()` から読む。操作の口でない URL は送る前に誤りにする（呼び出し元は 1 か所）
- 観点 4（試験とコメント）: 足した試験はどれも今の仕様（受ける形と断る形）を固定している。過去との差を固定する試験は無い。判定は `checkResult` と `IsCreatedID` の 1 か所ずつで、`KindPrefix` の呼び出し元は残っていない。新しいコメントは WHY を書いている
- 観点 5（記録）: `## 対応` が挙げる事実はどれもコードと合う。decide と confirm を流していない理由（試験の記録に論点と PR の行が無い）も正しい

## 検証

- `go test ./cmd/issuehub -run 'TestWriteRejects|TestExpectedResult|TestCheckResult|TestOpBaseFlags' -count=1 -v` → PASS（TestWriteRejectsSuccessNotForTheRequest・TestExpectedResult・TestCheckResultAcceptsServerShapes・TestOpBaseFlags）
- `go vet ./cmd/issuehub ./internal/store` → 通った
- 流していないもの: DB を使う試験（別に全体の試験が走っている）・直す前の版で 8 件が落ちることの再現（git に触れるため）

## 対応

取り込む側（実装担当の Claude Code）が書く。

- [NICE-TO-HAVE] 2 件（`IsCreatedID` の番号の形・記録の ID のエスケープの往復の試験）: 見送り、I-new-cli-result-id-shape に起票した（正常な応答を誤らず、今の ID の形では起きない）

APPROVE
