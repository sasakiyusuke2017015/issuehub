# Review: 課題の記録を issuehub の DB だけで持つ Plan の PR 3（コードレビュー・Codex の 5 回目）

| 項目 | 値 |
|---|---|
| レビュー ID | extract-issueflow-codex-code-review-05-b7ff20cc |
| 作成日時 | 2026-12-09 07:19 JST |
| レビュアー | Codex |
| ブランチ | feature/extract-issueflow-pr3 |
| レビュー種別 | 実装 |
| 対象行 | PR 3 |
| 対象版 | b7ff20cc1e646dadfbe63a9872931263137147ed |
| 比較元 | origin/main |
| 関連 PR | #5 |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0001 | PR 3 の再レビュー（Codex の 5 回目）。前回は R-new10-extract-issueflow-code-review（Codex の v4・BLOCKED・対象版 efbf2fa0） |

## 依頼

PR 3 のコードの再レビューをしてください。

- 作業ディレクトリは issuehub のリポジトリで、レビュー対象のブランチ feature/extract-issueflow-pr3 をチェックアウトした worktree です
- 手順と観点は .claude/commands/issue-code-review.md に従ってください（ai_edu から写したルールです。ai_edu の構成（pnpm verify・apps/web・Gitea・develop など）を指す箇所は、このリポジトリ（GitHub・基準のブランチ main）に読み替えてください）
- 対象: outputs/plans/P-0001-extract-issueflow.md の PR 3（実装計画の 3 と PR 3 の自動テスト）。差分は git diff origin/main...HEAD のうち outputs の外です
- 前回のレビューは outputs/reviews/R-new10-extract-issueflow-code-review.md（Codex の v4・BLOCKED・対象版 efbf2fa02b003de0be6be507c4655ac6169d1a01）です。その指摘（B21〜B25）への対応が十分か、対応で新しい穴ができていないかを確かめてください。対応は同じファイルの末尾の「対応」の節にあります。前回の対象版からのコードの差分は git diff efbf2fa02b003de0be6be507c4655ac6169d1a01 HEAD -- . :!outputs で読めます
- 今回は指摘ごとに処理を継ぎ足さず、作りを 3 つ単純にしました。B21〜B25 のうち 4 件は、前の直しで足した込み入った処理から出ていたためです:
  - 置き換え（B22・B25）: {{id}} と {{new:<key>}} を置き換えるのは、その変更のまとまりで作る記録（本文・ヘッダ・系譜。コードの外。解決できない {{new:…}} は 422）だけです。更新する記録（changeset の update・records push・issue-update・操作の口が組み立てた全文）は置き換えず、解決できない語にも数えず、送った文字のまま保存します。前の改訂と比べて語の新旧を推定する処理は全部消しました
  - 改行（B24）: 後からの復元をやめ、core の書き換えはすべて、行の中身と行ごとの元の改行を持つ lineDoc（core/jsstr.go）を通します。操作の書き換えに加え、生成物を取り除く・差し込む書き換え（ステータス・状態・系譜の生成行・回収の表・題名）も通します。触らない行の中身と改行は元のバイト列のまま継ぎます
  - push の後の取り出し直し（B21・B23）: 1 本の流れです。(1) 送った全部の記録の本文と送った版の改訂をそろえる（本文の GET と改訂の一覧のすべてのページの generation を送った結果の世代と照らし、違えば何も書かずに止まる）(2) ファイルを 1 つずつ、置き換える直前に読み直して送った本文と比べ、同じなら置き換え、違えば残す (3) 控えを最後に 1 回書く
  - 消したコード: core の ReplaceAddedPlaceholders・addedPlaceholders・placeholderAt・commonLines・lineLikeness・KeepLineEndings・splitLines・insertLines と、store の Change の raw
- その後に Claude Code の途中のレビューが 1 回ありました（同じ製品のレビューで、最後の APPROVE には数えません）。指摘と、末尾の「対応」の節も読んでください:
  - outputs/reviews/R-new11-extract-issueflow-code-review.md（APPROVE・N27〜N32・対象版 10fef586）。N27〜N32 はすべて直しました（生成物の書き換えも lineDoc に通す・ng-issue の題名をそのまま持つ・records push で置き換えなかった語を知らせる・取り出し直しが止まったら records checkout を案内する・試験の説明・大きな更新の試験の時間の判定）
