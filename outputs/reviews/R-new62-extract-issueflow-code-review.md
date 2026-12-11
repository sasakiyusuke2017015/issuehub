# Review: 課題の記録を issuehub の DB だけで持つ Plan の PR 3（コードレビュー・Claude Code の途中のレビュー 52 回目・B160・B170 の直し）

| 項目 | 値 |
|---|---|
| レビュー ID | extract-issueflow-claude-code-review-52-50dffafb |
| 作成日時 | 2026-12-11 14:24 JST |
| レビュアー | Claude Code（code-reviewer・Opus 5.5。同じ製品の途中のレビューで、最後の APPROVE に数えない。実装には関わっていない。レビュー 40〜42・44・46・48・50 と同じレビュアー） |
| ブランチ | `feature/extract-issueflow-pr3` |
| 対象版 | 50dffafb3b4630771649cacb44bc4b6df51e9c10 |
| 関連 PR | #5 |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0001 | レビュー 50（R-new60）の B160 と、レビュー 51（R-new61）の B170・N220 の直しの再レビュー。直前の差分は `git diff a23a80e9 50dffafb -- . :!outputs`。HEAD 6bd8c98 と対象版の差は outputs/ だけ |
| 派生先 | I-new-lineage-memo-key-separator | 生成 |
| 派生先 | I-new-memo-limit-per-memo | 生成 |

## 依頼

司令塔からの依頼（要旨）。

- 対象版 50dffafb3b4630771649cacb44bc4b6df51e9c10。前回は a23a80e9、記録の HEAD は 6bd8c98
- 変わったこと（D12 = b。速さの BLOCKER を根から直した）
  - B170: 記録を読んだ結果を、本文の中身（と結果を変える引数）を鍵にしてプロセスの中で覚え、使い回す（core/memo.go）。store は変えた記録だけ生成物を取り除く（`core.StripSome`）。`fenceMarks` はバイトの走査にした
  - B160: 写す先のフローごとに読んだ形を手元で進め、本文はフローごとに 1 回だけ書く（core/assign.go の `recoveryFlow`）。読み直した形が違うときは、1 本ずつの手順でやり直す
- 見どころ（正しさを最優先にする）
  - 覚えた結果が、全体を読み直した結果と違いうる経路が無いか。鍵に入っていない入力が結果を変えないか・返した写しを呼ぶ側が書き換えて覚えが汚れないか（slice・map・ポインタ）・hash が当たったときに本文を比べているか・上限で追い出すときの競合・複数の goroutine からの同時の使用（race）
  - `StripSome` で取り除かない記録に、古い生成物が残る経路が無いか
  - `recoveryFlow` のまとめる手順が、1 本ずつの手順と結果が違いうる形が無いか（順・エラーの文・422 の条件）
  - 足した試験（`TestMemoWritesSameAsRereading`・`TestAssignFlowsBatchSameAsSequential` など）が、違いを確かに捕まえるか
  - R-new60・R-new61 の対応も読む
- 保存先はこのファイルだけ（とスクラッチパッド）。commit・push・codex の起動はしない。指摘の番号は B180〜・N230〜

レビュー方針:
- 指摘は [BLOCKER] / [NICE-TO-HAVE] にラベル分けすること。
- [BLOCKER] がなければ verdict は APPROVE。[NICE-TO-HAVE] のみで差し戻さない。
- 現行スタック（Go の標準の HTTP サーバ / PostgreSQL と pgvector / Garage / React と TypeScript の SPA / @ai-education/ui）は変えない前提。代替ライブラリや全面的な作り直しは指摘しない。
- 当 PR で変更されていない既存コードの bad practice は指摘しない。
- Review file 末尾に verdict (APPROVE / NEEDS WORK / BLOCKED) を 1 行で明示すること。

## 判定

