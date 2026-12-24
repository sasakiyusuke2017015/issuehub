# Review: 道具の棚（P-0005）の計画レビュー（Codex 21 回目）

| 項目 | 値 |
|---|---|
| レビュー ID | agent-catalog-codex-plan-review-21-c537dad0 |
| 作成日時 | 2026-12-25 01:01 JST |
| レビュアー | Codex |
| ブランチ | `feature/agent-catalog-pr-2a` |
| 対象版 | c537dad0defab6932b09b3cb8573b63758439720 |
| 関連 PR | TBD |
| レビュー種別 | 計画 |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0005 | |

## 依頼

```text
計画レビューをしてください（Codex の計画レビュー 21 回目。Plan は Claude Code が書いた。20 回目（outputs/reviews/R-new15-agent-catalog-plan-review.md・NEEDS WORK・BLOCKER 1 と NICE-TO-HAVE 2・対象版 de671dc7dcf32eba8b79cdf0a03630996aef5cd6）の B1 と N2 を直し、N1 を起票し、その後に道具へ足す検査を 1 つの決まりにまとめ、Claude Code の計画レビュー 49 回目と 50 回目が APPROVE した。PR 2a の着手の前の最後の APPROVE は書いた製品と別の製品が出すので、このレビューがそれに当たる）。

- 作業ディレクトリ: /home/sdt_op/issuehub-agent-catalog（git worktree・ブランチ feature/agent-catalog-pr-2a）。/home/sdt_op/issuehub（本体）と /home/sdt_op/ai_edu は読むだけ
- 手順と観点は /home/sdt_op/issuehub-agent-catalog/.claude/commands/issue-plan-review.md と .claude/rules/plan-review-workflow.md に従う
- 対象: outputs/plans/P-0005-agent-catalog.md と、20 回目の後に作ったか直した起票（outputs/issues/ の I-new-catalog-pr2a-review48-nice.md・I-new-catalog-pr2a-review49-nice.md・I-new-catalog-pr2a-review50-nice.md・I-new-catalog-hook-key-no-command.md・I-new-catalog-kit-unread-rows.md・I-new-catalog-lineage-end-cr.md・I-new-catalog-registration-key-old-tools.md）
- 対象版: c537dad0defab6932b09b3cb8573b63758439720（P-0005 を最後に変えた commit）。読む前に、git -C /home/sdt_op/issuehub-agent-catalog merge-base --is-ancestor c537dad0defab6932b09b3cb8573b63758439720 HEAD の終了コードが 0 であることと、git -C /home/sdt_op/issuehub-agent-catalog diff --no-renames --name-only c537dad0defab6932b09b3cb8573b63758439720 HEAD の出力が outputs/reviews/R-new17-agent-catalog-plan-review.md（この依頼のファイル）の 1 行だけであることを確かめる（ほかのファイルが出れば、読まずにその旨だけを返す）
- 主眼の差分（20 回目の対象版からの差）: git -C /home/sdt_op/issuehub-agent-catalog diff de671dc7dcf32eba8b79cdf0a03630996aef5cd6 c537dad0defab6932b09b3cb8573b63758439720 -- outputs/plans/P-0005-agent-catalog.md outputs/issues
  - 19 回目の対象版 c70c50ef27b0da537c3a47d0f84340ddeb5fcc4f から 20 回目までの差は 20 回目に、18 回目の対象版 71b786956f860a380b15861fe333e59cc56087c9 から 19 回目までの差（人の決定 D154 の書き替え）は 19 回目に見た。16 回目の APPROVE（R-0344・対象版 f01c2fe43c761f680732d62f6fdaf3720ba30d89）から 18 回目までの差は、17 回目と 18 回目に見た。どれも、上の差とぶつかるときと、閉じ方を確かめるときに読む
- 20 回目の 3 件の扱い:
  - B1（PR 1b で作れた、ヘッダ表の見出しの違う採用の道具が、状態も本文も直せなくなる）: 見出しを決まった形だけにする決まりを外し、PR 1b の決定（I-0217 の 8。見出しの検査は入れない）に戻した。main の試験 TestToolOpsHeadingNamedAsField は変えない。同じことは、読めない行のほかの決まりでも起きたので（依存の節に、なし、とだけ書いた道具や、2 つ目の表のある道具など）、PR 2a で道具の作成と更新に足す検査を 1 つの決まりにまとめた: 直前の改訂より増えた分だけを断り、前からある分は断らずに知らせに出す。道具の持ち方の、前からある分は断らない、の段落。例は 2 つで、読めない行と、1 つの道具の中の同じ鍵のフックの登録。候補の骨組みの検査（読み取れない文書）は、読めない行が元の改訂より増えているかで見る。試験は、PR 2a の自動テストの、前からある読めない行と、前からある同じ鍵の登録の 2 つの段落（PR 1b の形の道具を構成に固定し、状態・範囲・候補・全文の更新と、固定した改訂の読み取りを見る）
  - N1（系譜の末尾の単独の CR）: 本文は変えず、I-new-catalog-lineage-end-cr に起票した。まれな形で、決まりを足すほどではないと見た
  - N2（ヘッダ表より前のフェンスに見出しの行がある文書）: 今までどおり断る、と同じ所の終わりの段落に書き、試験を 1 組足した
- 一緒に入れたもの:
  - 同じ鍵の登録の検査（39 回目の Claude Code の計画レビューで足したもの）は、前の書き方だと、同じ鍵の行が 2 つある廃止の道具を、ID を保ったまま戻せなくなる。上の 1 つの決まりに入れて塞いだ（I-new-catalog-registration-key-old-tools）。構成が入れる道具どうしの登録の重なりは構成の検査なので、前からあっても断るままにし、構成から外して抜ける道を書いた
  - PR 2a と PR 2b で道具の検査に足すもの・変えるものを本文から並べ、PR 1b で作れた道具が直せなくなるかを一度確かめた。一覧と結果は、判断ログの、道具に足す検査を 1 つの決まりにまとめた行にある。そこで見つけた、制御文字を含むパスは、取り込みと kits propose で見つかった中身だけの決まりだと書いた（取り込みと育てるの、道具の本文にできない中身）
  - 起票 I-new-catalog-pr2a-review48-nice の 4 件と I-new-catalog-pr2a-review49-nice の 3 件（読み直しと閉じていないフェンスの、理由の案内と、試験）
- 今回の直しは、上のほかに新しい決まりを足さない約束で行った。確かめの途中で見つけた抜けは起票した
- コードの読み方: PR 2a と PR 2b のコードはまだ無い（この計画の APPROVE の後に書く）。無いことは指摘しない。この worktree の core・internal・cmd・migrations は origin/main（b1592ecb4da7e654a8187355e3a419387df5d2f8。PR 1b まで入っている）と同じ
  - Plan の決まりが書けるかを見るときに読む所: core/catalog.go（ParseTool・CheckCatalog・toolGate）・core/catalog_ops.go・core/table.go（headerBounds と computeFenceMarks）・internal/store/（write.go の writeTx と notices・catalog.go・catalog_ops.go と、その試験）・internal/api/（write.go・openapi.json）・cmd/issuehub/（write.go・catalog.go）・migrations/
  - これは計画レビューで、判定するのは Plan。コードの品質の指摘は出さない
- 20 回目の後の Claude Code の計画レビュー: 49 回目 R-new16-agent-catalog-plan-review（対象版 1fe14a3017ec233a57065b26c180522cf1c20f95）が APPROVE・NICE-TO-HAVE 6、50 回目 R-new18-agent-catalog-plan-review（対象版 c92e856a5a233311fad6566abecf2af1285ef3df）が APPROVE・NICE-TO-HAVE 4。50 回目の 4 件は起票し、本文は変えていない。c92e856a5a233311fad6566abecf2af1285ef3df からこの対象版までの P-0005 の差は、系譜の生成行・判断ログの行・進捗表の計画の行だけ
- 分かっている残り（起票済み。重ねて挙げず、直し方か重さの見立てが誤っていれば書く）:
  - 50 回目の N1〜N3: I-new-catalog-pr2a-review50-nice（表の節の中で閉じていないフェンスの、案内の文の足りない所・試験の抜け 2 件）
  - 50 回目の N4: I-new-catalog-hook-key-no-command。command の無いフックの登録は、中身が違っても同じ鍵になり、一緒に入れられない。ai_edu の今の登録はどれも command なので当たらない。鍵で比べる検査を書く前に決める
  - 49 回目の N4・N5: I-new-catalog-lineage-end-cr と I-new-catalog-kit-unread-rows
  - 前からの残り: I-new-catalog-line-diff-size・I-new-catalog-tool-section-in-text・I-new-catalog-proposal-diff-view
- 閉じた指摘と、起票済みの項目は蒸し返さない。同じ指摘を BLOCKER として出すのは、閉じ方が誤っていて実装か検証が進まないときだけ
- 人の決定: R-0344 の依頼の節に挙げたものと、D136 から後ろのうち Plan の判断ログにあるもの。決定そのものは指摘しない。D154 で人が選んだのは、2 つの候補が同じ所を変えていたら、自動で合わせず、人が見てから採る形。決定で書いた本文が閉じているか・食い違わないかは見る
- 材料: 設計の正本 outputs/plans/P-0001-extract-issueflow.md（世代・書き込み・操作の ID・操作の口・応答の照らし・API の決まり・migration の決まり）・HANDOVER.md・CLAUDE.md・outputs/issues/I-0217-catalog-pr1b-review-nice.md と、上のコード
- とくに見てほしいこと:
  1. 20 回目の B1 が閉じたか。PR 1b の検査を通って作れた道具（採用と廃止）で、ID・改訂の続き・構成の固定を保ったまま、状態と範囲を変えられ、直した候補を採れ、固定した改訂を読めるか。PR 2a と PR 2b で足すもののせいで進む道が無くなる組が残っていれば、その文書と操作を書く
  2. 前からある分は断らない、の決まりが 1 つに決まるか。数えるもの（読めない行・同じ鍵の登録）・何と比べるか（作る・全文の更新・状態と範囲の操作・候補の骨組み・採った後の書き込み・付け替え）・知らせの出し方が、本文と試験で合うか。新しく書く読めない行が、断りも知らせも無いまま通る組が無いか
  3. N2 の文が、今の headerBounds と作成日時を差し込む処理の動きと合うか
  4. 外した決まり（ヘッダ表の見出しの形・ヘッダ表より前のフェンスの行をいつも断る・同じ鍵の行は 2 つ以上無い）を前提にした記述が、本文・試験・検証・起票に残っていないか
  5. 足した試験が、決まりどおりの実装を落とさず、決まりを入れ忘れた実装を落とすか（上の分かっている残りのほかに）
- 保存先: /home/sdt_op/issuehub-agent-catalog/outputs/reviews/R-new17-agent-catalog-plan-review.md（このファイル。ヘッダの作成日時を今の JST に書き換え、この依頼の節の後ろに outputs/reviews/_template.md の残りの節（判定・指摘事項・妥当性レビュー・過去事例からの教訓・検証・フォローアップ）を足す。系譜とヘッダのほかの欄と依頼の節は変えない。仮の名前のまま、番号は振らない）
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
| 最終判定 | NEEDS WORK | ヘッダの余分なセルを持つ道具の扱いを本文と試験で決めてから、PR 2a に着手できる |
| Plan 判定 | NEEDS WORK | Claude Code 作成の P-0005、対象版 c537dad0defab6932b09b3cb8573b63758439720 の Codex 計画レビュー 21 回目。BLOCKER 1 件、NICE-TO-HAVE 1 件 |
| 実装判定 | N/A | 計画レビュー |
| 記録整理 | FOLLOW-UP | 先行フェンスの説明を現行の探索順に合わせる |

## 指摘事項

| 重大度 | ファイル / 領域 | 指摘 | 推奨修正 |
|---|---|---|---|
| [BLOCKER] B1 | [P-0005「読めない行」](../plans/P-0005-agent-catalog.md#L257)・[PR 2a の自動テスト](../plans/P-0005-agent-catalog.md#L622) | ヘッダ表のデータ行の余分なセルを、「前からある分」としてどう扱うか決まっていない。列挙どおりに数えると、セル超過は変数・依存・登録の表だけが対象で、ヘッダの `\| 状態 \| 採用 \| 注記 \|` のような行は表の中にあるため、新規作成でも断りも知らせも出ない。ヘッダの余分なセルも行全体の字で数えると、PR 1b で作れたこの `採用` の道具の `tool-state` は、注記を残して値だけを `試用` に変えても、新しい行として 422 になる。`範囲` の行も同じ。人が `状態` の変更と注記の削除を一度の全文更新で送ると既存の門で 409 `use_proposal` になり、候補の採用はこれらのヘッダセルを持ち込まない。構成に固定したまま、状態を外してから本文を直す手順が成立しない。 [PR 1b の試験](../../internal/store/catalog_ops_test.go#L381) | ヘッダの余分なセルをどこで検出し、何と照合するかを明記する。例えば、データ行のキーごとに、パーサーが読む先頭の 2 セルの後ろにある非空の余分なセルを比較すれば、値の変更は通り、余りを新たに書く操作は検出できる。ヘッダ見出しの列数に依存させない。PR 1b で保存した `採用`・`廃止` の固定済み改訂で、状態・範囲の操作と知らせ、`試用` での修正、同じ ID・改訂の続き・固定改訂の読み取りを確認する。今までは作れた余り付きの文書を使う既存試験は、旧改訂を用意する形で状態操作と人の門の検証を維持する。 |
| [NICE-TO-HAVE] N1 | [P-0005「道具の持ち方」](../plans/P-0005-agent-catalog.md#L259)・[先行フェンスの試験](../plans/P-0005-agent-catalog.md#L622) | 例示に `## 例` だけが先にある組は、記載と試験どおり「ヘッダ表が無い」になる。同じフェンスで、必要な項目の表の**後ろ**に `## 例` があると、`headerBounds` はその見出しまでにある表を選ぶ。`作成日時` を省くとフェンス内の表に補われ、PR 1b の検査を通る。PR 2a で後ろの本物の表を増分として断る経路と、そもそも表が見つからずに断る経路の説明が重なる。また、追加のパイプ行を探す範囲まで生の見出しで打ち切ると、正常なヘッダの後のフェンス内に `## 例`、フェンスを閉じた後に第 2 の表がある組を見落とす。 [headerBounds](../../core/table.go#L291) · [EnsureCreatedAt](../../core/templates.go#L87) | 共通処理では最初の生のレベル 2〜6 の見出しより前を探し、そこに表がある場合は使うと書く。追加のパイプ行は文書の最初のフェンス外の `## ` 節まで調べると明記し、項目のそろった表がフェンス内の見出しより先にある組と、閉じた後の第 2 表を検出する組を試験に足す。 |

