# Review: 課題の記録を issuehub の DB だけで持つ Plan の PR 3（コードレビュー・Codex の 7 回目）

| 項目 | 値 |
|---|---|
| レビュー ID | extract-issueflow-codex-code-review-07-fd1db353 |
| 作成日時 | 2026-12-09 21:54 JST |
| レビュアー | Codex |
| ブランチ | feature/extract-issueflow-pr3 |
| レビュー種別 | 実装 |
| 対象行 | PR 3 |
| 対象版 | fd1db3532372307dbc40ab9183882fb7b28416fb |
| 比較元 | origin/main（22885023af12ff9259db0c2f172aedff1b4fc2e9） |
| 対象base SHA | a681e186a06d29f31c82f1b43d63a866938cce3b（差分の merge-base） |
| 対象head SHA | fd1db3532372307dbc40ab9183882fb7b28416fb |
| 対象Plan SHA256 | 31636b1322ffb16625a4718fa1ffca66ac2a4f9aeca61538326a5cc88e24d59d |
| 取得元 | ローカル worktree `/home/sdt_op/issuehub` |
| 関連 PR | #5 |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0001 | PR 3 の再レビュー（Codex の 7 回目）。前回は R-new13-extract-issueflow-code-review（Codex の v6・BLOCKED・対象版 e65049e0）。その後に Claude Code の途中のレビュー R-new14-extract-issueflow-code-review・R-new15-extract-issueflow-code-review・R-new17-extract-issueflow-code-review・R-new18-extract-issueflow-code-review・R-new19-extract-issueflow-code-review・R-new20-extract-issueflow-code-review・R-new21-extract-issueflow-code-review・R-new22-extract-issueflow-code-review・R-new23-extract-issueflow-code-review（どれも NEEDS WORK）と R-new24-extract-issueflow-code-review・R-new25-extract-issueflow-code-review（APPROVE）がある |
| 派生先 | I-new-export-dir-path-check | 生成 |

## 依頼

PR 3 のコードの再レビューをしてください。

