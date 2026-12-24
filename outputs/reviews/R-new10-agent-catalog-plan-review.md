# Review: 道具の棚（P-0005）の計画レビュー（Codex 18 回目）

| 項目 | 値 |
|---|---|
| レビュー ID | agent-catalog-codex-plan-review-18-71b78695 |
| 作成日時 | 2026-12-24 21:50 JST |
| レビュアー | Codex |
| ブランチ | `feature/agent-catalog-pr-2a` |
| 対象版 | 71b786956f860a380b15861fe333e59cc56087c9 |
| 関連 PR | TBD |
| レビュー種別 | 計画 |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0005 | |

## 依頼

```text
計画レビューをしてください（Codex の計画レビュー 18 回目。Plan は Claude Code が書いた。17 回目（outputs/reviews/R-new6-agent-catalog-plan-review.md・NEEDS WORK・BLOCKER 4 と NICE-TO-HAVE 1・対象版 9358519edb30fd3b0b0b756a35ad75c61629b63f）の指摘を直し、人の決定 D152 を入れ、Claude Code の計画レビュー 45 回目が APPROVE した。PR 2a の着手の前の最後の APPROVE は書いた製品と別の製品が出すので、このレビューがそれに当たる）。

- 作業ディレクトリ: /home/sdt_op/issuehub-agent-catalog（git worktree・ブランチ feature/agent-catalog-pr-2a）。/home/sdt_op/issuehub（本体）と /home/sdt_op/ai_edu は読むだけ
- 手順と観点は /home/sdt_op/issuehub-agent-catalog/.claude/commands/issue-plan-review.md と .claude/rules/plan-review-workflow.md に従う
- 対象: outputs/plans/P-0005-agent-catalog.md と、この回に作った起票 4 件（outputs/issues/ の I-new-catalog-pr2a-review42-nice.md・I-new-catalog-pr2a-review43-nice.md・I-new-catalog-line-diff-size.md・I-new-catalog-pr2a-review45-nice.md）
- 対象版: 71b786956f860a380b15861fe333e59cc56087c9（P-0005 を最後に変えた commit）。読む前に、git -C /home/sdt_op/issuehub-agent-catalog merge-base --is-ancestor 71b786956f860a380b15861fe333e59cc56087c9 HEAD の終了コードが 0 であることと、git -C /home/sdt_op/issuehub-agent-catalog diff --no-renames --name-only 71b786956f860a380b15861fe333e59cc56087c9 HEAD の出力が outputs/reviews/R-new10-agent-catalog-plan-review.md（この依頼のファイル）の 1 行だけであることを確かめる（ほかのファイルが出れば、読まずにその旨だけを返す）
- 主眼の差分（17 回目の対象版からの P-0005 の差）: git -C /home/sdt_op/issuehub-agent-catalog diff 9358519edb30fd3b0b0b756a35ad75c61629b63f 71b786956f860a380b15861fe333e59cc56087c9 -- outputs/plans/P-0005-agent-catalog.md
  - 起票の差: git -C /home/sdt_op/issuehub-agent-catalog diff 9358519edb30fd3b0b0b756a35ad75c61629b63f 71b786956f860a380b15861fe333e59cc56087c9 -- outputs/issues
  - 16 回目の APPROVE（R-0344・対象版 f01c2fe43c761f680732d62f6fdaf3720ba30d89）からの差は、17 回目の依頼の節にある。17 回目に見た所は、上の差とぶつかるときと、閉じ方を確かめるときに読む
- 直した中身（Plan の判断ログの、Codex 17 回目の行から後ろ）:
  - 17 回目の B1〜B4 と N1。B1: 直す・付け替えるも、別の開いた候補と同じ（道具・元の改訂・文書）になるなら同じロックの中で照らして 409（proposal_exists）。B2: 採る・付け替えるの入口で文書の骨組みを見て、1 つに読み取れない文書は合わせる前に 422。合わせた文書も読み直して確かめる。B3: 1 つの単位に構成の道具が 2 つ以上当たるときは、違えば作れなかった 1 件・同じなら同じ 1 件に、当たる道具の ID を全部添える。B4: どの最長の並びを取っても候補の本文が同じになるときだけ候補を送る。N1: 断る順の試験
  - 同じ種類の抜けとして一緒に直した 7 件（判断ログの同じ行に一覧）
  - D152（人の決定）: 3 方向の合わせの、合わせた後の確かめ（含むかを 2 つの数え方で見る）をやめ、両方の側が、同じ変更でない所で、字のある同じ行を足しているか、同じ行を消していれば、食い違いにする、の 1 文に替えた
  - Claude Code 44 回目（R-new8-agent-catalog-plan-review・NEEDS WORK・BLOCKER 1 と NICE-TO-HAVE 7）の 8 件。BLOCKER は、片方が動かした段落をもう片方が消すと、消した変更が黙って落ちる組。片方が足した行をもう片方が消している組とその逆も食い違いにした（人の決定ではなく、書いた側が足した決まり）
  - 書いた所: 改訂の候補の持ち方と口（候補の版・文書・検査の結果・重ねて作らない・読み取れない文書・3 方向の合わせ・付け替え・断る順）・取り込みと育てる・照合・PR 2a と PR 2b と PR 3 の自動テスト
- コードの読み方: PR 2a と PR 2b のコードはまだ無い（この計画の APPROVE の後に書く）。無いことは指摘しない。この worktree の core・internal・cmd・migrations は origin/main（b1592ecb4da7e654a8187355e3a419387df5d2f8。PR 1b まで入っている）と同じ
  - Plan の決まりが書けるかを見るときに読む所: core/catalog.go・core/catalog_ops.go・internal/parity/parity.go（LineDiff）・internal/store/（write.go の writeTx と op_results・catalog.go・catalog_ops.go・kit.go・create.go・read.go・admin.go）・internal/api/（write.go の readWrite と checkOpFields・openapi.json）・cmd/issuehub/（write.go の expectedResult と checkResult・catalog.go・import の読み方）・migrations/
  - 取り込み元の実物を見るときは、/home/sdt_op/ai_edu の 243759e43 と /home/sdt_op/issuehub の 21516d5f を git show と git ls-tree で読む（作業ツリーは見ない）
  - これは計画レビューで、判定するのは Plan。コードの品質の指摘は出さない
- 17 回目の後の Claude Code の計画レビュー 2 回（どちらも outputs/reviews/ にある）:
  - 44 回目 R-new8-agent-catalog-plan-review（対象版 87b4a74f1af8714d9cd35ae6131e907a38e43ec6）: NEEDS WORK。8 件とも直した（ファイルの対応の節）
  - 45 回目 R-new9-agent-catalog-plan-review（対象版 c5403c3085339fc912fb76b40e92bf3502c2273d）: APPROVE・NICE-TO-HAVE 6。6 件とも I-new-catalog-pr2a-review45-nice に起票し、本文は変えていない。c5403c3085339fc912fb76b40e92bf3502c2273d からこの対象版までの P-0005 の差は、系譜の生成行・判断ログの行・進捗表の計画の行だけ
- 閉じた指摘と、起票済みの項目は蒸し返さない。同じ指摘を BLOCKER として出すのは、閉じ方が誤っていて実装か検証が進まないときだけ。I-new-catalog-pr2a-review45-nice の 6 件（付け替えの パック と H1 の名前の条件・付け替えで並べる範囲・同じ所と離れた所の両方に当たる組・合わせ方の限界・試験の例・節の前後の空行）は、コードを書く前に本文へ入れる。重ねて挙げず、直し方か重さの見立てが誤っていれば書く
- 書いた側が知っている残り: 字の無い行（空行と閉じ括弧だけの行）の数だけが違う結果が通る組がある（I-new-catalog-pr2a-review43-nice の対応の節に数がある）
- 人の決定: R-0344 の依頼の節に挙げたものと、D136〜D152 のうち Plan の判断ログにあるもの。決定そのものは指摘しない。D152 では、離れた所に足した 2 つの塊がよくある行（return nil など）を共に持つだけでも断ることを、人が承知して選んだ。決定で書いた本文が閉じているか・食い違わないかは見る
- 材料: 設計の正本 outputs/plans/P-0001-extract-issueflow.md（世代・書き込み・操作の ID・操作の口・応答の照らし・API の決まり・migration の決まり）・HANDOVER.md・CLAUDE.md と、上のコード
- とくに見てほしいこと:
  1. 17 回目の B1〜B4 と N1 が閉じたか。B1 は同時の書き込みと、直していない印のある候補でも。B2 は合わせる前の検査・合わせた文書の組み立て方・読み直しの 3 つを通しても、中身が黙って落ちる文書が残らないか。B3 は 6 区分の数の和。B4 は、送らない決まりで、ふつうの 1 か所の直しまで断らないか
  2. 3 方向の合わせの決まりが、本文だけから 1 つに実装でき、片方の変更が黙って落ちる組や、字のある同じ行が 2 度入る組が通らないか。通る組を見つけたら、元・最新・候補・結果の 4 つの文書を書く。40〜45 回目と起票の例は重ねて挙げない
  3. 候補の 5 つの操作の断る順（中身の中の順を含む）が、P-0001 の書き込みの順と今の writeTx で書け、採る操作で人の門・廃止の検査・開いた候補の重なりをすり抜ける組が無いか
  4. 変数を保つ差分（候補の本文の作り方）と、読み直して元に戻ることの確かめが、値を本文に書き込んでしまう組や、別の行の変数に取り違える組を残していないか
  5. 1 つの道具が 2 つ以上の単位を持つときと、1 つの単位に 2 つ以上の道具が当たるときの決まりが、取り込み・照合・kits status・kits propose で食い違わないか
  6. PR 2a と PR 2b の境目（PR 2a だけを先に main に入れて動くか）と、自動テストの列挙が、決まりどおりの実装を落とさず、壊れた実装を落とすか
- 保存先: /home/sdt_op/issuehub-agent-catalog/outputs/reviews/R-new10-agent-catalog-plan-review.md（このファイル。ヘッダの作成日時を今の JST に書き換え、この依頼の節の後ろに outputs/reviews/_template.md の残りの節（判定・指摘事項・妥当性レビュー・過去事例からの教訓・検証・フォローアップ）を足す。系譜とヘッダのほかの欄と依頼の節は変えない。仮の名前のまま、番号は振らない）
- 書いてよいのは保存先のこのファイルだけ（使い捨てのプログラムは一時ディレクトリに置く）。ほかのファイルを変更・作成・削除しない。git の commit・push をしない。git の書き込みをしない。pnpm issueflow sync・assign を流さない。DB を使う試験を流さない。ネットワークに出ない
- 終わったら保存先の末尾に verdict の行があることを確かめ、返答には verdict と指摘の一覧（ラベル付き・1 行ずつ）を書く

レビュー方針:
- 指摘は [BLOCKER] / [NICE-TO-HAVE] にラベル分けすること。
- [BLOCKER] がなければ verdict は APPROVE。[NICE-TO-HAVE] のみで差し戻さない。
- 現行スタック（Go の標準の HTTP サーバ / PostgreSQL と pgvector / Garage / React と TypeScript の SPA / @ai-education/ui）は変えない前提。
  代替ライブラリや全面的な作り直しは指摘しない（レビューのスコープを絞るための線引きで、これらの設計を優遇する意味ではない）。
- 当 PR で変更されていない既存コードの bad practice は指摘しない。
- Review file 末尾に verdict (APPROVE / NEEDS WORK / BLOCKED) を 1 行で明示すること。
```