- Plan が決めておらず、実装で決めた点（Plan の契約に合っているかを見てください）:
  - 新しく書く行の改行: 直前の行の改行にそろえる。先頭に足すときは次の行の改行。改行の無い最後の行の後ろに足すときは、その行に本文で最初に出てくる改行を付け、足した最後の行を改行なしにする。最後の行まで消すと、残った最後の行が消した最後の行の改行を継ぐ（wontdo は末尾に改行が無い起票でも、付ける → 取り消すで元のバイト列に戻る）。系譜の表の行を差し替えるときは、前から同じ位置の行の改行を継ぐ。改行がそろった入力では今までと同じ出力になる（issueflow と同じ出力）
  - 更新の語はそのまま保存する: Plan の「番号」の節の置き換えは作る記録の決まり（作るときの H1 の {{id}}・作る記録どうしの {{new:<key>}}・書き込みの 4）なので、更新には当てない。更新の H1 に {{id}} を書くと、今までどおり見出しの ID の違いで 422。records push は、送った更新の本文のコードの外に語があれば、記録ごとに置き換えていないことを 1 行出す（前の改訂からある語かは見分けない）。更新から同じ変更で作る記録の番号を指す使い方は Plan の fixture・検証の手順・コマンドに無いことを確かめ、2 回の書き込みで行うものとして起票した
  - issue-update の images は起票の ID で書く: 更新なので {{id}} は更新する記録を指さず、{{id}}/… は 422 invalid_image_ref。作る起票（起票の口・ng-issue）の images は今までどおり {{id}} か {{new:issue}}
  - 作る起票の題名: 起票の口（POST /issues・notes promote）と ng-issue のどちらも、題名とヘッダは番号を振った後に書き、置き換えに通さない（人が書いた題名をそのまま持つ）。置き換えるのは本文だけ
  - 取り出し直しとエディタの競り合い: 置き換える直前の比較までしか防げない。比較してから書き込むまでの数行の隙間に保存されると上書きする（ファイルの比較と置き換えを原子的に行う手段が無い）。取り出し直しが途中で止まったときは控えを書かず（送る前のまま）、送った版と records checkout での取り出し直しを誤りの文で案内する（次の push は古い取得版を base に送るので 409 で止まり、黙って上書きはしない）
  - N27: 直した（起票に回していない）。生成物を持つ記録（Plan・起票・フロー・系譜のある Review）も、改行の混ざった本文を送ったとおりの改行で保存して返す
  - 前回までに決めた点は R-new10 の依頼のとおり
- 起票の一覧（どれも outputs/issues/ にあります。直していないことは指摘にしてよいですが、見送りの判断が誤りなら指摘してください）:
  - I-new-write-check-scope: 書き込みが全件を検査していて、Plan の「検査の範囲」と違う。人の判断（2026-12-09）で PR 3 では今の実装のままにした
  - I-new-write-check-files-from-stored-images: 書き込みの検査の Files を、保存済みの画像の対応から引く（PR 4）
  - I-new-reshape-revision-base-conflict: 生成物の行の形だけを書き直した改訂で、base_conflict と計画行の写しの「今の改訂と違う」を起こさない
  - I-new-api-resource-list-read-paths: Plan の「API の決まり」の資源の一覧に、PR 3 で足した読む口 5 つを足す
  - I-new-plan-row-copy-with-images: 画像の参照のある Plan でも、一式の判定を計画行に写す
  - I-new-review-cache-recent-order: Review の解析の控えを、使った順で捨てる
  - I-new-retry-test-head-advanced: 世代だけ変えた再送の試験で、先頭の版を進めてから世代を変える
  - I-new-unchanged-write-keeps-version: 本文が変わらない操作で版を増やさない
  - I-new-plan-command-table-kit-draft: Plan のコマンドの表と「Codex のレビュー」の 4 に、一式の push の --draft を足す
  - I-new-kit-version-tamper-overwrites-draft: 一式の版を、レビュアーの書けない所から決める
  - I-new-update-refers-new-record: 更新する記録から、同じ変更で作る記録の番号を指す（今は 2 回の書き込みで行う。新しく起票した）
  - I-new-placeholder-rewritten-line-ambiguous: 前からある語の行を、同じ所で似ていない行に書き換えたときの語の見分け。作りを変えて語の新旧の推定が無くなったので取り下げた（状態は やらない。過去の Review と判断ログが参照しているのでファイルは残した）