- 作業ディレクトリは issuehub のリポジトリで、レビュー対象のブランチ feature/extract-issueflow-pr3 をチェックアウトした worktree です
- 手順と観点は .claude/commands/issue-code-review.md に従ってください（ai_edu から写したルールです。ai_edu の構成（pnpm verify・apps/web・Gitea・develop など）を指す箇所は、このリポジトリ（GitHub・基準のブランチ main）に読み替えてください）
- 対象: outputs/plans/P-0001-extract-issueflow.md の PR 3（実装計画の 3 と PR 3 の自動テスト）。差分は git diff origin/main...HEAD のうち outputs の外です
- 前回のレビューは outputs/reviews/R-new13-extract-issueflow-code-review.md（Codex の v6・BLOCKED・対象版 e65049e0b789f55cecc09a1a731482c6530711cd）です。その指摘（B30〜B32・N39・N40）への対応が十分か、対応で新しい穴ができていないかを確かめてください。対応は同じファイルの末尾の「対応」の節にあります。前回の対象版からのコードの差分は git diff e65049e0b789f55cecc09a1a731482c6530711cd HEAD -- . :!outputs で読めます
- 間に Claude Code の途中のレビューが 11 あり、直しました。outputs/reviews/R-new14-extract-issueflow-code-review.md（NEEDS WORK・対象版 52f5369c904c0679d1272c68a8e64d1d091960b0・B29・N34〜N38。前回の依頼に書いた分）、outputs/reviews/R-new15-extract-issueflow-code-review.md（NEEDS WORK・対象版 a845bff585a61dfd4a53f5f79c5eb12b5cd28f17・B33・N41〜N45）、outputs/reviews/R-new17-extract-issueflow-code-review.md（NEEDS WORK・対象版 97bb218bda4bb69c505aa3f69aac89ec6732f5a0・B34・N46〜N48）、outputs/reviews/R-new18-extract-issueflow-code-review.md（NEEDS WORK・対象版 c1765d181dee4b587512ae5dfe86e439fe630085・B35・N49・N50）、outputs/reviews/R-new19-extract-issueflow-code-review.md（NEEDS WORK・対象版 d3b7724a32811d86abcde527658a6b322227d51c・B36（遅さ）・N51）、outputs/reviews/R-new20-extract-issueflow-code-review.md（NEEDS WORK・対象版 d3b7724a32811d86abcde527658a6b322227d51c・B36（字下げした引用）・N50〜N54）、outputs/reviews/R-new21-extract-issueflow-code-review.md（NEEDS WORK・対象版 8793323a5d06d25be8a6ad3f10eebc435a5612c0・B37（空行の判定と 3 行以上のラベル）・N55）、outputs/reviews/R-new22-extract-issueflow-code-review.md（NEEDS WORK・対象版 8793323a5d06d25be8a6ad3f10eebc435a5612c0・B37（空行の判定）・B38・N55・N56）、outputs/reviews/R-new23-extract-issueflow-code-review.md（NEEDS WORK・対象版 3f7c68ff034b2c16e7fc622b4b2435db1866396e・B39・N57）、outputs/reviews/R-new24-extract-issueflow-code-review.md（APPROVE・対象版 3f7c68ff034b2c16e7fc622b4b2435db1866396e・N57）、outputs/reviews/R-new25-extract-issueflow-code-review.md（APPROVE・対象版 fd1db3532372307dbc40ab9183882fb7b28416fb・N58。コードは変えずに見送り、起票した）です。R-new19 と R-new20 は同じ ID の B36 を、R-new21 と R-new22 は同じ ID の B37 と N55 を、R-new23 と R-new24 は同じ ID の N57 を、別の意味で使っています。どれも全文と末尾の「対応」の節を読み、その対応も確かめてください（同じ製品のレビューなので、最後の APPROVE はこの Review で決めます）
- 前回からの変更:
  - B30: records checkout は slug が変わった記録の古いパスのファイルを消さない。古いパスのファイルは控えの SHA-256 との一致だけで判定し（空のファイル・新しい本文との一致では通さない）、違えば何も書かずに止まる。同じなら新しいパスに書き、控えを新しいパスに付け替え、古いファイルは残して 1 行知らせる
  - B31: 残った一時ファイルを走査して消す掃除をやめた。一時ファイルは、書き込みが失敗したときに自分が作った 1 つを消すだけ。一時ファイルの名前は .issuehub-tmp- と crypto/rand.Text() の 26 文字と .tmp で、reviews kit の空の判定が数えないのはこの完全な形だけ
  - B32〜B39（R-new20 の B36・R-new21 の B37・R-new22 の B37 と B38・R-new23 の B39）: 行をまたぐインラインのコードの組は、許す側で、塊の単位で決める（core/write.go の plainLine と pairable）:
    - 本文を空行で塊に分ける。空行は空白とタブだけの行で、全角の空白や NBSP だけの行は空行でない。フェンスの中の空行は塊を切らず、フェンスの行（開き・中・閉じ）は塊の普通でない行
    - 組を作ってよいのは、塊の全部の行が普通の地の文の行の塊の中だけ。1 行でも普通でない行のある塊は、全部の行を行ごとに判定する（後ろの行が前の行の読み方を決める形、つまり縦棒の無い表の見出しの行と 3 行以上のリンクの参照の定義のラベルも、これで組にしない）
    - 普通の地の文の行: 字下げが空白 3 文字まで（タブなし）で、中身の最初の文字がブロックの印になりうる文字（# > - * + = _ ~ と、表の区切りの行の頭のコロン）でなく、番号の印（数字の後ろに . か )）で始まらず、行のどこにも バックスラッシュ と 小なり記号 と 縦棒 と 閉じ角括弧とコロン が無い。行の中に CR（単独の CR も CommonMark では行の終わりで、CR だけの行は空行）か BOM（cmark は文書の頭の BOM を読み飛ばす）が残る行も普通の行でない（R-new23 の B39）
    - 同じ行で閉じない生の HTML（コメントと CommonMark の HTML のブロックの種類 1・3〜5。始まりは行のどこにあっても当て、行を左から読む）か、容器の印（引用・箇条書きの印と番号）の後ろのフェンスの始まりから、文書の終わりまで組にしない。終わりの印は追わない（R-new24 の N57: pairable はその始まりの行でその場で返し、状態を持たない）
  - 行の分け方と空行の判定に関わる文字（CR・改ページ・垂直タブ・U+2028・U+2029・U+0085・NUL・BOM）を CommonMark と突き合わせ、CR と BOM のほかに読み違いは無かった（表は R-new23 の対応の節）
  - R-new19 の B36・R-new21 の N55・R-new23 の N57: フェンスの始まりの判定で正規表現を組まない。eachOutsideCode は、探す語がどの行にも無ければコードの範囲を求めない。行の分け方（core/jsstr.go の splitLineEnds）は行の数で先に取る。5 MiB の本文の時間の上限の試験（TestCodeRangesFastOnBlockStarts。空行だけの本文を含む 5 つ。本文の最後に語の行を足してコードの範囲を必ず求めさせ、上限 5 秒）を足した
  - N39: 控え（state.json・kit.json）の書き先を本文より先に確かめ（loadState と writeTarget）、控えが読めないことと無いことを分ける
  - N40: 起票 I-new-shot-refs-code-check-unify の本文に、PR 3 でも検証の手順の複数行のインラインのコードの中の画像の記法が保存を妨げる条件を足した
  - N41: records push は送る前（dry-run も）に、送る記録のファイルの書き先を確かめ、symlink などなら何も送らずに止まる
  - N42: checkout が止まるときの案内を、控えにあって控えと違うファイル（push で送れる）と控えに無いファイル（push では送れない）で分けた
  - N43: 書き先の誤りの文は、書く口と送る口がそれぞれ 1 回だけ何をしなかったかを添え、読むだけの status は添えない
  - N44・N46・N49・R-new20 の N54・R-new22 の N56: 行ごとの判定との比べの試験は、通してよい差を実装の関数を呼ばずに試験の中の行の種類（40 種。全角の空白だけの行・角括弧で始まる行・縦棒の無い区切りの行・タブだけの行・CR だけの行・末尾に CR が残る行を含む）から決める。モデルは「空行で区切った塊の全部の行が普通の地の文の種類で、空行で終わらないかたまりの始まりより後でもない塊の、隣り合う 2 行」だけ。組の端の行の残りの範囲も行ごとの判定と比べる。4 行の全部の並び（2,560,000 件）で比べ、-short では 7 件おきに比べる。文脈で決まる形と仕様との違いは TestCodeRangesAcrossLines の入力で固定する
  - R-new22 の N55: 普通の行の頭の文字から、行のどこにも無いことを見る縦棒を外した
  - N45: records checkout の使い方の文に、別のプロジェクトか別の世代の控えがある置き場には書かないことなどを書いた
  - N47: インデントのコードは行ごとに判定する（字下げが 4 文字以上の行は普通の行でない）
  - N48・R-new18 の N50: 残る制約に書いた（下）
  - R-new20 の N50・N52・N53: 消えた（ブロックの形を並べる正規表現と容器の印の読み分けを消し、状態は 1 つの int にした）。R-new20 の N51: 採った（上の許す側の形）
  - R-new19 の N51: 見送り、起票 I-new-cross-line-code-after-inline-html に送った
