# Review: 道具の棚（P-0005）PR 1b のコードレビュー（Codex・4 回目）

| 項目 | 値 |
|---|---|
| レビュー ID | agent-catalog-pr1b-codex-code-review-4-cef0f056 |
| 作成日時 | 2026-12-24 14:09 JST |
| レビュアー | Codex |
| ブランチ | `feature/agent-catalog-pr-1b` |
| 対象版 | cef0f0567e73005b3731ba72dd48196f7f1928b4 |
| 関連 PR | TBD |
| レビュー種別 | 実装 |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0005 | PR 1b |

## 依頼

```text
コードレビューをしてください（P-0005 の PR 1b の Codex のコードレビュー 4 回目。実装は Claude Code。3 回目（R-new8-agent-catalog-pr1b-code-review・NEEDS WORK・BLOCKER 1・NICE-TO-HAVE 2・対象版 f62ac5bbab67f133cea437e7fabf9b6c22fc6de8）の B1・N1・N2 を直した。直しはこの 3 件と、起票していた試験の行 1 つだけに絞った。マージ前の最後の APPROVE は実装者と別の製品が出すので、このレビューがそれに当たる）。

- 作業ディレクトリ: /home/sdt_op/issuehub-agent-catalog（git worktree・ブランチ feature/agent-catalog-pr-1b）。/home/sdt_op/issuehub（本体）と /home/sdt_op/ai_edu は読むだけ
- 手順と観点は /home/sdt_op/issuehub-agent-catalog/.claude/commands/issue-code-review.md に従う（Gitea・develop・pnpm verify の記述は、このリポジトリ（GitHub・main・Go）に読み替える。test-history-audit のスクリプトはこのリポジトリに無いので、足したテストが消したものを否定で固定していないかは目で見る）
- 対象版: cef0f0567e73005b3731ba72dd48196f7f1928b4（コードを最後に変えた commit）。読む前に、git -C /home/sdt_op/issuehub-agent-catalog -c core.quotepath=off diff --no-renames --name-only cef0f0567e73005b3731ba72dd48196f7f1928b4 HEAD の全行が outputs/ で始まることを確かめる（その後の commit は記録だけ。番号を振る commit と PR 番号を書く commit を含む。違えば読まずにその旨だけを返す）
- 重点の差分（3 回目の対象版からの差）: git -C /home/sdt_op/issuehub-agent-catalog diff f62ac5bbab67f133cea437e7fabf9b6c22fc6de8 cef0f0567e73005b3731ba72dd48196f7f1928b4 -- . :(exclude)outputs （5 ファイル。コードの commit は cef0f0567e73005b3731ba72dd48196f7f1928b4 の 1 つで、試験でないファイルは core/catalog_ops.go だけ）
- PR 1b の全体の差分: git -C /home/sdt_op/issuehub-agent-catalog diff 3c57d65896c4f4473fac10ed911ca7381b05a822 cef0f0567e73005b3731ba72dd48196f7f1928b4 -- . :(exclude)outputs （3c57d65896c4f4473fac10ed911ca7381b05a822 は origin/main の先頭。HEAD の祖先ではないが、分岐元 220c9437fbea16afe985021061cbc53ea7e61bdc と中身は同じなので、2 つの版の差として読む）
- Plan: outputs/plans/P-0005-agent-catalog.md（計画レビューは Codex 16 回目が APPROVE。R-new11-agent-catalog-plan-review）。PR 1b の範囲と自動テストは実装計画の「2. PR 1b」、設計は「主体 ID」「人の門」「操作の口と API とコマンド」（「値の変わらない操作」と「base と null」を含む）「表（migration）」、決定は判断ログの D124・D128〜D130・D132〜D136・D138・D139（この直しで Plan の設計・実装計画・検証の本文は変えていない）。書き込みの手順・世代・操作の ID・token・API の決まりの正本は outputs/plans/P-0001-extract-issueflow.md
- 3 回目の指摘に対して変えた所（中身の説明は R-new8-agent-catalog-pr1b-code-review の「対応」の節。書いた側の説明なので、判定の根拠にはせずに手がかりとして使う）:
  - B1（閉じていないフェンスの中の末尾の空白の行が、節を足した後にフェンスの外へ出る）: core/catalog_ops.go の insertCatalogRow が、末尾の空白の行を飛ばす前に、本文がフェンスの中で終わるかを unclosedFence で見る。中で終わるなら、末尾の空白の行も含めた本文の全部の後ろでフェンスを閉じ、その後ろに節を足す。閉じている本文とフェンスの無い本文は、今までどおり末尾の空白の行の手前に足す。試験は core/catalog_ops_test.go の TestKitOpsKeepUnclosedFence（末尾 12 通り・本文 4 通り・操作 4 通りと、閉じた本文の正確な期待値）・internal/store/catalog_ops_test.go の TestKitOpsUnclosedFence
  - N1（短い行の kit-pin が、照合のために足した空のセルを保存する）: core/catalog_ops.go の editCatalogRow が、元の行のセルの数を超える末尾の空のセルを書かない。試験は core/catalog_ops_test.go の TestKitOpsKeepShortRows
  - N2（コマンドの断りの試験の不足）: cmd/issuehub/catalog_cmd_test.go の TestCatalogCommands の断りの表に、tools scope の改訂の省略（422 invalid）と古い改訂（409 tool_changed）、明示した違う世代を送る 5 つの操作（409 generation_mismatch）を足し、断りの前後の版の一覧と、道具 2 つと構成の本文・改訂・世代を比べる
  - 起票していた、余りのセルの中の空白を変える更新が人の門で止まる組を core/catalog_test.go の TestCatalogAdoptedFieldRows に足した
- とくに見てほしいこと:
  1. 3 回目（R-new8-agent-catalog-pr1b-code-review）の B1・N1・N2 が閉じたか。1 件ずつ、指摘した壊れ方が今のコードと試験でどうなるかを自分で確かめて、根拠の行と一緒に書く。B1 は、末尾が空行・空白だけの行・U+00A0 の行・改行なし・CR・CRLF と LF の混在のとき、kit-add と kit-value の後も、元の行のバイト列が全部そのままの順で残り、元のフェンスの中の行が中にあり、足した節が外にあること。N1 は、短い行への kit-pin と kit-value が、変えるセルのほかの列数と値を保つこと
  2. フェンスの開いていない構成（フェンスが閉じている本文と、フェンスの無い本文）の結果が、3 回目の対象版 f62ac5bbab67f133cea437e7fabf9b6c22fc6de8 から変わっていないか。違ってよいのは、N1 の短い行への操作だけ
  3. 直しが、書き込みの検査・値の変わらない操作の判定（同じ値なら版も改訂も足さない）・人の門・余りのセルを保つ動きを変えていないか
  4. 足した試験が、直す前の実装で落ちる形になっているか。N2 の組と、余りのセルの空白の組は、直す前でも通る（今までも正しく動いていた所の試験）ので、壊した実装で落ちるかを見る。PR 1b の自動テストの列挙に、試験の無いものが残っていないか
- これまでのレビュー:
  - Codex の 1 回目 R-new2-agent-catalog-pr1b-code-review（対象版 9dfe45ca35957c95e963dedbd0d1d30a7b70f39c・BLOCKED・BLOCKER 4。4 件とも 2 回目で解消と判定された）
  - Codex の 2 回目 R-new5-agent-catalog-pr1b-code-review（対象版 f4ce949696b92d7d1bbb6bfb52e3a9f60d33a7f8・NEEDS WORK・BLOCKER 1・NICE-TO-HAVE 1。2 件とも 3 回目で解消と判定された）
  - Codex の 3 回目 R-new8-agent-catalog-pr1b-code-review（上のとおり）
  - Claude Code の 1 回目から 3 回目 R-new-agent-catalog-pr1b-code-review・R-new3-agent-catalog-pr1b-code-review・R-new4-agent-catalog-pr1b-code-review
  - Claude Code の 4 回目 R-new6-agent-catalog-pr1b-code-review（対象版 bf79873bd3b46f3cca82a503213d78dc8410bd42・APPROVE・NICE-TO-HAVE 1。6b094fb54599c41b99352d9833206916d7baf62e で直した）
  - Claude Code の 5 回目 R-new7-agent-catalog-pr1b-code-review（対象版 6b094fb54599c41b99352d9833206916d7baf62e・APPROVE・NICE-TO-HAVE 1。f62ac5bbab67f133cea437e7fabf9b6c22fc6de8 で直した）
  - Claude Code の 6 回目 R-new9-agent-catalog-pr1b-code-review（対象版 f62ac5bbab67f133cea437e7fabf9b6c22fc6de8・APPROVE・NICE-TO-HAVE 1。このレビューの対象版で試験を足した）
  - Claude Code の 7 回目 R-new10-agent-catalog-pr1b-code-review（対象版はこのレビューと同じ・APPROVE・指摘なし）
- 起票済みの項目は、要件の未達か実害があるときだけ BLOCKER として出す: outputs/issues/ の I-new-catalog-gate-adopted-slug（採用の道具の slug だけの更新が token で通る。main から同じ動きで、Plan に決まりが無い）・I-new-catalog-pr1b-review-nice（残りは 5 の Gitea の組織名だけ）・I-new-catalog-d133-review-nice（Plan の字面と、PR 2・PR 4 の前に決めること）・I-new-catalog-same-body-update（汎用の書く口に同じ本文を送ったときの改訂）・I-0144（応答に opId が無い）・I-0072（ほかの口の null）・I-0019・I-0047（時間を測る試験）
- 人の決定（D116〜D136・D138・D139。Plan の判断ログ）そのものは指摘しない。migrations/0005_principals.sql は人が読んで確かめた版（D136）で、1 回目の対象版から変えていない。変える必要があると分かったら、その理由を指摘として書く
- 範囲の外: PR 2 から PR 5（tools import・改訂の候補・書き出し・棚の画面・評価の指標）。PR 1b に無いことは指摘しない
- 実装者が流した検査: gofmt・go build・go vet は指摘なし。全パッケージの試験（DB あり・キャッシュなし）は、対象版で全部成功（ai_edu の clone の環境変数が要る store の 3 本は飛ばした）。時間を測る試験は単独で流し、TestCodeRangesFastOnBlockStarts は 5 回とも成功（13.3 秒から 14.1 秒）、TestLargeUpdateIsLinear も成功。直す前の実装では TestKitOpsKeepUnclosedFence・TestKitOpsKeepShortRows・TestKitOpsUnclosedFence が落ちる。3 回目の対象版との比べは、乱数で作った構成の約 8.5 万件に 5 つの操作を流し、フェンスが閉じている本文の結果は、N1 の短い行への操作のほかは同じだった。DB を使う試験は流さなくてよい（使える環境が無ければ、その旨を書く）
- 保存先: /home/sdt_op/issuehub-agent-catalog/outputs/reviews/R-new11-agent-catalog-pr1b-code-review.md（このファイル）。ヘッダの作成日時を今の JST に書き換え、この依頼の節の後ろに outputs/reviews/_template.md の残りの節を足す。系譜とヘッダのほかの欄と依頼の節は変えない。仮の名前のまま、番号は振らない
- 書いてよいのは保存先のこのファイルだけ。ほかのファイルを変更・作成・削除しない。git の commit・push をしない。git の書き込みをしない。pnpm issueflow sync・assign を流さない。ネットワークに出ない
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
| 最終判定 | NEEDS WORK | BLOCKER 1 件、NICE-TO-HAVE 1 件 |
| Plan 判定 | N/A | P-0005 と P-0001 を実装と試験の照合に使用 |
| 実装判定 | NEEDS WORK | 節の追加でフェンス内の末尾行が閉じフェンスに変わる場合がある |
| 記録整理 | OK | PR 1b の範囲と判断ログを照合 |

## 指摘事項

| 重大度 | ファイル / 領域 | 指摘 | 推奨修正 |
|---|---|---|---|
| [BLOCKER] B1 残り | [core/catalog_ops.go:225](../../core/catalog_ops.go#L225) | LF の構成で、ヘッダ表の後ろが Go 文字列で `"\n~~~text\n控え\n~~~\r"` の場合、元の本文の最後の行はフェンス内のデータ行。行を分ける処理は末尾の単独 CR を行の中身に残し、フェンスの読み手は CR を含む記号列を閉じ行と認めない。ところが `unclosedFence` は先に LF をつないで読み直すため、末尾の CR が CRLF に取り込まれ、既存の行が閉じフェンスに変わる。`kit-add` と `kit-value` はともに成功し、元の本文はバイト列の接頭辞として残るが、保存後にコードブロックを読むと最後のデータ行が失われる。f62ac5bb にも残っていた境界。 [行の分割](../../core/jsstr.go#L54)・[フェンスの判定](../../core/table.go#L24) | 元の行分割でデータと判定した末尾の CR を、節の追加後もデータとして読み取れる区切りを足し、別の行でフェンスを閉じる。たとえばこの組では LF の代わりに CRLF を足せば、元の CR はデータに残る。両操作について、操作前後で元の行の印と中身を照合する。 |
| [NICE-TO-HAVE] N3 | [cmd/issuehub/catalog_cmd_test.go:181](../../cmd/issuehub/catalog_cmd_test.go#L181) | PR 1b の試験一覧にある素の token での `tools delete` のうち、改訂の省略・古い改訂・構成が使用中である場合の 2 理由は store で判定を固定している。CLI では古い改訂と使用中の 2 理由を `--as` で確かめており、素の token での HTTP 経路のこれら 3 組は直接固定していない。 [store の試験](../../internal/store/catalog_ops_test.go#L140)・[管理コマンドの試験](../../cmd/issuehub/catalog_cmd_test.go#L247) | CLI の拒否表に素の token で改訂を省いた削除、古い改訂での削除、構成に入っている候補または試用の道具の削除を足す。使用中の組は 422 と両方の理由を照合する。 |

## Plan レビュー

- 主体 ID・人の門・操作の口と API とコマンド・migration・PR 1b の自動テストを照合した。D124・D128〜D130・D132〜D136・D138・D139 と、P-0001 の権限・世代・操作 ID・書き込み順を実装の判定に用いた。 [P-0005 の設計](../plans/P-0005-agent-catalog.md#設計)・[PR 1b](../plans/P-0005-agent-catalog.md#実装計画)・[P-0001 の書き込み](../plans/P-0001-extract-issueflow.md#書き込み)

## 実装レビュー

### 前回の指摘

- **B1 は前回の再現例を解消。末尾の CR の境界が残る。** 元の U+00A0 の行、空行、空白だけの行は末尾の空白を飛ばす前に挿入先を決めることで、フェンスの内側に残る。末尾が改行付きなら行分割で生じた最後の空要素の手前、改行なしなら最後の行の後ろで閉じる。追加試験は 12 種の末尾と 4 種の本文に対し、`kit-add` と `kit-value` の単独および両順を通し、元の本文とのバイト単位の接頭辞、元の行の印、新しい節をパーサーが読めることを照合する。行の分割・挿入・フェンス判定をメモリ上で再現すると、単独の 96 組は対象版ですべて成立し、旧版では 72 組で失敗した。元の U+00A0 の行がある store の試験も、旧版の出力では接頭辞に一致せず落ちる。回帰試験の CR は通常のデータ行または開き行の末尾に付く。閉じ行に見えるデータの末尾に CR がある組は指摘欄のとおり。従来の `TestKitOpsMakeSections` にその形はあるが、操作成功と行・値の件数を見ており、以前のデータ行の印を照合していない。 [挿入](../../core/catalog_ops.go#L204)・[core の回帰試験](../../core/catalog_ops_test.go#L140)・[CR の既存試験](../../core/catalog_ops_test.go#L101)・[store の回帰試験](../../internal/store/catalog_ops_test.go#L455)
- **N1 解消。** 読むときの空セル補完を値の比較と読み直しに使い、保存時には元の列数を超えた末尾の空セルだけを外す。`kit-pin` では 2 列の行は 2 列のまま、日付や明示した空欄がある 3 列の行はその値と列数を保持する。旧版はこの 3 組すべてで余分な空欄を書き、本文一致の検査に落ちる。`kit-value` は 1 列の行に変更対象の値の列を 1 つだけ足し、2 列なら値だけ変える。この 2 組は旧版でも成立する。双方とも同値なら元の本文を返し、元からある余りのセルは空欄も保持する。 [照合と保存](../../core/catalog_ops.go#L145)・[短い行の試験](../../core/catalog_ops_test.go#L297)・[余りのセルの試験](../../core/catalog_ops_test.go#L325)
- **N2 解消。** `tools scope` の改訂省略は 422 `invalid`、改訂 2 の道具に改訂 1 を渡すと 409 `tool_changed`。異なる世代を明示する 5 操作は 409 `generation_mismatch` を要求する。いずれも終了コード 2 と標準出力が空であることを検査し、前後の版一覧・道具 2 件と構成の本文・改訂・世代を照合する。仮に CLI が世代を捨てれば 422 `generation_required`、現世代に差し替えれば後続の検査か成功へ進むので、どちらも新しい期待値に落ちる。旧改訂を現改訂に丸めると範囲変更は人の門に進み、改訂省略時に現在値を補っても同じく 403 になり、期待する 409 または 422 に一致しない。この失敗経路は引数から書き込みまでを読んで確認した。 [CLI の試験](../../cmd/issuehub/catalog_cmd_test.go#L168)・[試験の拒否判定](../../cmd/issuehub/users_test.go#L26)・[CLI の要求](../../cmd/issuehub/catalog.go#L108)・[store の改訂検査](../../internal/store/catalog_ops.go#L53)・[世代の照合](../../internal/store/write.go#L322)

### 変更範囲と既存の挙動

- フェンスが閉じている本文とフェンスのない本文では、末尾の空白を飛ばす位置も挿入する行も同じ。旧版の空行と節の別々の挿入は、同じ改行を使うため一括挿入と等価。LF・CRLF・混在・末尾改行なしを含む 18,312 組の末尾挿入をメモリ上で比較し一致した。既存の節や表へ足す経路と行を外す経路は差分上も同じ。既存行を変更した際の差は N1 の補完された空セルに限られる。 [挿入](../../core/catalog_ops.go#L188)・[行の追加と削除](../../core/jsstr.go#L103)・[既存の節追加試験](../../core/catalog_ops_test.go#L80)
- 書き込みでは、プロジェクトをロックして主体の権限・世代・保存済み操作 ID・凍結を照合し、道具の改訂を照合した後に本文を編集する。同値の判定は行の保存より前にあり、本文が同じなら今の版・世代・改訂と空の `records` を返す。予行では結果を保存せず、実行で操作 ID があれば再送用の結果だけを保存する。本文が変わる場合は共通の検査と確定を通る。権限・人の門・構成の参照と入れ先の検査の経路に重点差分はない。 [操作と本文比較](../../internal/store/catalog_ops.go#L24)・[書き込み順と同値応答](../../internal/store/write.go#L313)・[共通検査](../../internal/store/catalog.go#L16)・[同値の試験](../../internal/store/catalog_same_test.go#L59)
- D139 の余りのセルは前後の空白を除いたセル値と行末が比較に残る。追加の 2 組は `甲 乙` と `甲  乙`、`甲 乙` と `甲乙` を比べ、token で 403 `human_required`、人で 409 `use_proposal` を要求する。連続する内部空白を一つにそろえる変更なら前者、内部空白を消す変更なら両方の比較が等しくなり、対象の期待値を満たさないことを照合した。書き込みを許す表の揃え方と、余りのセルを保った専用操作も既存試験で固定されている。 [比較値](../../core/catalog.go#L414)・[判定](../../core/catalog.go#L873)・[空白の試験](../../core/catalog_test.go#L365)・[書き込みの試験](../../internal/store/catalog_ops_test.go#L381)

### PR 1b の自動テスト

- 世代と改訂の省略・不一致、プロジェクト再作成、対象外プロジェクト、同じ道具の再追加、採用前・廃止後の固定、削除の参照検査、`base` と `null` に対応するケースを確認した。再作成後の記録と版は store、管理コマンドの実際の再作成と権限の付け直しは CLI で確認する。削除の一部で CLI の直接の照合がない点は N3。 [操作](../../internal/store/catalog_ops_test.go#L70)・[再作成](../../internal/store/catalog_ops_test.go#L288)・[管理コマンド](../../cmd/issuehub/catalog_cmd_test.go#L353)・[base と null](../../internal/api/catalog_pins_test.go#L267)
- D133 の本文・版・改訂・遅れ、権限に関わる状態・同値でも断る場合・予行・再送、CLI の送信回数と応答照合を確認した。`/pins` は CLI の 1 回の読み、API の版指定と 404・410・422、読みの途中で書き込みを挟む 2 組に対応する。 [store の同値](../../internal/store/catalog_same_test.go#L59)・[REST の同値](../../internal/api/catalog_pins_test.go#L353)・[CLI の同値](../../cmd/issuehub/catalog_cmd_test.go#L127)・[CLI の再送](../../cmd/issuehub/write_test.go#L500)・[版と遅れ](../../internal/api/catalog_pins_test.go#L95)・[同一スナップショット](../../internal/api/catalog_pins_test.go#L173)
- REST と MCP の T/K 作成・許可する種類と入力検査・主体による門の判定、代理の token と権限の取消・管理コマンドと履歴、構成の入れ先の作成・更新・重複・競合・既存重複の扱いを照合した。今回の追加試験の否定条件は現行の入力検査と人の門の拒否を照合する。 [API の作成](../../internal/api/catalog_test.go#L186)・[OpenAPI の列挙](../../internal/api/api_test.go)・[人の門](../../internal/api/catalog_test.go#L276)・[主体と履歴](../../cmd/issuehub/catalog_cmd_test.go#L229)・[主体試験](../../internal/store/principal_test.go#L41)・[入れ先の試験](../../internal/store/catalog_test.go#L867)・[records push](../../cmd/issuehub/catalog_test.go#L113)

### 運用・インフラ

- migration 0005 の差分は主体を持たない既存行を NULL のまま許す列と制約。D136 および Codex の第 1 回対象版からファイルの差分はなく、既存データへの適用と drop の試験がある。権限の付与・取消と書き込みは同じプロジェクト行のロックで順序づける。 [migration](../../migrations/0005_principals.sql)・[既存データの試験](../../internal/store/catalog_test.go#L265)・[drop の試験](../../internal/store/principal_test.go#L191)・[権限の更新](../../internal/store/principal.go#L33)

## 検証

- [x] 読み取り前に対象版と HEAD の差分 6 パスがすべて `outputs/` 配下であることを確認。PR 全体の比較元と分岐元の tree は一致。重点差分 5 ファイル、PR 全体差分 40 ファイル。
- [x] PR 全体の `git diff --check`、変更 Go ファイルの `gofmt -l`、OpenAPI の JSON 構文を確認。追加試験の否定条件を目視で照合した。
- [x] ファイルを作らずに行分割・挿入・フェンス判定を再現し、元の B1 の再現例と、末尾の CR が閉じフェンスを出現させる組を確認した。N1 と余りのセルの比較もメモリ上で照合した。
- [ ] Go のビルド・vet・試験は再実行していない。指定ファイルだけに書き込む条件のため、再現と変更時の試験の失敗はコードの追跡とメモリ上の照合で確認した。DB の `ISSUEHUB_TEST_DATABASE_URL` は未設定。実装者の Go と DB の検査結果は依頼欄に記載。

## フォローアップ

- B1 の末尾 CR の再現例を回帰試験に加え、修正した対象版でコードレビューを取り直す。

verdict: NEEDS WORK

## 対応

- 2026-12-24 実装者（Claude Code）: 2 件とも正しいので直した（701ca87b）。Plan の設計・実装計画・検証の本文と、`migrations/0005_principals.sql` は変えていない
- B1 の残り: 推奨の形（足す改行を選んで、最後の行をデータに保つ）ではなく、人の決定 D141 = a で直し方を切り替えた。行の終わり方ごとに分けると、境界がまた残るため
  - 節を足すときに、閉じていないフェンスを自動で閉じるのをやめた（`core/catalog_ops.go` の `insertCatalogRow`。`unclosedFence` は消した）
  - 行を書いた後に読み直し、書き換えた行のほかの行が、同じ順とバイト列で残り、フェンスの印も前と同じことを確かめる（`keepsOtherLines`）。違えば何も変えずに 422 で断る。`kit-add`・`kit-pin`・`kit-remove`・`kit-value` に共通の `editCatalogRow` の 1 か所に置いた。本文がフェンスの中で終わるなら、断りの文は「本文のフェンスが閉じていないので、閉じてから行う」
  - 指摘の組（最後のデータ行が `~~~` と CR だけで終わる構成）は、`kit-add` も `kit-value` も断る。開く行が CR だけで終わる LF の構成・控えで終わる構成・空白の行で終わる構成も断る
  - 節や表が既にある構成への追加・行の変更・行を外す操作と、値の節を `## 道具` の前に足す操作は、元の行の読みが変わらないので、閉じていないフェンスで終わる構成でも通る。フェンスと関係のない CR で終わる構成も通る
  - 試験: `TestKitOpsRefuseUnclosedFence`・`TestKitOpsBesideOpenFence`・`TestKeepsOtherLines`（core）と、断った後に本文・改訂・版が同じで、フェンスを閉じればやり直せることを見る `TestKitOpsUnclosedFence`（store）。直す前（cef0f056）の実装と、照合や断りの文を壊した実装 11 通りは、どれも core の試験が落とす
  - 前の版との比べ（使い捨て）: 本文の形・フェンスの状態・末尾の改行の組 9,240 と、乱数の構成 約 4.8 万件に 5 つの操作を流した。通った結果は cef0f056 と 1 バイトも違わず、cef0f056 が通して今の版が断るのは、本文がフェンスの中で終わるか、行を足すとフェンスが開く構成に、節を足すときだけ
- N3: `TestCatalogCommands` の断りの表に、素の token の `tools delete` の改訂の省略（422 `invalid`）・古い改訂（409 `tool_changed`）・構成に入っている候補の道具（422 `check_failed` と、道具の側と構成の側の 2 つの理由）を足した。断った後に、版の一覧と、道具と構成の本文・改訂・世代が前と同じことも見る。コマンドは今までも正しく断っていたので、直す前でも通る