- 検査の流し方: Go は $HOME/sdk/go/bin にあります。go build ./... と go vet ./... と go test -count=1 ./... を流してください。DB を使うテストは環境変数 ISSUEHUB_TEST_DATABASE_URL（DB を作れる利用者の接続先）が無いと飛びます。ai_edu の記録を使うテストは ISSUEHUB_AIEDU_CLONE などが無いと飛びます。sandbox でネットワークが使えず DB に繋げない場合は DB を使うテストが飛ぶので、その旨と、どのテストを流せたかを Review の検証の節に書いてください
- 保存先: outputs/reviews/R-new12-extract-issueflow-code-review.md（この依頼文を書いた下書きです。この依頼の節は残し、判定と指摘を同じファイルに書いてください。仮の名前のまま、番号は振らないでください）
- 対象版: b7ff20cc1e646dadfbe63a9872931263137147ed
- 同じ対象・同じ対象版・同じ種類で、レビュアー欄が Codex の判定付き Review が既にあれば、レビューし直さずに「済み · <既存 Review のパス> · <verdict>」と返し、保存先にも同じ判定を書いてください（判定の表を同じ値で埋め、指摘の欄に「既存 Review <ID> を再利用」、末尾の verdict も同じ値）。レビュアー欄が別の製品（Claude Code など）の Review は、同じ対象版でも済みにせずレビューしてください
- Review はこの保存先のファイルに判定を書いて完了です（「済み」も同じ）。チャットへの返答だけでは完了になりません。最後に保存先に判定があることを確かめてください
- Review のレビュアー欄は Codex と書いてください
- 指摘には下のレビュー方針の [BLOCKER] / [NICE-TO-HAVE] を付け、ファイルの末尾に verdict を 1 行で書いてください
- 書いてよいのは保存先の Review ファイル（下書き）だけです。ほかのファイルは変更・作成・削除しないでください。git の commit もしないでください。pnpm issueflow assign・sync も流さないでください
- コマンドからのネットワークは使えません。PR の画面や GitHub の API ではなく、手元のブランチを見てください

レビュー方針:
- 指摘は [BLOCKER] / [NICE-TO-HAVE] にラベル分けすること。
- [BLOCKER] がなければ verdict は APPROVE。[NICE-TO-HAVE] のみで差し戻さない。
- 現行スタック（Go の標準の HTTP サーバ / PostgreSQL と pgvector / Garage / React と TypeScript の SPA / @ai-education/ui）は変えない前提。
  代替ライブラリや全面的な作り直しは指摘しない（レビューのスコープを絞るための線引きで、これらの設計を優遇する意味ではない）。
- 当 PR で変更されていない既存コードの bad practice は指摘しない。
- Review file 末尾に verdict (APPROVE / NEEDS WORK / BLOCKED) を 1 行で明示すること。

## 判定

| 項目 | 判定 | スコープ / 意味 |
|---|---|---|
| 最終判定 | BLOCKED | push 後の復旧で未送信の編集を失う経路と、記録の作成時の置き換えに問題が残る |
| Plan 判定 | N/A | P-0001 の実装計画 3 と PR 3 の自動テストを契約として照合 |
| 実装判定 | BLOCKED | B26〜B28 |
| 記録整理 | FOLLOW-UP | 資源一覧と一式のコマンド表の差は既存の起票で扱う |

## 指摘事項