- Plan が決めておらず、実装で決めた点（Plan の契約に合っているかを見てください）:
  - issuehub は利用者の置き場のファイルを消さない。置き場の経路でファイルを消すのは、失敗した書き込みが自分で作った一時ファイルと、自分で作ったロックのファイル（ロックを外すため）だけ
  - 行をまたぐコードの組は、上の全部の行が普通の地の文の行の塊の中だけで作る。そうした塊は CommonMark と GFM で 1 つの段落になる（空行は段落・表・リンクの参照の定義・行の中の生の HTML・HTML のブロックの種類 6・7 を終わらせ、空行をまたいで続くものは never・フェンス・普通でない行で外れる。論と反例の探索は R-new21 の対応の節）。見落とした形は組を作らない側（前の行ごとの判定と同じ結果。422 か置き換え）に倒れ、黙って保存になる側には倒れない
  - 失うのは、箇条書きの項目の 1 行目と続きの行の組・4 文字以上の字下げの続きの行との組・段落の途中か終わりに普通でない行のある塊の全部の組・普通の行のすぐ下にフェンスのある塊の組・同じ行で閉じない生の HTML か容器の中のフェンスより後ろの全部の組で、どれも CommonMark ではコードになる組を読まない側
  - 次の行が表の区切りの行かを見るような個別の先読みは足さない。後ろの行が前の行の読み方を決める形は、塊の単位で全部の行を行ごとにすることで閉じる
  - コードの範囲の判定を 1 つにしたのは、置き換えと解決できない語・records push の注意・画像の参照（ShotRefs）まで。issueflow と同じ読み方を保つ読み取り側（core/review.go の Review の HTML コメントの取り除き・フェンスの判定・検証の手順の画像の検査（core/assets.go））は、変えると照合と parity の試験が崩れるので変えていない
  - 別のプロジェクト・別の世代（作り直した後）の控えがある置き場への checkout は、手元に編集が無くても止め、別の置き場を案内する（どの記録が送り済みかを前の世代の控えだけでは決められないため）
  - records checkout が既にあるファイルを上書きするのは、控えの本文のままのときと、取り出す本文と同じときだけ（Plan のコマンドの表の checkout は上書きを決めていない）
  - 置き場の書き込みは symlink を辿らない（止まる）。元のファイルのモードは継ぎ、所有者とハードリンクは継がない。Windows で rename が失敗したときは一時ファイルを消して誤りを返し、元のファイルは元のまま残る（Windows では流していない）
  - 前回までに決めた点（新しい行の改行・更新の語はそのまま保存・issue-update の images は起票の ID・作る起票の題名をそのまま持つ・取り出し直しの 1 本の流れ）は R-new12 の依頼のとおり
- 残る制約（直していないことは指摘にしてよいですが、受け入れの判断が誤りなら指摘してください）:
  - エディタとの競り合いは、置き換える直前の比較までしか防げない。比較してから rename するまでの間に保存されると上書きする
  - rename の前にプロセスが落ちると、一時ファイルが書く先のディレクトリに残る（issuehub は消さない。status は数えず、reviews kit の空の判定も数えない）
  - rename は 1 ファイルずつなので、取り出し直しが途中で止まると、置き換えたファイルと置き換えていないファイルが混ざる。控えは送る前のままなので、次の push は 409 で止まり、同じ置き場への checkout は控えと違うファイルで止まる
  - slug が変わった記録の古いファイルは置き場に残り、そこに足した編集は status・push に出ない（checkout は控えに無いファイルとして止まる）
  - push が書き先を確かめてから POST するまでの間に記録のファイルが symlink などに変わると、送った後の取り出し直しで止まる
  - 行をまたぐコードの組で失うもの（上の実装で決めた点）。1 行で閉じるインラインのコードの中の HTML の始まりや閉じ角括弧とコロンでも組を作らなくなる（HTML の始まりなら文書の終わりまで、閉じ角括弧とコロンならその行のある塊の全部）。起票 I-new-cross-line-code-after-inline-html
- 起票の一覧（どれも outputs/issues/ にあります。直していないことは指摘にしてよいですが、見送りの判断が誤りなら指摘してください）:
  - I-new-fast-test-blank-body-margin: コードの範囲の速さの試験で、空行だけの本文の上限の余裕を広げる（R-new25 の N58。今回の新しい起票）
  - I-new-cr-only-line-ends-one-line: 行の終わりが単独の CR だけの本文を、コードの範囲の判定で 1 行として読むのを直す（R-new25 の残る制約。51c71ed8 と同じ結果。今回の新しい起票）
  - I-new-cross-line-code-after-inline-html: 1 行のインラインのコードの中の HTML の始まりや閉じ角括弧とコロンで、後ろの段落の行をまたぐコードを読まなくなるのを減らす（R-new19 の N51）
  - I-new-shot-refs-code-check-unify: 画像の参照の判定（書き込みの images の照合の ShotRefs と、検証の画像の検査の core/assets.go）を PR 4 で画像を受けるときにそろえる。PR 3 でも例示が保存を妨げる条件を書いた
  - I-new-plan-command-table-kit-draft: Plan のコマンドの表と「Codex のレビュー」の 4 に、一式の push の --draft と、別の世代の置き場への checkout が止まることを足す
  - I-new-write-check-scope: 書き込みが全件を検査していて、Plan の「検査の範囲」と違う。人の判断（2026-12-09）で PR 3 では今の実装のままにした
  - I-new-write-check-files-from-stored-images: 書き込みの検査の Files を、保存済みの画像の対応から引く（PR 4）
  - I-new-reshape-revision-base-conflict: 生成物の行の形だけを書き直した改訂で、base_conflict と計画行の写しの「今の改訂と違う」を起こさない
  - I-new-api-resource-list-read-paths: Plan の「API の決まり」の資源の一覧に、PR 3 で足した読む口 5 つを足す
  - I-new-plan-row-copy-with-images: 画像の参照のある Plan でも、一式の判定を計画行に写す
  - I-new-review-cache-recent-order: Review の解析の控えを、使った順で捨てる
  - I-new-retry-test-head-advanced: 世代だけ変えた再送の試験で、先頭の版を進めてから世代を変える
  - I-new-unchanged-write-keeps-version: 本文が変わらない操作で版を増やさない
  - I-new-kit-version-tamper-overwrites-draft: 一式の版を、レビュアーの書けない所から決める
  - I-new-update-refers-new-record: 更新する記録から、同じ変更で作る記録の番号を指す（今は 2 回の書き込みで行う）
  - I-new-placeholder-rewritten-line-ambiguous: 前からある語の行を、同じ所で似ていない行に書き換えたときの語の見分け。語の新旧の推定が無くなったので取り下げた（状態は やらない）