| 項目 | 判定 | スコープ / 意味 |
|---|---|---|
| 最終判定 | APPROVE | BLOCKER は無い。B160 は閉じた（写す Plan の数によらない）。覚えた結果と毎回読み直した結果の違いは、どの経路でも見つからなかった。NICE-TO-HAVE が 2 つ |
| Plan 判定 | N/A | 計画は見ていない |
| 実装判定 | APPROVE | 直前の差分の全部・覚えの鍵と写し・まとめて写す手順と 1 本ずつの手順の突き合わせ・race で BLOCKER は無い |
| 記録整理 | OK | R-new60・R-new61 の `## 対応` は対象版と合う |

## 指摘事項

| 重大度 | ファイル / 領域 | 指摘 | 推奨修正 |
|---|---|---|---|
| [NICE-TO-HAVE] LOW N230 | [core/lineage.go:512-518](../../core/lineage.go#L512-L518) | **`writeLineage` の覚えの鍵は、生成行の欄を `\x00` と `\x01` でつなぐだけで、欄の中にその文字があると、別の生成行の並びが同じ鍵になる。** 関数を直接呼ぶ一時の試験で、`[{分岐先, P-0005, 生成 · a}, {分岐先, P-0002, 生成 · b}]` を書いた後に、同じ本文で `[{分岐先, P-0005, "生成 · a\x01分岐先\x00P-0002\x00生成 · b"}]` を書くと、前の 2 行が返る（覚えを止めると 1 行）。store からは届かない: DB の本文は NUL を持てず（取り込みも断る）、`関係` と `相手` は語彙と ID で `\x01` を含まないので、NUL の無い欄では鍵の分け方が 1 つに決まる。届かない理由がこの 2 つの前提だけに頼っていて、コードに書かれていない | 欄の長さを前に付ける（`strconv.Itoa(len(s)) + ":" + s`）か `strconv.Quote` でつなぎ、前提に頼らない鍵にする。`promoteMemo` の `r.ID+"\x00"+r.Name` は ID と名前の形が決まっているので今のままでよい |
| [NICE-TO-HAVE] LOW N231 | [core/memo.go:13-17](../../core/memo.go#L13-L17)・[core/memo.go:74-107](../../core/memo.go#L74-L107) | **覚えの上限が覚えごとにあり（本文の覚え 10 個 × 128 MiB と、フェンスの印 64 MiB）、数えるのは鍵と本文のバイトだけ。** 書き出した本文（`promoteMemo`・`lineageWriteMemo`・`headerStatusMemo` の値）や読んだ形の大きさは数えない。ai_edu の記録は約 31 MiB なので、同じ大きさのプロジェクトが 3 つあるとフェンスの印の覚え（64 MiB）は書き込みのたびに捨てて覚え直す側に寄り、B170 の速さに戻る。足りなくなっても結果は変わらない（全部捨てて覚え直すだけ）ので、正しさの問題ではない | 覚え全体で 1 つの上限を持つか、値の大きさも数える。少なくとも、プロジェクトの数と大きさの見込み（ai_edu と wanonwan）に対して上限が足りることを判断ログに書く |

## 実装レビュー

### 1. 覚え（B170）は読み直した結果と変わらない

- **鍵**: 覚えの使い方はどれも、鍵と本文が同じなら結果が同じ純粋な関数に限られている。`ParsePlan`（名前・本文）・`ParseIssue`（ID・本文）・`ParseFlow`（名前・本文。中で呼ぶ `ParsePlan` も同じ名前）・`parseStepSections` / `assetSectionLines`（見出し・本文）・`validateStepFence`（見出しと場所・本文）・`validateDecisionLog`（ID・本文。直した後の計算は `plan.ID` しか読まない。前の版も `plan.ID` だけを使っていた）・`writeHeaderStatus`（状態・本文）・`writeLineage`（生成行・本文。N230）・昇格（ID と名前・本文。`planOf` は ID・名前・本文だけで決まり、`sections` は本文と、本文から決まる閉じ方だけで決まる）
- **hash が当たったとき**: `textMemo.get` は鍵と本文の両方を文字列で比べ、`cachedFence` は `slices.Equal` で行の並びを比べてから使う。hash の衝突で別の結果を返す経路は無い
- **写し**:
  - `ParsePlan` は `clonePlan` で書き換えうる所（Header・Progress・Decisions と Choices・系譜の行とポインタ・Verify）を全部写す。`clonePlan` を外した版（overlay）では `TestFixtures` が落ちる。Plan は呼ぶ側が実際に書き換えていて、試験はそれを捕まえる
  - `ParseFlow` と `ParseIssue` は上の段・Header・系譜だけを写し、中の slice（Conditions・IssueMap・PlanMap・From）と `tables` は共有する。共有する値に書く所・`append` する所を全部探した。`newRecoveryFlow` だけが書き、書く前に 3 つの slice を写す（`tables` の `body` も写す）。line.go と backlog.go の代入は写した値か別の型への代入。Header と系譜の写しを外しても core の試験は通る（今は書く呼び手が無いので、写しは守りの意味）
  - `fenceMarks` と `fencedLineIndexes` が返す共有の印と map に書く所は無い（印を書くのは計算の中だけ）。`cachedFence` は鍵にする行の並びを写して持つので、呼ぶ側が後で `lineDoc` の行を変えても鍵は変わらない
  - `Step` と `StepSection` に書くのは `computeStepSections` の中だけ
- **追い出しと同時の使用**: 追い出しはロックの中で map を作り直すだけで、返した値は書き換えない。計算はロックの外なので、同じ本文を 2 つの goroutine が同時に計算して 2 回足すことはあるが、どちらも同じ値。上限を 64 KiB に下げ、フェンスの印を 4 行から覚える版の memo.go を overlay で当て、ai_edu の記録（450 本）の `Render` と `LogDecision` を 6 つの goroutine で 3 回ずつ流した → `-race` で警告なし、覚えを止めて作った結果と全部同じ
- **`fenceMarks` のバイトの走査**: 前の正規表現の版を一時の試験に写し、JavaScript の空白（NBSP・全角の空白・BOM・U+2028/2029・U+2000〜200A）・`\r`・`\v`・壊れた UTF-8・バッククォートとチルダの並びを混ぜた 30 万本（1〜12 行）で突き合わせた → 違いは 0
- **store の試験**: `TestMemoWritesSameAsRereading` は ai_edu の記録（f49b00ac。`ISSUEHUB_AIEDU_CLONE`・`ISSUEHUB_AIEDU_SHA` を付けた）でも通った

### 2. StripSome（古い生成物は残らない）

`core.StripSome(changed, append(changed, plans...))` は、前の `core.Strip(append(changed, plans...))[:len(changed)]` と同じ値を返す（`stripRecord` は記録ごとに独立で、`統合` の子を引く Plan の集まりは前と同じ）。前の版も、変えた記録の分しか使っていなかった。変えていない記録は前の `rendered` を `Render` に渡し、生成物（系譜の生成行・ステータス・`統合` の参照・回収）は `Render` が全体から作り直して差し替える。経路は前と同じで、取り除かない記録に古い生成物が残る新しい経路は無い。

### 3. recoveryFlow（1 本ずつの手順と同じ）

- `copy` の判断は `copyRecovery` と同じ順・同じ文（移行で閉じた → ほかのフローが実装 → やらない → c1 か条件 → 実装の行の書き換えか足し算）。足せるかの確かめは c1 の前と後の本文で 1 回ずつ覚え、誤りの文は見出しと列だけで決まる。断った Plan は本文を変えないので、1 本ずつの手順でも次の Plan は同じ本文で確かめる
- 最後の `apply` は書いた本文を読み直し、Conditions・IssueMap・PlanMap を進めた形と `reflect.DeepEqual` で比べ、違えば全部を 1 本ずつの手順でやり直す（Plan の本文は `origPlanText` に戻す）
- 突き合わせ: 足した試験の作り方（`randomAssignRecords`）に、表の前の HTML コメント・表の前の段落・エスケープした `|`・行の ID を並べた実装の行・表の後ろの `<div>`・同じ見出しの節が 2 つ・`分岐元` の子 Plan・回収の無い Plan を足した生成器で 3 万本を作り、まとめる手順（`assignFlows(…, false)`）と 1 本ずつの手順（`true`）を比べた → 結果・断り・誤りの違いは 0、やり直しも 0（写したフロー 14,372 本・断りを含むもの 22,915 本）。足した試験の生成器そのままでも 2 万本で違い 0・やり直し 0
- `unsure`（表の行と読んだ形の数が違う）は、`parseFlow` が表の行ごとに 1 つずつ足すので今は立たない。やり直しの経路で B160 の遅さに戻る形は、上の生成器では作れなかった
- B160 の再現（R-new60 の形）: フロー 200 KB で Plan 50 本 0.22 秒 / 200 本 0.18 秒、1 MB で 50 本 1.23 秒 / 200 本 0.80 秒。写す Plan の数で伸びない（直す前は 200 KB・200 本で 19.5 秒、1 MB・200 本で 61 秒）

### 4. 足した試験は違いを捕まえる

- `TestAssignFlowsRereadsFlowOncePerFlow` は、フローを読む回数（`flowMemo.computes`）と表を書き直す回数を数える。1 本ずつの手順では Plan の数に比例することを同じ試験の中で確かめていて、まとめる手順が壊れると落ちる
- `TestAssignFlowsBatchSameAsSequential` は 2 つの手順の結果を `reflect.DeepEqual` で比べ、写す・2 本以上を同じフローへ写す・断る、が十分に混ざることも見る
- `TestFenceLineMatchesRegexp` と上の 30 万本の突き合わせは、バイトの走査の読み違いを捕まえる
- 覚えの写しを外すと `TestFixtures` が落ちる（上の 1）

## 検証

- [x] `gofmt -l core internal cmd` は空。`go build ./...`・`go vet ./...` は成功
- [x] `go test -race -count=1 ./core/` は成功。`ISSUEHUB_TEST_DATABASE_URL` を付けて `go test -race -count=1 -run 'TestMemoWritesSameAsRereading|TestDecide|Assign' ./internal/store/` は成功
- [x] `ISSUEHUB_AIEDU_CLONE`・`ISSUEHUB_AIEDU_SHA`（f49b00ac）を付けて `TestMemoWritesSameAsRereading` は ai_edu の分も成功
- [x] 正規表現の版の `fenceMarks` との突き合わせ・2 つの手順の突き合わせ（3 万本）・覚えの写しを外した版・上限を下げた版の同時の使用（`-race`）・N230 の再現・B160 の再現の時間を、スクラッチパッドの一時の試験で `go test -overlay` で確かめた
- [ ] `go test ./...` の全体（race なし）は、このレビューでは流していない（上の 2 つのパッケージは race 付きで流した）

## フォローアップ

- [ ] N230・N231 は、見送るなら取り込む側が起票する

verdict: APPROVE

## 対応

取り込んだ側（Claude Code）が書く。判定は APPROVE で、コードは変えていない（対象版 50dffafb3b4630771649cacb44bc4b6df51e9c10 のまま）。

- N230（系譜の書き出しの覚えの鍵は、欄を `\x00`・`\x01` でつなぐだけ）: 見送って起票した（I-new-lineage-memo-key-separator）。store からは届かない（DB の本文は NUL を持てず、`関係` と `相手` は `\x01` を含まない）ので、今は結果が変わる経路が無い。
- N231（覚えの上限が覚えごとに分かれ、値の大きさを数えない）: 見送って起票した（I-new-memo-limit-per-memo）。足りなくなっても結果は変わらず、速さが戻るだけ。今のプロジェクトの大きさでは上限に届かない。R-new63 の N240（上限を超えると全部捨てる）は同じ件なので、一緒に直すと起票に書いた。