| 重大度 | ファイル / 領域 | 指摘 | 推奨修正 |
|---|---|---|---|
| [BLOCKER] HIGH B26 | [files.go:489](../../cmd/issuehub/files.go#L489)・[files.go:528](../../cmd/issuehub/files.go#L528)・[files.go:535](../../cmd/issuehub/files.go#L535)・[files.go:116](../../cmd/issuehub/files.go#L116)・[files.go:284](../../cmd/issuehub/files.go#L284) | 複数ファイルの push が入った後、A に送信後の編集があって保持し、B の書き込みか最後の控えの書き込みで失敗すると、エラーは `records checkout` での復旧を案内する。同じ置き場に A を checkout すると内容の比較なしに上書きし、push が保持した未送信の編集が消える。さらに控えは `Root.WriteFile` で既存ファイルを開いた時点で切り詰める。書き込み中にディスクがいっぱいになるかプロセスが終了すれば JSON が壊れ、「控えは送る前のまま」という案内や、古い base で 409 になるという前提も崩れる。現在の N30 の試験は GET を失敗させるので、どちらも通らない。 | 控えと取り出し直す本文は同じディレクトリの一時ファイルに書き終えてから置き換える。復旧の案内では、手元の編集を残したまま別の置き場に checkout し、差分を移せるようにする。複数ファイルで A に未送信の編集があり、B または控えの保存が途中で失敗するケースで、A と既存の控えが残ることを確かめる。 |
| [BLOCKER] HIGH B27 | [core/write.go:47](../../core/write.go#L47)・[core/write.go:78](../../core/write.go#L78)・[store/write.go:284](../../internal/store/write.go#L284)・[store/write.go:463](../../internal/store/write.go#L463)・[files.go:466](../../cmd/issuehub/files.go#L466) | 更新の旧版との突き合わせは消えたが、1 行にインラインコードと置き換え語が多数あると、`eachPlaceholder` は語ごとにコード範囲を先頭から走査する。比較回数は同じ行の範囲数と語数の積で増え、本文の 5 MiB 上限だけでは処理時間を抑えられない。作成時はプロジェクトの行ロック中なので、同じプロジェクトの書き込みと凍結が待つ。今回の注意表示でも同じ走査を POST の成功後、取り出し直しの前に行う。N32 のテストは更新で短い行を並べるため検出しない。 | 語とコード範囲を出現順に一度ずつたどる。閉じるバッククォートを探す経路も含めて走査量を抑え、1 行に多くのコード範囲と語を持つ文書で、置き換えと注意表示の結果および処理量を確認する。 |
| [BLOCKER] MEDIUM B28 | [core/write.go:47](../../core/write.go#L47)・[core/write.go:72](../../core/write.go#L72)・[core/write_test.go:23](../../core/write_test.go#L23) | インラインコードの範囲を行ごとに閉じるため、作る記録の同じ段落で開始のバッククォートと終了のバッククォートが別の行にあると、その間の `{{id}}` を採番後の ID に変える。設定例の中にある未定義の `{{new:…}}` でも 422 になり、P-0001 の「番号」が置き換えの対象から外したインラインコードを書いた記録を作れない。現在のテストは同じ行のコードとフェンスのみを確かめる。 | Markdown のインラインコードの範囲を行をまたいで判定し、同じ段落内で LF・CRLF をまたぐ例と、閉じていないバッククォートの例をテストする。 |
| [NICE-TO-HAVE] LOW N33 | [core/stored.go:131](../../core/stored.go#L131)・[core/lineage.go:481](../../core/lineage.go#L481)・[store/write_test.go:353](../../internal/store/write_test.go#L353) | N27 で本文全体が一律の改行に変わる経路は閉じた。系譜の生成行自体は取り除いてから作り直すため、その行にだけ直前の行と異なる改行があると元の改行は戻らない。たとえば表の区切りが CRLF で、直後の生成行だけ LF なら、配信時にその生成行も CRLF となる。生成行の差し込み規則には合うが、「送ったとおりの改行で保存して返す」という対応の記述には例外がある。テストの前半と後半でまとめて改行を変える入力では、生成行との境界にこの差があることを固定できない。 | 人が書く行と、取り除いて再生成する系譜の行の改行の決まりを明記する。生成行だけ異なる改行を持つ例で、選んだ規則を試験に固定する。 |

## 実装レビュー

| 指摘 | 確認結果 |
|---|---|
| B21 | 全ファイルの取得が済んでから個別に再読し、送信時と同じ本文だけを置き換える。後続の GET 待ちの間に先行ファイルを編集して失う経路は閉じた。エディタとの比較・置き換えの間の隙間は依頼記載のとおり。ファイル書き込みの失敗と復旧は B26。 |
| B22・B25 | 既存記録は `prev != nil` で置き換えを通らず、操作で組み立てた更新にも旧版との照合が無い。これで元の比較量と、類似行の推定で地の文を変える経路は消えた。作成時と CLI の注意表示で残る処理は B27・B28。 |
| B23 | 本文 GET と `revisionAt` の各ページを送信結果の世代と照合する。両方を全記録分そろえるまでファイルの書き込みへ進まない。途中でサーバが世代の異なるカーソルを拒否した場合も、取得段階で止まる。 |
| B24・N27 | `decide` と `wontdo` を含む編集が `lineDoc` を通り、未変更行を一律の改行で継ぐ経路は消えた。末尾改行なしで理由を足して外す往復は core の試験で通った。新規行の改行と末尾の扱いは、指定行以外の空白・並びを保つ Plan の規則と両立する。生成行の改行に関する実際の境界は N33。 |
| N28 | `ng-issue` は起票の口と同じく採番後のヘッダに題名を入れ、本文だけを置き換える。手順の起票印は確定 ID を書き、更新側のそれ以外の語は保持する。 |
| N29・N30 | コード外に語がある更新は CLI が記録ごとに知らせる。取り出し直しの失敗はサーバに入った版を伝える。注意表示の走査と、復旧案内どおりに動いた場合の手元の変更の保護は B26〜B28。 |
| N31・N32 | 試験の説明が「更新では置き換えない」にそろった。更新の試験は 5 MiB 弱と 1 MiB を比較し、上限は小さい方の 12 倍または 2 秒の大きい方。DB が使える環境での時間測定は今回行えていない。 |

- 更新する記録の語をそのまま保存する扱いは、P-0001 の「番号」と「書き込み」4 の作成の範囲に合う。更新の H1 の ID が合わない場合の 422 も維持する。更新の画像対応は起票の実 ID を使い、起票の作成の画像対応には採番用の語が使える。作る起票の題名を置き換えから外す扱いは、人が入力した題名と採番用の本文の役割に合う。 [P-0001 番号](../plans/P-0001-extract-issueflow.md#番号)・[P-0001 書き込み](../plans/P-0001-extract-issueflow.md#書き込み)

## 運用・インフラへの影響

- 0002 は既存プロジェクトに新しい世代を割り当て、既存の記録の依頼中の印を偽で初期化する。新しいプロジェクト従属の表は削除時に連鎖して消える。書き込みは、プロジェクトの行ロック後に主体の権限を再確認してから、世代・再送・凍結を判定する。前回の Codex 対象版以降の migration 差分は無い。 [0002_writes.sql](../../migrations/0002_writes.sql)・[writeTx](../../internal/store/write.go#L283)
- 全件検査については 2026-12-09 の人の判断を尊重する。保存済み画像から検査用の対応を引く作業と、画像付き Plan への判定転記は PR 4 の画像保持と合わせて扱える。生成物の形だけによる競合は更新を拒む側に倒れ、資源一覧と一式の引数は記録の追記、キャッシュと再送の試験は後追いで扱える。 [全件検査](../issues/I-new-write-check-scope.md)・[保存済み画像](../issues/I-new-write-check-files-from-stored-images.md)・[判定転記](../issues/I-new-plan-row-copy-with-images.md)・[生成物と競合](../issues/I-new-reshape-revision-base-conflict.md)・[資源一覧](../issues/I-new-api-resource-list-read-paths.md)・[一式の引数](../issues/I-new-plan-command-table-kit-draft.md)・[キャッシュ](../issues/I-new-review-cache-recent-order.md)・[再送試験](../issues/I-new-retry-test-head-advanced.md)
- 変更なしの操作の版は Plan が規定していない。一式の版を依頼側で持つ案は、対象の下書きに限定したうえで競合保護を強める作業として扱える。同じ変更の中で更新から作成を参照する使い方は既存の契約に無く、2 回で行う判断と両立する。旧版との語の照合を取りやめたため、曖昧な行の起票を参照用に残して閉じる判断も妥当。 [変更なしの版](../issues/I-new-unchanged-write-keeps-version.md)・[一式の版](../issues/I-new-kit-version-tamper-overwrites-draft.md)・[更新からの参照](../issues/I-new-update-refers-new-record.md)・[旧版との語の照合](../issues/I-new-placeholder-rewritten-line-ambiguous.md)

## 検証

- [x] `feature/extract-issueflow-pr3` の HEAD は対象版 `b7ff20cc1e646dadfbe63a9872931263137147ed`、ローカルの `origin/main` は `a681e186a06d29f31c82f1b43d63a866938cce3b`。同じ対象版で判定済みの Codex Review は見つからなかった。基準からの差分と前回の Codex 対象版からの差分を `outputs/` の外で確認した。前回と途中の Review はそれぞれ「対応」まで照合した。 [前回](R-new10-extract-issueflow-code-review.md)・[途中](R-new11-extract-issueflow-code-review.md)
- [x] Go 1.27.4（Linux）で `go build ./...`、`go vet ./...`、`go test -count=1 ./...` は終了コード 0。詳細集計では、下位ケースまで実行されたトップレベルが 44 件合格（CLI 4、core 24、API 4、db 5、parity 6、store 1）。混在改行の core 操作と wontdo の往復、コードフェンスと単一行のインラインコード、OpenAPI のルート・エラー一覧、レート制限、parity の fixture を含む。
- [ ] `ISSUEHUB_TEST_DATABASE_URL` が未設定で、ネットワーク制限下では DB に接続していない。トップレベルで 114 件がスキップされ、別の親 2 件の下位ケース 4 件もスキップされた。DB を使う push の世代・ローカル編集・復旧、store の混在改行・置き換え・大きな更新の時間、ng-issue、書き込み API、migration・凍結・再送の結合試験が対象。ai_edu の実データの 2 件は `ISSUEHUB_AIEDU_CLONE` などが未設定で、SIGTERM の子プロセス用入口も単独でスキップされた。指摘はコードを追って確認した。障害注入と処理時間の測定は行っていない。
- [x] 基準・前回対象版からのコードの差分で `git diff --check` が通った。D4 はこのリポジトリに実行器が無いため、隣接する ai_edu の読み取り専用の照合関数にこの worktree と両方の比較元を渡し、どちらも 0 件だった。D4 が対象にしない Go の試験差分も目視し、削除された実装の不在だけを固定する追加は見つからなかった。

BLOCKED

## 対応

取り込んだ側（Claude Code）が書く。B26〜B28 は、指摘の壊れ方を再現する試験を先に書いて落ちることを見てから直した。N33 は決まりを 1 つに決めて試験で固定した。見送りなし（起票なし）。直したコードは 52f5369c904c0679d1272c68a8e64d1d091960b0（試験を除くコードは +220 −78）。

| 指摘 | 対応 |
|---|---|
| B26 | 直した。置き場への書き込み（本文・state.json・kit.json。checkout・reviews kit・push の取り出し直し）を 1 つの関数 `writeFileIn`（[files.go](../../cmd/issuehub/files.go)）に集め、置き場の直下の一時ファイル（名前は `.issuehub-tmp-` で始まる乱数。記録の置き場・控えのディレクトリには置かないので、記録のファイルや控えと取り違えない）に書いて Sync してから、os.Root の中で rename で置き換える。途中で失敗すれば元のファイルは元のまま残り、一時ファイルは消す。rename の前にプロセスが落ちて残った一時ファイルは、次にロックを取ったときに消す（ロックの下なのでほかの issuehub は書いていない）。reviews kit の空の判定は一時ファイルを数えない（status は控えの記録だけを見るので数えない）。取り出し直しが途中で止まったときの案内は「手元の編集を残すため、別の置き場に records checkout して、この置き場の差分を移す」にした。records checkout は、同じ置き場の既にあるファイルを上書きするのを、控えの本文のままのときと取り出す本文と同じときだけにし、控えと違う（未送信の編集がある）ファイルと控えに無いファイルがあれば何も書かずに止まる（Plan のコマンドの表の checkout は上書きを決めていないので矛盾しない）。試験 cmd の TestPushTakeBackWriteFailureKeepsEdits（2 つの記録を送り、取り出し直しの GET の間に先の記録のファイルを書き換え、後の記録のファイル・控えの書き込みを試験用の継ぎ目で失敗させる。どちらでも書き換えたファイルと前の控えのバイト列が残り、一時ファイルが残らず、案内は別の置き場への checkout。続く同じ置き場への checkout は止まって何も書かない）・TestCheckoutKeepsUnsentEdits（未送信の編集のある記録・控えに無いファイルで止まる。残った一時ファイルは次のロックで消える）。 |
| B27 | 直した。コードの範囲の判定を 1 つの走査に作り直した（[core/write.go](../../core/write.go) の `codeRanges`）。本文を先頭から 1 回たどり、段落ごとにバッククォートの連なりを並べ、同じ長さの次の連なりを後ろから引いておくので、閉じる連なりを探し直さない。語と画像の参照は、行ごとに当たりとコードの範囲を前から 1 回ずつたどって判定する（`eachOutsideCode`）。処理量は本文の長さに比例する。試験 core の TestCodeRangesAreLinear（1 行にコードの範囲と語が多い本文で、量を 4 倍にしたときの時間を 5 回の最小で比べ、9 倍に収まる。前の作りでは 14 倍で落ちた） |
| B28 | 直した。インラインのコードは CommonMark のとおり、同じ長さのバッククォートの連なりで閉じ、同じ段落の中なら行をまたぐ。段落は空行・フェンス・見出し・表の行・箇条書きの行で区切り（表の行と見出しは 1 行で 1 つ）、段落の終わりまで閉じない連なりはコードにしない。フェンスの中は今までどおりコード。置き換え（作る記録）・解決できない語・records push の注意・画像の参照（ShotRefs。書き込みの画像の検査と一式の計画行の写しが使う）が同じ判定を通る。試験 core の TestCodeRangesAcrossLines（行をまたぐ範囲の LF と CRLF・閉じていない連なり・空行で閉じない・長さの違う連なり・バッククォート 2 つ以上・表の行・見出し・箇条書き・フェンスの中・行をまたぐコードの中の画像の参照） |
| N33 | 決めた。人が書いた行（系譜の人の行を含む）はその行の改行のまま残し、取り除いて作り直す系譜の生成行は直前の行（表の区切りか前の行）の改行にそろえる（行を足すときと同じ決まり）。表が本文の最後にあるときは最後の行を改行なしにする。R-new11 の対応の「送ったとおりの改行で保存して返す」には、この生成行の例外がある。OpenAPI の Change の body の説明に書いた。試験 store の TestGeneratedLineageRowsTakePreviousLineEnding（CRLF の本文で、足した人の行と生成行の 1 行目だけを LF にして送ると、人の行は LF のまま、生成行はどれも直前の行と同じ改行で、ほかは送ったとおり） |

コードの範囲の判定を 1 つにした所と、触らなかった所:

- 1 つにした: 置き換えと解決できない語（ReplacePlaceholders）・records push の注意（同じ関数を使う）・画像の参照（ShotRefs）。前の `codeSpans` は消した
- 触らなかった（issueflow と同じ読み方を保つ読み取り側。変えると照合と parity の試験が崩れる）: Review の判定と依頼文を読むときの HTML コメントの取り除き（[core/review.go](../../core/review.go) の stripComments と findBacktickRun。行ごとのインラインのコード）、フェンスの判定（fenceMarks・fencedLineIndexes。見出し・表・系譜・手順・題名の書き換えが使う。新しい判定もフェンスはこれを使う）、検証の手順の画像の検査（core/assets.go。issueflow の verify-assets と同じ）

残る制約:

- エディタとの競り合いは、置き換える直前の比較までしか防げない。比較してから rename するまでの間に保存されると上書きする
- rename の前にプロセスが落ちると一時ファイルが置き場の直下に残る（次にロックを取ったときに消える）。rename は 1 ファイルずつなので、取り出し直しが途中で止まると、置き換えたファイルと置き換えていないファイルが混ざる（控えは送る前のまま。次の push は 409 で止まり、checkout は控えと違うファイルで止まる）

検査: `go build ./...`・`go vet ./...`・`gofmt -l .`（出力なし）。`go test -count=1 ./...`（`ISSUEHUB_TEST_DATABASE_URL` と `ISSUEHUB_AIEDU_CLONE`・`ISSUEHUB_AIEDU_SHA`・`ISSUEHUB_ISSUEFLOW_BIN` を付けた）は全 package が ok（store 324 秒・cmd 179 秒・api 63 秒・db 61 秒・core 9 秒・parity 7 秒）。ai_edu の記録の 2 件（TestBacklogMatchesIssueflowOnAIEdu・TestIssueCreateWithin3sOnAIEdu）は PASS。飛んだのは子プロセス用の入口 TestServeSigtermChild だけ。`-race -count=1` は `./core` 全体（TestCodeRangesAreLinear を含む）、`./internal/store` の置き換え・改行・系譜・操作・ng-issue・並行・凍結・大きな更新・画像の試験、`./cmd/issuehub` の `TestPush|TestKit|TestReviewKit|TestWorkdirLock|TestCheckout|TestWriteCommands` が ok。直す前の版で、TestCodeRangesAcrossLines（行をまたぐ範囲 2 つと画像）・TestCodeRangesAreLinear（14 倍）・TestPushTakeBackWriteFailureKeepsEdits（案内）・TestCheckoutKeepsUnsentEdits（上書き）が落ちることを見た。