## 判定

| 項目 | 判定 | スコープ / 意味 |
|---|---|---|
| 最終判定 | NEEDS WORK | 対象版 71b786956f860a380b15861fe333e59cc56087c9。PR 2a の着手前に B1・B2 の決まりを詰める |
| Plan 判定 | NEEDS WORK | PR 2a に BLOCKER 2 件、PR 2b に BLOCKER 1 件 |
| 実装判定 | N/A | 計画レビュー |
| 記録整理 | FOLLOW-UP | 45 回目で起票した 6 件は、予定どおりコードを書く前に本文へ反映する |

## 指摘事項

| 重大度 | Plan 内位置 | 指摘 | 推奨修正 |
|---|---|---|---|
| [BLOCKER] B1 | [3 方向の合わせ](../plans/P-0005-agent-catalog.md#L330)、[採る試験](../plans/P-0005-agent-catalog.md#L584) | 片方が消した処理を、もう片方が字下げを変えて移すと、削除が黙って落ちる。下の例では元の行の削除は同じ変更で、移した先の行は離れており、比較する字面も異なる。節の骨組み・通常の書き込みの検査ともに通る形で、結果に削除した呼び出しが戻る。44 回目で塞いだ字面が同じ行の移動とは判定が分かれる。 | 共有した削除と、片方が離れた所に足した字下げ違いの行をどう扱うかを決める。例えば、削除と追加が字下げを除いて一致する組を付け替えに回す。D152 の同じ行どうしを断る決まりに加え、両方の採用順の試験で、処理が黙って戻らないことを確認する。 |
| [BLOCKER] B2 | [読み取れない文書](../plans/P-0005-agent-catalog.md#L329)、[中核の表の読み方](../../core/catalog.go#L244) | 採る・付け替える前の骨組み検査と合わせた後の節本文の読み直しを通っても、二つ目の依存表に書いた依存は通常の検査から漏れる。節の本文は戻るが、書き出しの依存検査に使われるのは最初の表だけ。既存の中核で、二つ目の表にだけ追加した依存が、検査のエラーなしで読み飛ばされることを確認した。 | 道具として読む表では、本文に書かれた表のうち有効な表が一つに決まり、宣言した行がすべて読み取れることを採る・付け替える前と合わせた後に確かめる。二つ目の表にだけ依存を足した候補は作成・修正後も取得でき、採る・付け替えると 422 になり、改訂・候補の状態と版が変わらない試験を足す。 |
| [BLOCKER] B3 | [取り込み結果の数え方](../plans/P-0005-agent-catalog.md#L288)、[照合の取り込み結果](../plans/P-0005-agent-catalog.md#L476) | 値で埋めると鍵が重なる登録を持つフックが構成にだけある場合、照合は比較前に「作れなかった」に数えるよう求める。一方、6 区分の和は commit の単位数と一致させる。例えば構成にフックが 1 つあり、commit にそのフックが無く、新規コマンドが 1 つだけあれば、字面どおりの結果は作成 1、失敗 1 で、commit の単位数 1 に合わない。 | commit に対応する単位がある場合だけ、その失敗を 6 区分に数える。構成側だけの単位を「commit に無い」と扱い、重複を知らせる場合は和の外に出すと決める。フックが commit にある組と無い組の両方で、内訳・鍵・ID と和を試験する。 |
| [NICE-TO-HAVE] N1 | [変数を保つ差分](../plans/P-0005-agent-catalog.md#L289)、[PR 2b の行の対応の試験](../plans/P-0005-agent-catalog.md#L593) | 変数を持つ 1 行を固定行 2 行の反対側へ動かすと、最長の対応が一意でも変数が値に置き換わる。例えば `branch={{var:BRANCH}} / prepare / finish / fallback={{var:BRANCH}}` を `BRANCH=main` で出し、先頭の行を `finish` の後ろへ動かす。対応するのは残りの 3 行で、移した行は `branch=main` になる。元の値での往復は通り、`fallback` で変数を引き続き使うので未使用の知らせも出ない。 | 一意な対応でも、移動した変数行は削除と追加として扱われうることを記載する。この組を試験に入れ、値のままの行を候補の確認時に見つけられるよう、知らせを出すか検討する。 |
| [NICE-TO-HAVE] N2 | [候補操作の応答](../plans/P-0005-agent-catalog.md#L351)、[PR 2a の口の試験](../plans/P-0005-agent-catalog.md#L587) | 応答の段落は全体を 201 とも読める。従来の書き込みは `dryRun` の成功が 200 で、CLI は 200 と 201 を照らす。今の試験の列挙は `dryRun` で何も残らないことだけを見る。 | 通常の成功は 201、`dryRun` の成功は 200 と本文と OpenAPI に書き、候補の応答を照らす CLI の試験でも確認する。 |

### B1 の 4 文書

4 文書は同じ正常な道具のヘッダと `## ファイル` を持つ。以下は `.claude/hooks/example.mjs` の本文。`enabled`・`log`・`keep`・`finish` の定義は共通で省略した。

元

```js
if (enabled) {
  log("old");
  keep();
}
finish();
```

最新

```js
if (enabled) {
  keep();
}
finish();
```

候補

```js
if (enabled) {
  keep();
}
finish();
log("old");
```

結果

```js
if (enabled) {
  keep();
}
finish();
log("old");
```

差分は、両方が元の 2 行目を削除し、候補だけが末尾に 1 行を足す。追加の範囲は削除と接せず、追加行と削除行は先頭の空白が異なる。この組は行の個数を字面で数える性質の試験にも通る。候補を先に採り、削除だけの候補を後から採る順では、既に移動した結果のまま削除側の候補も `accepted` になる。

### B2 の 4 文書

共通部分は正常なヘッダと、`## ファイル` に有効なコマンドファイル 1 つを持つ道具とする。

| 文書 | H1 の名前 | `## 依存` |
|---|---|---|
| 元 | Example | `scripts/base.mjs` を指す表 1 つ |
| 最新 | Example v2 | 元と同じ表 |
| 候補 | Example | 元の表の下に、空行を隔てて `scripts/new.mjs` を指す同じ見出しの表を追加 |
| 結果 | Example v2 | 両方の表が本文に残り、有効な依存は `scripts/base.mjs` だけ |

例えば `scripts/new.mjs` が入れ先に無くても、採った候補の追加行を理由とする依存の欠けは出ない。確認した中核の呼び出しは `ParseTool` で、`problems=[]`、`Deps` は 1 件だった。

## 妥当性レビュー

- 17 回目の B1 は閉じた。作成・直す・付け替えるが同じ `projects` 行を取って照合するので、成功した直しが先なら並行の作成はその候補を返し、作成が先なら直しは 409 になる。印を消す場合も、別の候補とぶつかれば版・本文・印・元の改訂は変わらない。前回の N1 は、凍結時の再送・世代と再送・版と閉じた状態・閉じた状態と人の門の組み合わせを確認する試験で閉じた。 [重ねて作らない](../plans/P-0005-agent-catalog.md#L327)、[断る順](../plans/P-0005-agent-catalog.md#L350)
- 17 回目の B2 で挙げた重複見出しは合わせる前に止まる。元にある見出しの消失と閉じていないフェンスを入口で見て、生成後に H1・パック・5 節を読み比べるので、見出しを飲む組も検出できる。残るのは、節本文が戻っても内部の依存宣言を読み落とせる今回の B2。 [骨組みと読み直し](../plans/P-0005-agent-catalog.md#L329)
- 17 回目の B3 で挙げた分割所有のスキルは、取り込み・照合では集約した 1 件に全 ID が付き、控えに基づく `kits status` と `kits propose` では既知のパスを元の道具に戻し、新規の帰属不明パスを報告する。複数のファイルを持つフックと複数名の MCP も 1 道具にまとめて照合できる。両側に対応する単位がある場合の内訳は揃った。今回の B3 は、値の展開で鍵が衝突する構成側だけの単位。 [現物の引き当て](../plans/P-0005-agent-catalog.md#L292)、[照合](../plans/P-0005-agent-catalog.md#L461)
- 17 回目の B4 で挙げた同じ字面への変数の取り違えは、異なる最長対応が異なる候補本文になるときに止まる。最長対応が複数あっても、各対応で候補本文が同じなら送れる。例えば `branch={{var:BRANCH}} / branch=main / before` の `before` だけを別の行に直す場合、先頭の 2 行はどちらもそのまま残る。別の値での出力を独立に照らす試験が、同じ値の往復だけでは落ちない取り違えを拾う。N1 の移動例では、対応候補の比較とは別に、値が残ることを確認した。 [候補の作り方](../plans/P-0005-agent-catalog.md#L289)、[行の対応の試験](../plans/P-0005-agent-catalog.md#L593)
- `readWrite` と入力の検査の後に、`writeTx` のロック・権限の再確認・世代・保存済み結果・凍結を使える。候補の操作はその後、版・状態・人の門を見てから本文を扱う。採って道具の改訂を足さない場合も人の門・廃止・印の検査が先にある。採る操作は既存候補を閉じるので、開いた候補の組を増やさない。手書きの候補の作成から採る・断るまで PR 2a の口だけで完結し、PR 2b は既存の作成の口と候補の作成の口を使える。候補の表の migration は PR 2a に入る。 [P-0001 の書き込み](../plans/P-0001-extract-issueflow.md#L520)、[writeTx](../../internal/store/write.go#L313)、[PR 2a と PR 2b](../plans/P-0005-agent-catalog.md#L581)
- 42 回目・43 回目の起票にある対応を判断ログと照らした。D152 の文を維持し、44 回目の足す・消すの両方向とその試験が入っている。45 回目の 6 件は起票の対応案と着手前の反映先を確認した。行数と資源の上限の起票には、作る・直すときの検査の結果にも合わせが走ることが追記されている。

## 過去事例からの教訓

- 44 回目の修正で、同じ削除を共有した移動と削除の組は、移した行と消した行の字面を照らすようになった。今回の B1 は、字下げを伴う移動にも同じ性質が必要なことを示す。行の数の試験に加えて、字下げ付きの実際のファイル本文を両方向で試す。 [44 回目のレビュー](R-new8-agent-catalog-plan-review.md#L66)
- D141 の構成操作では、追加した本文の前後を読み直し、行の読みが変わるケースを抑えた。候補の B2 では節の読み直しに加え、依存検査が使う行まで読み取れたかを見る必要がある。 [D141](../plans/P-0005-agent-catalog.md#L844)

## 検証

- [x] 指定の祖先確認は終了コード 0。対象版と HEAD のファイル差分はこの依頼ファイル 1 件。45 回目の対象版からの P-0005 の差分は系譜・判断ログ・計画の進捗行。指定した main 相当から対象版まで、`core`・`internal`・`cmd`・`migrations` の差分は空。
- [x] P-0005 の差分と関係する節、起票 4 件、17 回目・40〜45 回目の指摘、P-0001 の世代・操作の ID・書き込み・応答、P-0002 との依存を照合。関係する Plan にこの段取りと重複する撤回済み計画は見当たらなかった。
- [x] B1 の行の対応と N1 の変数行の移動をローカルの小さなプログラムで確認。B2 の依存表は現行の `core.ParseTool` に渡して結果を確認。
- [x] 指定の取り込み元 commit に対する `git ls-tree` と `git show` で、共通パスのうち中身の異なる 5 ファイル、issuehub にだけある対象パスが 0 件、ai_edu のフック登録が 15 項目であることを確認。
- [x] PR 2a・PR 2b・PR 3 の試験の列挙を設計と照合。検証範囲は本文と既存中核の局所確認。DB を使う試験と issueflow の生成・採番は依頼の対象外。

## フォローアップ

- [ ] PR 2a は B1・B2 の決まりと回帰試験を本文に書き、I-new-catalog-pr2a-review45-nice の 6 件も予定どおり反映した版で、計画レビューを取り直す。
- [ ] PR 2b は B3 の集計対象を決め、展開後に重なる登録が commit にある組と構成側にだけある組の期待を本文と試験に書く。

NEEDS WORK