## 妥当性レビュー

- 20 回目 B1 の直接の例は閉じた。ヘッダの見出しを `項目・値` に固定する決まりが外れ、`TestToolOpsHeadingNamedAsField` の見出しを残したまま状態・範囲を変えられる。候補の組み立てでも最新の見出しを保てる。今回の B1 は見出しの字によらず、**操作が書き換えるデータ行そのもの**に余分なセルがある場合。 [I-0217 の対応](../issues/I-0217-catalog-pr1b-review-nice.md#L28) · [20 回目 B1](R-new15-agent-catalog-plan-review.md#指摘事項)
- 節の読めない行は節と行の字ごとの件数、同じ鍵の登録は鍵ごとの件数で増分を判定する。作成は空、直接更新と状態・範囲操作は直前の改訂、候補の骨組みは元の改訂、採って新しい改訂を書き込む時点では組み立て後の文書と最新を比較する。採るときの知らせも組み立て後の文書から出す。元にあった行を最新で直した例と、元に無く最新にある行を残す例は、比較元と知らせの取得元を取り違える実装を区別できる。付け替えは候補の骨組みを元と比べ、組み立てた候補は最新を新しい元にして検査結果を保存する。食い違った部分の表の誤りは、読み直しで部分が変わらなければ検査の結果と印に残る。D154 の手順で、人が両側を見て直せる。 [候補の検査結果と付け替え](../plans/P-0005-agent-catalog.md#L359)
- 旧改訂の同じ鍵の登録は、道具内では増加しない限り通知し、構成内の道具間の重なりは固定改訂を使って検査する。構成に重なりがあれば、一度の全文更新で必要な分を外せる。PR 2b の見出しに戻せないパスの制限は取り込みと `kits propose` の文書生成に掛かるため、本文から既に読めるパスを持つ道具の状態・範囲操作まで制限しない。候補の検査を読む口と固定改訂を読む口の役割も分かれている。 [道具の検査](../plans/P-0005-agent-catalog.md#L255) · [取り込みと育てる](../plans/P-0005-agent-catalog.md#L303)
- 20 回目 N1 は末尾 CR の起票に経路と直し方があり、全文更新で復旧できる。N2 のもとの再現例と、フェンスをヘッダの後ろへ移す対照例は現行の読み方と合う。上の N1 は表と見出しが同じ先行フェンスにある場合と、追加の表を調べる範囲に限る。対象起票の対応欄と判断ログを照合した。見出し固定の案、先行フェンスのパイプ行を一律に断る記述、道具内の同じ鍵の一律拒否は、過去の案・経緯に残っている。現行の書き出しで同じ鍵の登録を断る決まりはそのまま適用される。 [末尾 CR の起票](../issues/I-new-catalog-lineage-end-cr.md) · [登録の重なりの起票](../issues/I-new-catalog-registration-key-old-tools.md)
- 目的、対象外、PR 2a と 2b の境界、検証、リスク、判断ログ、進捗が揃っている。候補の検査結果と最新改訂の組は、プロジェクトの行ロックの中で候補と一緒に保存できる。REST・CLI の応答の照合、世代・保存済み `opId`・凍結の順、採用で道具の改訂が進む場合のプロジェクトの版、migration の順を P-0001 と照合した。 [P-0001 の書き込み](../plans/P-0001-extract-issueflow.md#L519) · [P-0005 の実装計画](../plans/P-0005-agent-catalog.md#L597)

## 過去事例からの教訓

- PR 1b では、`状態`・`範囲` の余分なセルを人の門で比較し、専用の操作ではそのセルを保存することを試験で固定した。読めない部分の検査を追加する際も、値を編集する操作と、余るセルを新しく書く操作を区別する必要がある。49 回目が構成の `kit-value`・`kit-pin` で確認したのと同じ比較上の境界が道具自身にもある。 [PR 1b の試験](../../internal/store/catalog_ops_test.go#L381) · [49 回目 N5](R-new16-agent-catalog-plan-review.md#指摘事項)
- 19 回目はヘッダの後のフェンス内の例示を通す条件を固定した。今回の追加判定では、ヘッダ表を選ぶ共通処理と、追加の表を探す範囲をそれぞれ確かめると、例示を許したまま読めない表を検出できる。ai_edu の P-0012 の撤回理由はインターネット越しの DB 接続という前提で、今回の道具と候補の検査には重ならない。 [19 回目のレビュー](R-new12-agent-catalog-plan-review.md)

## 検証

- [x] 対象版が HEAD の祖先で、対象版から HEAD までのファイル差分が依頼ファイル 1 件であることを先に確認した。Plan と指定起票 7 件を対象版に照合した。
- [x] 20 回目の対象版からの差、49・50 回目の記録と対象起票、Plan の本文・試験・検証・判断ログ・進捗を照合した。50 回目の対象版から先の Plan の差は、系譜・判断ログ・計画の進捗行。
- [x] `core`・`internal`・`cmd`・`migrations` に指定の PR 1b 基準版からの差が無いことを確認した。読み取り、書き込み、エラーと知らせ、候補で再利用する版と世代の経路を確認した。
- [x] 一時ディレクトリの Go プログラムで PR 1b の `ParseTool`・`SetToolState`・`SetToolScope`・`CheckCatalog`・`EnsureCreatedAt` を呼んだ。余り付きの道具は所見 0 件、状態・範囲の操作は余りを残して成功、`採用` から外すのと余りを除くのを同時に行う全文更新は 409 `use_proposal`。先行フェンスに見出しだけを置くとヘッダが見つからず、表をその見出しより先に置くとフェンス内に作成日時が補われ所見 0 件だった。状態操作後の 422 は、確認した出力に行全体で比較する案を当てた結果。
- [x] このレビューは静的照合と DB を使わない中核の確認で行った。DB 試験、ネットワーク接続、採番、同期、git への書き込みは未実施。

## フォローアップ

- [ ] B1 のヘッダの比較単位と既存データの試験を Plan に反映し、その対象版を計画レビューに戻す。
- [ ] N1 の探索順と追加の表の検査範囲を記載し、試験に反映する。

## 対応

- 2026-12-25 書いた側（Claude Code）: 読めない行の検査からヘッダ表の側を全部外し、`## 変数`・`## 依存`・`## 登録` の 3 つの節だけにした。推奨の比べ方（B1）と探す範囲（N1）は足していない。19 回目の B2・20 回目の B1 と今回の B1 は、どれも書いた側が 18 回目の B2 から広げたヘッダ表の側の検査から出たため
  - B1: ヘッダ表のデータ行の余分なセルは、新しく書いても前からあっても、PR 1b の動きのまま（断りも知らせも無い）。状態と範囲の操作は、余りを残して値を変えられる。main の試験 `TestAdoptedToolExtraCells` は変えない
  - N1: ヘッダ表より前のフェンスの説明と試験を消した。2 つ目のヘッダ表を探す決まりも無くなった
  - ヘッダ表の側で黙って読まれない形と、検査を足すと直せなくなる道具は、I-new-catalog-header-unread-rows（P3）にまとめた

verdict: NEEDS WORK