- 検査の流し方: Go は $HOME/sdk/go/bin にあります。go build ./... と go vet ./... と go test -count=1 ./... を流してください。DB を使うテストは環境変数 ISSUEHUB_TEST_DATABASE_URL（DB を作れる利用者の接続先）が無いと飛びます。ai_edu の記録を使うテストは ISSUEHUB_AIEDU_CLONE などが無いと飛びます。sandbox でネットワークが使えず DB に繋げない場合は DB を使うテストが飛ぶので、その旨と、どのテストを流せたかを Review の検証の節に書いてください
- 保存先: outputs/reviews/R-new16-extract-issueflow-code-review.md（この依頼文を書いた下書きです。この依頼の節は残し、判定と指摘を同じファイルに書いてください。仮の名前のまま、番号は振らないでください）
- 対象版: fd1db3532372307dbc40ab9183882fb7b28416fb（その後の HEAD との差は outputs だけです）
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
| 最終判定 | BLOCKED | checkout で未送信の編集が失われる経路と、書き込みの検査をすり抜ける入力が残る |
| Plan 判定 | N/A | P-0001 の実装計画 3 と PR 3 の自動テストを実装の契約として照合 |
| 実装判定 | BLOCKED | B40〜B43 |
| 記録整理 | FOLLOW-UP | API の資源一覧と一式の引数・別世代への checkout の記載は既存の起票で追跡 |

## 指摘事項

| 重大度 | ファイル / 領域 | 指摘 | 推奨修正 |
|---|---|---|---|
| [BLOCKER] HIGH B40 | [files.go:410](../../cmd/issuehub/files.go#L410)・[files.go:446](../../cmd/issuehub/files.go#L446)・[files.go:193](../../cmd/issuehub/files.go#L193)・[files.go:693](../../cmd/issuehub/files.go#L693) | **複数件の checkout は、先のファイルを書いている間の編集を失う。** 全件のハッシュを先に照合し、その後の書き込みでは対象の種類しか再確認しない。2 件を再 checkout し、1 件目の rename 前の試験フックで 2 件目に未送信の編集を保存すると、終了コード 0 で 2 件目がサーバ本文に戻った。利用者が申告した比較から rename までの競合区間より広く、別ファイルの一時ファイル作成・書き込み・同期も入る。push の取り出し直しも、各ファイルの比較が一時ファイルの作成と同期の前にある。 | 全件の事前確認を保ち、各一時ファイルの書き込みと同期の後、rename の直前にも対象の種類・有無・期待するハッシュを照合する。変わっていたファイルは保持し、checkout が一部まで進んだ場合はその事実を案内する。push は既存の「送った版・改訂・本文」の控えに揃えて、後から入った編集を残す。先のファイルの書き込み中と、同じファイルの一時ファイルの準備中の保存を試験で固定する。 |
| [BLOCKER] MEDIUM B41 | [core/write.go:148](../../core/write.go#L148)・[core/table.go:20](../../core/table.go#L20)・[store/write.go:465](../../internal/store/write.go#L465)・[store/write.go:806](../../internal/store/write.go#L806) | **フェンスに見える行が、複数行の生の HTML の開始検査を飛ばす。** `fenceMarks` は空白 4 文字で字下げしたバッククォート 3 文字も開きと読む。後続の `<pre>` は `FenceInside` になり、`pairable` が `rawOpen` を呼ばない。続くバッククォート 3 文字をフェンスの閉じと読み、その次の空行で組を許す。CommonMark では最初はインデントのコード、`<pre>` の開始以降は生の HTML。下の入力を動かすと、51c71ed8 は未解決語と画像参照を拾ったが、対象版では両方とも空だった。作成時の未解決語の 422、本文の画像参照の照合、push の更新時の注意に影響する。 | 行をまたぐ組の許可を決める際、従来のフェンス判定で包まれた行にも生の HTML や容器内フェンスの開始があり得るものとして扱う。組を許すと安全に確かめられる場合だけ先へ進める。既存の行ごとの判定は保ち、下の入力で未解決語と画像参照の両方を固定する。 |
| [BLOCKER] MEDIUM B42 | [files.go:131](../../cmd/issuehub/files.go#L131)・[files.go:158](../../cmd/issuehub/files.go#L158)・[files.go:285](../../cmd/issuehub/files.go#L285)・[files.go:545](../../cmd/issuehub/files.go#L545) | **書き先の確認は親ディレクトリの symlink を見ない。** `root.Lstat` が symlink を辿らないのは最後の要素だけ。空の置き場で `issues` を同じ置き場内の `other` を指す symlink にすると、checkout は成功し、`other` に本文を書いた。`.issuehub` も同じ経路であり、控えの事前確認にも親の検査が要る。また push は `changedFiles` で記録を開いた後に書き先を検査する。記録のパスが書き手のいない FIFO だと、POST 前の検査に届かず、置き場のロックを保持したまま読み取りで待つ。 | 置き場から対象までの各要素を確かめ、親の symlink と末端の非通常ファイルを拒む。書き込み口の変更検出も通常ファイルと確かめてから本文を読む。通常のディレクトリ・未作成のパスに加え、置き場内を指す親 symlink と FIFO を回帰試験に含める。 |
| [BLOCKER] MEDIUM B43 | [api/write.go:149](../../internal/api/write.go#L149)・[api/write.go:203](../../internal/api/write.go#L203) | **書き込み API が不正な JSON の末尾を受理する。** `decodeStrict` の `dec.More()` は配列やオブジェクトの中に次の要素があるかを見る。末尾の最初の文字が `]` または `}` だと偽になり、`{"body":"note"}]` と `{"body":"note"}}garbage` を正常なメモ要求として返すことを確認した。認証・本文の検査を通ると、400 で断るべき要求が保存まで進む。共通のデコーダーを使う POST に同じ穴がある。 | 最初の値を読んだ後、もう一度 `Decode` して `io.EOF` だけを成功扱いにする。末尾の空白は許し、単独の閉じ括弧・二つ目の値・不正な文字のそれぞれを 400 にする。 |

### B41 の入力と比較

字下げ 4 文字を含む。1 行目とその次の空行を `<div>`、バッククォート 3 文字、空行の順に置き換えても同じ結果だった。

~~~~markdown
    ```

<pre>
```

x `x {{new:k}} ../shots/I-0001/a.png
y`

</pre>
~~~~

| 確認した版 | `ReplacePlaceholders` の未解決語 | `ShotRefs` |
|---|---|---|
| 51c71ed8 の行ごとの実装 | `{{new:k}}` | `I-0001/a.png` |
| fd1db353 | なし | なし |

ローカルの markdown-it-py 3.0.0 の CommonMark 設定では、どちらの入力でも `<pre>` 以降は単一の HTML ブロックで、バッククォートの組はない。

## 実装レビュー

| 過去の Review | 現行版での照合 |
|---|---|
| R-new13・R-new14 | B29・B30 は旧パスの控えのハッシュを先に確認する。旧本文を空にした場合も拒み、ハッシュが一致すると旧ファイルを残して新パスを追跡する。別プロジェクト・別世代は別の置き場を案内する。B31 は残った一時ファイルの走査を廃止し、失敗した書き込みの一時ファイルのみを片付ける。空の判定は 26 文字の完全形を照合する。N37 の末端 symlink の拒否・同じディレクトリの一時ファイル・モード継承と、N39 の控えの欠落・破損・末端 symlink の区別を確認した。経路全体と編集の競合は B40・B42。N36・N38 の案内は現行の動きと一致する。N34 は塊単位の判定に置き換わった。B32 の複数行コメントの再現入力は現行の回帰試験にある。N35・N40 は既存起票に PR 3 の検証手順の 422 と回避方法まで記録されている。 |
| R-new15・R-new17・R-new18 | B33〜B35 の既出の再現入力は `TestCodeRangesAcrossLines` に残り、空行で終わらない HTML は通常経路で後続の組を抑止する。既存のフェンス判定と組み合わさる入力は B41。N41 の通常ファイルを指す末端 symlink は POST 前に止まるが、ファイルを開く順序は B42。N42・N43 は控えの有無とコマンド別の文を使う。N45 は使い方に反映済み。N44・N46・N49 は試験の分類と組の端の比較に反映済み。N47 は 4 文字以上の字下げの塊で組を作らない。N48・R-new18 の N50 は制約を記録済み。 |
| R-new19・R-new20 | R-new19 の B36 は `fenceOpen` の正規表現生成を除き、語がないときの範囲の計算を省く。R-new20 の B36 は字下げした引用を含む塊を外す。R-new19 の N51 は既存起票で追跡。R-new20 の N50・N52・N53 の処理は削除され、N51 の許可側の考え方と N54 の試験モデルが残る。 |
| R-new21・R-new22 | 両 Review の B37 は ASCII の空白・タブだけで塊を切り、複数行の定義ラベルも同じ塊の `]:` で外れる。B38 は見出しと区切りが同じ塊で落ちる。R-new21 の N55 は 5 MiB の各入力が検査を通るよう末尾に語を置く。R-new22 の N55 は行頭の縦棒の重複条件を削除。N56 は 40 種類・4 行の比較で分類と端の範囲を検査する。モデルは分類した行の組を検査するので、B41 のようなブロックの文脈は個別入力で固定する必要がある。 |
| R-new23・R-new24・R-new25 | B39 の残留 CR・BOM は塊全体を行ごとの判定に戻す。R-new23 の N57 の slice の事前確保と R-new24 の N57 の早期 return は実装済み。R-new25 の N58 は現行の 5 秒の試験が通り、余裕の調整を既存起票で追跡。単独 CR だけの改行の扱いも既存起票で追跡する。 |

- 旧パスを保持することで、slug 変更時にユーザーのファイルを削除する経路はなくなった。旧パスが追跡から外れることと、別世代の置き場を分けることは、現行の復旧手順と両立する。書く途中の通常の I/O エラーで作業が部分的に進む制約は、控えを最後に更新し、別の置き場に取り出す復旧手順を前提とする。B40 は正常終了して編集を失うため、その復旧手順では扱えない。
- 更新本文の語の保持、作成時の採番、メモの保持、改行の維持と生成行の扱いを、Plan の番号・書き込みの節と照合した。インラインコードの対応を狭める既知の制約は行ごとの判定を保つ。HTML 内で組を作って検査対象が減る B41 は、その制約と別の結果になる。
- PR 4 に送った保存済み画像との照合・画像を持つ Plan の計画行の写し、記録上の API 一覧と一式の引数、生成行だけの版の差、キャッシュ、再送の試験、空更新の版、控えの版、新規 ID を指す更新の各起票を照合した。全件検査は記録済みの人の判断を適用する。単独 CR の互換上の制約と、更新の語の推定の取り下げも現行の分岐に合う。

## 運用 / インフラ影響

- migration 0002 は既存プロジェクトに世代 UUID を与え、既存の Review は `review_open=false` で残す。token と操作結果はプロジェクトからの削除連鎖に入る。トランザクション内の世代・認可の再確認と、再送・凍結の順序は実装とテストコードで確認した。
- ローカルの Plan の進捗と引き継ぎに従い、実装計画の PR 3 を GitHub #5 として記録した。実装担当は Plan 上で Claude Code。対象版で Codex の判定付き Review はなく、R-new25 は Claude Code の途中レビューにあたる。

## 検証

- [x] Go 1.27.4、Linux で `go build ./...`、`go vet ./...`、`go test -count=1 ./...` がすべて終了コード 0。テストの実行・スキップを `-json` でも照合した。トップレベルの通過数は core 28、parity 6、CLI 5、API 4、DB 5、store 3。core と parity はスキップなし。core では複数行の回帰試験、4 行の全組み合わせ、5 MiB の性能試験を実行した。
- [x] B40 と B42 の親 symlink はネットワークに接続しない HTTP モックでローカルの CLI を実行して再現。B41 は対象版と 51c71ed8 の `core/write.go` を使う比較と、ローカルの Markdown パーサーで確認。B43 は共通デコーダーの直接呼び出しで再現。確認用の Go テストはメモリ上の overlay から実行した。B42 の FIFO の指摘は読み取りと検査の順序のコード確認による。
- [x] `git diff --check origin/main...HEAD -- . ':!outputs'`、対象版と HEAD の outputs 外の差分なしを確認。D4 は ai_edu の固定プローブをこの worktree を対象に読み取り専用で呼び、0 件。プローブは Go のテストを対象にしないため、Go の差分では否定アサーションを目視し、現行動作を固定するものを確認した。
- [ ] `ISSUEHUB_TEST_DATABASE_URL` が未設定のため、DB を使う CLI・API・migration・store の結合テストはスキップされた。採番の競合、凍結・再送・権限、書き込み中の SIGTERM、実 DB を伴う checkout・push・review-kit は既存テストとコードの照合まで。DB 接続は試していない。
- [ ] `ISSUEHUB_AIEDU_CLONE`・`ISSUEHUB_AIEDU_SHA`・`ISSUEHUB_ISSUEFLOW_BIN` が未設定のため、ai_edu 実データの書き込み時間と backlog parity は未実行。Windows の rename も未実行。

BLOCKED

## 対応

取り込んだ側（Claude Code）が書く。直したコードの最後の commit は 663f69f8cdf558f836c84463af91be2f29a49066（B41 は 686f6593、B43 は 40763065 と 1358f469、B40 と B42 は 663f69f8）。
どの指摘も、試験を先に書き、直す前の版で落ちることを確かめてから直した。見送りは 1 件（起票 I-new-export-dir-path-check）。

### B40（先のファイルを書いている間の編集を失う）

- **直し**: 置き場の書き込み `writeFileIn`（[files.go](../../cmd/issuehub/files.go)）に、書く前に確かめたときの本文の SHA-256（無かったなら空）を渡す形にした。一時ファイルを書いて同期した後、rename の直前に、書く先の経路・種類・有無・本文をもう一度確かめ、違えば書かずに一時ファイルを消して `errChanged` を返す。checkout・push の取り出し直し・reviews kit・控え（state.json と kit.json）の書き込みは、どれもこの 1 か所を通る（別々の写しを持たない）
- **checkout**: 全件の事前の照合は残す。各ファイルは事前の照合で見た本文（無ければ無いこと）を渡し、変わっていたファイルは書かずに残して次のファイルへ進む。残したファイルの記録の控えは前の控えのまま（前の控えが無い記録は控えに入れない）で、書いたファイルだけが新しい版の控えになる。最後に、書いた件数と残したファイルを知らせて失敗で終わる。残した編集は `records status` に出て、`records push` で送れる
- **push の取り出し直し**: 置き換える直前の比較を、送った本文の SHA-256 を `writeFileIn` に渡す形にした（前の「先に読んで比べてから一時ファイルを作る」形を消した）。変わっていたら、今までどおり控えを送った本文・送った版・その改訂の組にして案内を出す（終了コードは今までどおり 0。残した編集は次の push で送る）
- **控え**: `loadState` が読んだ控えの SHA-256 を持ち、控えを書き直す直前にそのままかを確かめる。reviews kit は空の置き場に書くので、本文も kit.json も「無いまま」を確かめる
- **試験**: `TestCheckoutKeepsEditsMadeWhileWriting`（先のファイルの rename の前の継ぎ目で後のファイルに保存・同じファイルの一時ファイルを用意している間に保存。どちらも書いた件数と残したファイルの案内・失敗の終了・編集が残る・一時ファイルが残らない・status に M で出る・push で送れる）と `TestPushTakeBackKeepsEditsMadeWhileWriting`（push の取り出し直しで同じ 2 つ。控えが送った本文の組・status に M・次の push で送れる）。直す前の版では、checkout の 2 つと push の「同じファイルの一時ファイルを用意している間」が落ちた。push の「先のファイルを書いている間」は、前の版でもファイルごとの比較が先のファイルの rename の後にあったので通った（今の版でも通る）
- **同種の洗い出し**（置き場の書き込みで、確かめてから書くまでの間が広いもの）: 置き場のロック（`.issuehub.lock`）は O_EXCL で作るので間が無い。控えの書き込みは上のとおり直した。一式の本文と kit.json は空の判定から書くまでの間があったので、「無いまま」の確かめを足した。置き場の外の書き込みは、管理のコマンドの書き出し（`ExportDir`）だけ（下の B42 の洗い出し）
- **残る制約**: 最後の確かめから rename までの間に保存された編集は上書きしうる（rename は置き換える先の本文を比べられない）。通常の I/O エラーで途中まで書いた checkout は、今までどおり控えを書かずに止まる

### B41（フェンスに見える行が生の HTML の開始検査を飛ばす）

- **直し**: `pairable`（[core/write.go](../../core/write.go)）の止める判定を `stopsPairing` にまとめ、fenceMarks がフェンスと読んだ行（開く・中・閉じる）にも当てる。どの行でも同じ行で閉じない生の HTML の始まり（`rawOpen`）で止める。フェンスの中の行と外の行は容器の印の後ろのフェンス（`fenceOpen`）でも止める。fenceMarks が開く・閉じると読んだ行は、CommonMark も同じに読むと言える形（`specFence`: 字下げが空白 3 文字まで・タブやほかの空白の文字なし、閉じる行は記号の後ろが空白とタブだけ）でなければ止める。開く・閉じる行に `fenceOpen` を当てると、どのフェンスの行でも当たって以後の組が全部なくなるので、その行は `specFence` で見る。止めた行から文書の終わりまで組を作らない（行ごとの判定）。行をまたぐ組を作るのは、それより前の全部の行について fenceMarks の読みと仕様の読みが一致すると言える所だけになる
- **fenceMarks の読みが CommonMark と違いうる形の洗い出し**: 字下げ 4 文字以上の開き・閉じ（CommonMark ではインデントのコードか、フェンスの中の行）、タブの字下げ、JavaScript の空白（全角の空白など）の字下げ（fenceMarks は `jsTrimStart` で読み飛ばす）、閉じる行の後ろの JavaScript の空白（fenceMarks は `jsTrim` で許す）、空行で終わる HTML のブロック（種類 6・7）の中の行。どれも止めるか、組を作らない塊に入る。HTML のブロック 6・7 の中の行は、fenceMarks がフェンスと読んでも空行で区切った塊にフェンスの行が入るので組にならない。容器（引用・箇条書き）の中のフェンスは前から `fenceOpen` で止まる。反対の向き（CommonMark がフェンスと読み、fenceMarks が読まない行。行の中の \r・U+2028・U+2029 の後ろのフェンスの記号）は、CommonMark ではその先がコードなので、組を作っても検査する範囲が広がる側（安全側）になる
- **試験**: `TestCodeRangesAcrossLines` の個別の入力に、Codex の 2 つ（字下げ 4 文字の形・`<div>` の形）と、本当のフェンスの中の `<!--`・容器の印の後ろのフェンス、`specFence` に当たらない 5 つの形（字下げ 4 文字・タブ・全角の空白の開き、字下げ 4 文字・後ろに全角の空白の閉じ）を足した。どれも未解決語と画像の参照の両方を拾うことを見る。直す前の版では 9 つとも両方が落ちた。`TestCodeRangesMatchPerLineWithoutCrossLineCode` の種類に `<pre>`・字下げ 4 文字のフェンス・タブのフェンス・後ろに全角の空白のあるフェンスを足し（44 種類・4 行で 3,748,096 件）、モデルにもフェンスの中の止める行と `specFence` の条件を入れた。4 行の比較では、止める行の後ろで組ができるには空行と 2 行の地の文が要るので、B41 の入力（5 行以上）はこの比較では表せない。直す前の版でも比較は通った（個別の入力で固定する）
- **残る制約**: 本当のフェンスの中に `<pre>`・`<!--` などの生の HTML の始まりや、容器の印の後ろのフェンスの形の行（箇条書きの印の後ろにフェンスの記号がある行・長いフェンスの中の短いフェンスの記号の行）があると、その後ろでは文書の終わりまで行をまたぐ組を作らない（安全側。CommonMark では組になる段落の語を、行ごとの判定で未解決語として 422 にしうる）。既知のインラインのコードを狭める制約と同じ向き

### B42（親ディレクトリの symlink と FIFO）

- **直し**: `checkPath`（[files.go](../../cmd/issuehub/files.go)）を足し、置き場から対象までの各要素を `root.Lstat` で 1 つずつ確かめる。途中の要素は通常のディレクトリか無い（無ければその先も無い）、末端は通常のファイルか無い。置き場の中を指す symlink も途中・末端とも拒む。書く前（checkout・push の取り出し直し・reviews kit・控え。`writeFileIn` はディレクトリを作る前と後に確かめる）と読む前（`changedFiles`・status・push が記録を開く所・控えを読む所・checkout の事前の照合）は、どれもこの関数を通る。読む口の `readFileIn` は、`checkPath` で通常のファイルと確かめてから、unix では O_NONBLOCK で開き、開いた物が通常のファイルで確かめた物と同じかを `os.SameFile` で見てから読む（FIFO・デバイス・ディレクトリを開いて待たない・読まない。確かめてから開くまでに FIFO に差し替えられても待たない）。push は送る前に全記録をこの経路で読むので、FIFO の記録で POST の前に止まり、ロックを外す
- **os.OpenRoot との関係**: `os.Root` は、置き場の外へ出る symlink（途中でも末端でも、`..` でも）を辿らずに誤りにする（前からの `TestWorkdirSymlinksDoNotEscape`）。置き場の中で解決する symlink は途中でも末端でも辿る。`root.Lstat` が辿らないのは末端だけなので、途中の要素は `checkPath` が 1 つずつ見て拒む
- **試験**: `TestWorkdirParentSymlinks`（checkout: 置き場の中を指す親の symlink・置き場の外を指す親の symlink・置き場の中を指す `.issuehub`。status と push: 記録の親と `.issuehub` が置き場の中を指す symlink。通常のディレクトリとまだ無いパスは通る）と `TestRecordPathFIFODoesNotBlock`（unix だけ。記録のパスが FIFO のとき、status・push・checkout がすぐ止まり、ロックが残らず、何も送らない）。直す前の版では、中を指す symlink の 3 つ（checkout の親・checkout の `.issuehub`・status）と FIFO の status（20 秒待った）が落ちた。外を指す親の symlink と、通常のディレクトリ・まだ無いパスは前の版でも通った
- **同種の洗い出し**（パスを組み立てて開く所）: 置き場の中はすべて `checkPath` を通る。置き場のロックは置き場の直下に O_EXCL で作る（symlink があれば作れずに止まる）。一式の空の判定（`emptyWorkdir`）は symlink を辿らずに数えるので、symlink や FIFO があれば空でない。`--body-file` などの利用者が指定した本文のファイルと、`dev readmodel` の照会のファイルは、利用者が選んだパスを読む口で（`/dev/stdin` のような特別なファイルも読めてよい）、置き場の決まりの外。管理のコマンドの書き出し（`ExportDir`）は、空の判定の後に `os.MkdirAll` と `os.WriteFile` で symlink を辿って書く。書き出し先は管理者が指定する空のディレクトリで、記録のパスは検査済みの ID と slug から作るので外へ出る `..` は無いが、同じ確かめを当てる直しは見送って起票した（I-new-export-dir-path-check）
- **残る制約**: 確かめてから書く・開くまでの間に経路を symlink に差し替えられる競合は残る（読む口は開いた物と確かめた物の同一を見る。書く口は rename の直前に確かめ直す）

### B43（書き込み API が JSON の後ろの余りを受ける）

- **直し**: `decodeStrict`（[api/write.go](../../internal/api/write.go)）は、最初の値を読んだ後にもう一度 `Decode` し、`io.EOF` だけを成功にする。後ろの空白と改行は許し、閉じ括弧（`]`・`}`）・2 つ目の値・不正な文字は 400
- **このデコーダーを使う口**: POST の 5 つ（`/records`・`/changesets`・`/issues`・`/notes`・`/records/{id}/ops/{op}`）。PATCH の口は無い
- **試験**: `TestDecodeStrictRejectsTrailingData`（`{"body":"note"}]`・`{"body":"note"}}garbage`・`}`・2 つ目の値・数・`x`・`null`・NUL で 400、後ろの空白と改行は通る）と、`TestWritesMatchOpenAPI` に API の層の 7 行（メモの `]` と `}garbage`・起票の 2 つ目の値・操作の口の `x`・変更のまとまりの `]`・記録を作る口の `}` が 400、起票の後ろの空白と改行が 201）。直す前の版では `]`・`}garbage`・`}` の 3 つ（直接の呼び出しと API の層の 3 行）が落ち、メモが余分に 2 件入った
- **同種の洗い出し**: CLI の `getJSON`（[server.go](../../cmd/issuehub/server.go)）は成功の応答を `json.Decoder` で最初の値だけ読んでいたので、全部読んで `json.Unmarshal`（後ろの空白でない余りを誤りにする）に替えた（`TestGetJSONRejectsTrailingData`。直す前の版で余りのある 3 つが落ちた）。CLI の書き込みの応答・一覧の応答・設定（`issueflow.config.json`・照会のファイル・控え）は `json.Unmarshal` で読んでいて、余りを誤りにする。誤りの応答の本文から案内を読む所は案内の文を拾うだけで、読めなければ状態の行を出す。先頭だけを見る入力の検査では、query の欄を `q.Get`（先頭の値）で読んでいたので、同じ名前を 2 回以上書いた要求（`?dryRun=&dryRun=1` は書き込みが dry-run にならずに保存されていた）を 400 にした（`TestQueryRejectsRepeatedKeys` と `TestWritesMatchOpenAPI` の「dryRun の重複」。直す前の版で落ちた）。認証の見出しは `Bearer ` を外した残り全体を前後の空白を除いて照合する。記録の ID はパスの値の全体で引き、プロジェクトの ID・token の名前・opId・画像の名前の正規表現はどれも `^…$` で全体に当て（Go の `$` は複数行の指定が無ければ文字列の終わり）、数（limit・at・cursor の中の版）は `strconv` で全体を読む

### 確かめたこと

- `gofmt -l` が空、`go build ./...`、`go vet ./...`（`GOOS=windows go vet ./cmd/issuehub/` も）
- `go test -count=1 -timeout 40m ./...`（DB と ai_edu の環境変数あり）
- `go test -race` を `./cmd/issuehub/`・`./internal/api/` に、`go test -race -short` を `./core/` に
