# Review: 課題の記録を issuehub の DB だけで持つ Plan の PR 3（コードレビュー・Codex の 6 回目）

| 項目 | 値 |
|---|---|
| レビュー ID | extract-issueflow-codex-code-review-06-e65049e0 |
| 作成日時 | 2026-12-09 14:18 JST |
| レビュアー | Codex |
| ブランチ | feature/extract-issueflow-pr3 |
| レビュー種別 | 実装 |
| 対象行 | PR 3 |
| 対象版 | e65049e0b789f55cecc09a1a731482c6530711cd |
| 比較元 | origin/main |
| 関連 PR | #5 |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0001 | PR 3 の再レビュー（Codex の 6 回目）。前回は R-new12-extract-issueflow-code-review（Codex の v5・BLOCKED・対象版 b7ff20cc）。その後に Claude Code の途中のレビュー R-new14-extract-issueflow-code-review（NEEDS WORK）がある |

## 依頼

PR 3 のコードの再レビューをしてください。

- 作業ディレクトリは issuehub のリポジトリで、レビュー対象のブランチ feature/extract-issueflow-pr3 をチェックアウトした worktree です
- 手順と観点は .claude/commands/issue-code-review.md に従ってください（ai_edu から写したルールです。ai_edu の構成（pnpm verify・apps/web・Gitea・develop など）を指す箇所は、このリポジトリ（GitHub・基準のブランチ main）に読み替えてください）
- 対象: outputs/plans/P-0001-extract-issueflow.md の PR 3（実装計画の 3 と PR 3 の自動テスト）。差分は git diff origin/main...HEAD のうち outputs の外です
- 前回のレビューは outputs/reviews/R-new12-extract-issueflow-code-review.md（Codex の v5・BLOCKED・対象版 b7ff20cc1e646dadfbe63a9872931263137147ed）です。その指摘（B26〜B28・N33）への対応が十分か、対応で新しい穴ができていないかを確かめてください。対応は同じファイルの末尾の「対応」の節にあります。前回の対象版からのコードの差分は git diff b7ff20cc1e646dadfbe63a9872931263137147ed HEAD -- . :!outputs で読めます
- その後に Claude Code の途中のレビュー outputs/reviews/R-new14-extract-issueflow-code-review.md（同じ製品の途中のレビュー・NEEDS WORK・対象版 52f5369c904c0679d1272c68a8e64d1d091960b0・B29・N34〜N38）があり、直しました。対応は同じファイルの末尾の「対応」の節にあります。この対応も確かめてください（同じ製品のレビューなので、最後の APPROVE はこの Review で決めます）
- 前回からの変更:
  - B26: 置き場への書き込み（本文・state.json・kit.json。checkout・reviews kit・push の取り出し直し）を cmd/issuehub/files.go の writeFileIn に集め、一時ファイル（名前は .issuehub-tmp- で始まる乱数）に書いて Sync してから os.Root の中で rename で置き換える。records checkout は、控えと違うファイル（未送信の編集）と控えに無いファイルがあれば何も書かずに止まる。取り出し直しが止まったときは、別の置き場に records checkout して差分を移すと案内する
  - B27: コードの範囲の判定を core/write.go の codeRanges に作り直した。本文を 1 回たどり、段落ごとにバッククォートの連なりを並べ、同じ長さの次の連なりを後ろから引いておく。語と画像の参照は、行ごとに当たりとコードの範囲を前から 1 回ずつたどる（eachOutsideCode）。処理量は本文の長さに比例する
  - B28: インラインのコードは、同じ長さのバッククォートの連なりで閉じ、同じ段落の中なら行をまたぐ。段落の終わりまで閉じない連なりはコードにしない。置き換え・解決できない語・records push の注意・画像の参照（ShotRefs）が同じ判定を通る
  - N33: 取り除いて作り直す系譜の生成行は直前の行の改行にそろえ、人が書いた行はその行の改行のまま残す（OpenAPI の Change の body の説明に、生成行は例外と書いた）
  - B29: records checkout は書く前に、この checkout で控えから外れる記録（同じ ID で slug が変わった記録の前のファイル）も照らし、ファイルがあって控えの SHA-256 と違えば何も書かずに止まる。控えのままの前のファイルは、新しい本文と控えを書いた後に消す。別のプロジェクトか別の世代（作り直し）の控えがある置き場への checkout は常に止め、別の置き場を案内する
  - N34: 段落の区切りを core/write.go の blockBreak にまとめ、区切り線・setext の下線・引用の行・HTML のブロックの始まりを足した。字下げは 0〜3 文字に限り、見出しの判定は前後とも同じ正規表現にした
  - N36・N38: 案内の文を今の動きに合わせた（作り直された後は別の置き場に checkout して差分を移す。止まったときは、編集を捨てるならそのファイルを消してから流し直す、を足した）
  - N37: 一時ファイルは書く先と同じディレクトリに作る。書く先が symlink か通常のファイルでなければ、指す先が置き場の中でも書かずに止まる（checkout は書く前の照らし合わせで止める）。元のファイルがあればそのモードを継ぐ。残った一時ファイルの掃除は置き場のすべてのディレクトリをたどる。reviews kit の空の判定は空のディレクトリ・ロック・一時ファイルを数えない
- Plan が決めておらず、実装で決めた点（Plan の契約に合っているかを見てください）:
  - 段落の区切り: 空行・フェンス・箇条書きの行（前で区切る）と、1 行で 1 つのブロックの行（見出し・表の行・引用の行・HTML のブロックの始まり・区切り線・setext の下線。前後で区切る）。引用の中と HTML のブロックの中は段落として読まず行ごとに閉じる（前の行ごとの判定と同じ結果になる側）。バックスラッシュでのバッククォートの打ち消しは見ない（前の判定と同じ）
  - コードの範囲の判定を 1 つにしたのは、置き換えと解決できない語・records push の注意・画像の参照まで。issueflow と同じ読み方を保つ読み取り側（core/review.go の Review の HTML コメントの取り除き（stripComments と findBacktickRun。行ごとのインラインのコード）・フェンスの判定（fenceMarks・fencedLineIndexes）・検証の手順の画像の検査（core/assets.go））は、変えると照合と parity の試験が崩れるので変えていない。新しい判定もフェンスは fenceMarks を使う
  - records checkout が既にあるファイルを上書きするのは、控えの本文のままのときと、取り出す本文と同じときだけ（Plan のコマンドの表の checkout は上書きを決めていない）。slug が変わった記録の前のファイルは、控えのままなら消し、控えと違えば止まる。別のプロジェクト・別の世代の控えがある置き場には書かない（どの記録が送り済みかを前の世代の控えだけでは決められないため）
  - 置き場の書き込みは symlink を辿らない（止まる）。元のファイルのモードは継ぎ、所有者とハードリンクは継がない。Windows で rename が失敗したときは一時ファイルを消して誤りを返し、元のファイルは元のまま残る（Windows では流していない）
  - 前回までに決めた点（新しい行の改行・更新の語はそのまま保存・issue-update の images は起票の ID・作る起票の題名をそのまま持つ・取り出し直しの 1 本の流れ）は R-new12 の依頼のとおり
- 残る制約（直していないことは指摘にしてよいですが、受け入れの判断が誤りなら指摘してください）:
  - エディタとの競り合いは、置き換える直前の比較までしか防げない。比較してから rename するまでの間に保存されると上書きする
  - rename の前にプロセスが落ちると、一時ファイルが書く先のディレクトリに残る（次にロックを取ったときに消える）
  - rename は 1 ファイルずつなので、取り出し直しが途中で止まると、置き換えたファイルと置き換えていないファイルが混ざる。控えは送る前のままなので、次の push は 409 で止まり、同じ置き場への checkout は控えと違うファイルで止まる
  - 段落の区切りは CommonMark の全部ではない。段落を割り込めない 2. の行・インデントのコードブロック・バックスラッシュで外したバッククォート・引用の中の段落は、前の行ごとの判定と同じ結果になる側に倒した
- 起票の一覧（どれも outputs/issues/ にあります。直していないことは指摘にしてよいですが、見送りの判断が誤りなら指摘してください）:
  - I-new-shot-refs-code-check-unify（今回の新しい起票。R-new14 の N35）: 画像の参照の判定（書き込みの images の照合の ShotRefs と、検証の画像の検査の core/assets.go）を PR 4 で画像を受けるときにそろえる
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
  - I-new-update-refers-new-record: 更新する記録から、同じ変更で作る記録の番号を指す（今は 2 回の書き込みで行う）
  - I-new-placeholder-rewritten-line-ambiguous: 前からある語の行を、同じ所で似ていない行に書き換えたときの語の見分け。語の新旧の推定が無くなったので取り下げた（状態は やらない）
- 検査の流し方: Go は $HOME/sdk/go/bin にあります。go build ./... と go vet ./... と go test -count=1 ./... を流してください。DB を使うテストは環境変数 ISSUEHUB_TEST_DATABASE_URL（DB を作れる利用者の接続先）が無いと飛びます。ai_edu の記録を使うテストは ISSUEHUB_AIEDU_CLONE などが無いと飛びます。sandbox でネットワークが使えず DB に繋げない場合は DB を使うテストが飛ぶので、その旨と、どのテストを流せたかを Review の検証の節に書いてください
- 保存先: outputs/reviews/R-new13-extract-issueflow-code-review.md（この依頼文を書いた下書きです。この依頼の節は残し、判定と指摘を同じファイルに書いてください。仮の名前のまま、番号は振らないでください）
- 対象版: e65049e0b789f55cecc09a1a731482c6530711cd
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
| 最終判定 | BLOCKED | checkout で手元のファイルが消える経路と、作成時にコードの外の語を見落とす経路が残る |
| Plan 判定 | N/A | P-0001 の実装計画 3 と PR 3 の自動テストを実装の契約として照合 |
| 実装判定 | BLOCKED | B30〜B32 |
| 記録整理 | FOLLOW-UP | API の資源一覧と一式の引数の差は既存の起票で扱う |

## 指摘事項

| 重大度 | ファイル / 領域 | 指摘 | 推奨修正 |
|---|---|---|---|
| [BLOCKER] HIGH B30 | [files.go:392](../../cmd/issuehub/files.go#L392)・[files.go:404](../../cmd/issuehub/files.go#L404)・[files.go:432](../../cmd/issuehub/files.go#L432) | slug が変わった記録の旧パスを `check(r.ID, r.Path, "")` で検査するため、旧ファイルを空にした未送信の編集は `string(raw) == body` で通る。その後、控えから外してファイルを削除する。さらに、旧ファイルの比較は新しい本文と控えを書く前の一度だけで、それらを書いて Sync する間に旧ファイルを保存しても削除する。比較後に旧パスに新しく作られたファイルも同様。依頼にある rename 直前の競合に加え、別ファイルの書き込み全体が削除までの間に入る。 | 旧パスは存在する限り控えのハッシュとの一致だけで判断する。削除を続けるなら、削除直前に種類とハッシュを再確認し、差異があれば旧ファイルと編集を追跡できる控えを残して通知する。空にした旧ファイルと、新しいファイルの保存中に旧ファイルを編集するケースを試験に足す。 |
| [BLOCKER] HIGH B31 | [files.go:76](../../cmd/issuehub/files.go#L76)・[files.go:184](../../cmd/issuehub/files.go#L184)・[files.go:347](../../cmd/issuehub/files.go#L347) | 一時ファイルの掃除は置き場の全階層で、名前が `.issuehub-tmp-` から始まる非ディレクトリを削除する。作成時の乱数名や作成場所は確かめないので、たとえば既存の `notes/.issuehub-tmp-draft.md` も消える。掃除はプロジェクト・世代・置き場の種別の確認より先なので、checkout が「何も書いていない」と止まる場合や `records push --dry-run` でも起きる。既存試験は任意の接頭辞一致の名前を一時ファイルとしており、利用者のファイルが残ることを確かめていない。 | 置き場の種別を確かめたうえで、issuehub が作ったと識別できる一時ファイルだけを回収する。少なくとも走査先を実際に一時ファイルを作るディレクトリに絞り、生成した名前の完全形を照合する。別の用途の接頭辞一致ファイルを維持する試験を足す。 |
| [BLOCKER] MEDIUM B32 | [core/write.go:48](../../core/write.go#L48)・[core/write.go:105](../../core/write.go#L105)・[store/write.go:463](../../internal/store/write.go#L463) | HTML コメントの開始行を独立させても、複数行のコメントの中と終端は通常の段落として走査する。例えば `<!--`、開くバッククォートを含むコメントの本文、`-->`、解決できない採番用の語と閉じるバッククォートを含む地の文の順で空行なしに書くと、コメント内のバッククォートが後続の地の文のものと組になる。地の文の `{{new:missing}}` が未解決として検出されず、従来の行単位の判定なら返した 422 を返さない。push の注意と画像参照の照合も同じ範囲を使う。N34 の追加試験の HTML コメントは 1 行で閉じる。 | 複数行コメントでは、開始から終端までのバッククォートが外の段落と組にならないようにする。複数行コメントの直後の地の文に未解決語がある試験を足す。 |
| [NICE-TO-HAVE] MEDIUM N39 | [files.go:357](../../cmd/issuehub/files.go#L357)・[files.go:424](../../cmd/issuehub/files.go#L424)・[files.go:432](../../cmd/issuehub/files.go#L432) | checkout の事前確認は記録の本文パスだけを対象にする。たとえば `state.json` が置き場内の通常のファイルを指す symlink なら、`loadState` は読み込めるため本文を書き、最後に `writeFileIn` が控えの symlink を拒む。「何も書いていない」というエラーが出る一方、本文は更新済みで控えは古い。 | 本文を書く前に控えの書き先にも同じ種類の検査を行う。控えが読めないエラーは控えが無い場合と区別する。 |
| [NICE-TO-HAVE] MEDIUM N40 | [core/write.go:310](../../core/write.go#L310)・[core/assets.go:339](../../core/assets.go#L339)・[store/write.go:921](../../internal/store/write.go#L921) | N35 の判定差は実画像を保存できない PR 3 でも生じる。検証手順で複数行のインラインコードの中に画像リンクの記法を書くと、`ShotRefs` は参照なしで通し、書き込み中の厳格な `Render` は単一行の画像としてファイルを探す。実画像が無い PR 3 でも、この例示の保存は `check_failed` の 422 になる。従来からある検証側の判定で、今回もその側の結果は同じ。 | 読み取りの parity を保つ方針なら、N35 の起票に PR 3 でも例示が保存を妨げる条件を追記し、書き込みの両方の検査をそろえる際の試験に含める。 |

## 実装レビュー

| 対象 | 確認結果 |
|---|---|
| B26 | 本文・控え・一式は同じディレクトリの一時ファイルへの書き込み、Sync、close を経て rename する。既存の控えを直接切り詰める経路は閉じた。push 後の取り出し直しに失敗したときは別の置き場での復旧を案内し、同じ置き場での通常の非空の未送信編集は比較で止める。 |
| B27 | 同じ長さの次のバッククォートの連なりを段落ごとに逆順で求める。選んだ範囲は重ならず、語・画像の当たりと範囲は出現順に進める。元の範囲数と語数の積になる走査は消え、`TestCodeRangesAreLinear` は通った。 |
| B28・N34 | LF・CRLF をまたぐ同じ長さの連なり、閉じない連なり、依頼に挙げた区切り線・setext・引用・単一行 HTML コメントを試験で確認した。読み取り側のフェンスと Review 解析の互換性を保つ判断は妥当。CommonMark 全体を扱わない方針でも、複数行コメントをまたいで地の文を隠す B32 は残る。 |
| N33 | 再生成行は前行の改行を継ぐ。人の行は元の行番号から改行を取り、表が末尾の場合は末尾改行の有無を保つ。OpenAPI が再生成行の例外を記載している。専用の store 試験は DB が必要。 |
| B29 | 別プロジェクト・別世代の有効な控えは拒否する。slug 変更前の非空の編集は比較で止まる。旧パスの空の編集と削除時の再比較については B30。控えと本文が一致する場合に限る上書きと、異世代では別の置き場を使う運用は Plan のコマンド契約に合う。 |
| N35 | 実画像の保存・取り出しと検証画像の判定を PR 4 でそろえる範囲は妥当。画像の記法をコードで例示する場合には PR 3 でも判定差が出る。 |
| N36・N38 | 世代が変わった場合は別の置き場への checkout と差分の移し替えを案内する。本文の差で止まった場合は、編集を捨てるならファイルを削除して再実行できると案内する。 |
| N37 | 一時ファイルは書き先と同じディレクトリに作り、既存ファイルの基本の許可ビットを継ぐ。最終パスが symlink の場合は置き換えを拒む。ファイル単位で置き換え、途中で失敗した push は古い控えを使って競合を検出する方式と、別の置き場への復旧は妥当。再帰的な掃除の対象と控えの事前確認は B31・N39。 |

- 更新時の語の保持、作成する起票の題名の保持、`issue-update` の images に起票の実 ID を使う扱いは、前回の照合どおり作成時の採番規則と整合する。 [P-0001 の番号](../plans/P-0001-extract-issueflow.md#番号)・[前回の Codex Review](R-new12-extract-issueflow-code-review.md)
- 全件検査は 2026-12-09 の人の判断を適用した。画像の保存済み対応と画像付き Plan の計画行への判定転記は PR 4 の起票で扱える。API 一覧、一式の引数・版の管理、生成物だけによる競合、キャッシュ、再送試験、同内容の書き込みの版、同じ変更の中で更新から作成を指す使い方について、今回の差分から見送り判断を変える理由は見つからなかった。語の新旧の推定をやめたため、曖昧な行の起票を閉じた判断も整合する。 [P-0001 の判断ログ](../plans/P-0001-extract-issueflow.md#判断ログ)・[N35 の起票](../issues/I-new-shot-refs-code-check-unify.md)

## 運用・インフラへの影響

- 再レビュー 2 版の差分に migration やサービス設定の変更は無い。PR 3 の 0002 は既存プロジェクトに世代を振り、依頼中の印を偽で初期化する。DB を使う migration・凍結・再送は今回の環境では未実行。 [0002_writes.sql](../../migrations/0002_writes.sql)
- エディタが最終比較から rename までの間に書く競合と、ファイル単位の rename の途中で止まる制約は、案内と復旧手順を含めて受け入れられる。B30 の旧ファイル削除は最終比較を行わず、先行する全ての本文と控えの書き込みの後に削除する。別マウントと Windows の rename 失敗時の挙動はコードで照合した。

## 検証

- [x] HEAD は `feature/extract-issueflow-pr3` の `e65049e0b789f55cecc09a1a731482c6530711cd`。ローカルの `origin/main` は `a681e186a06d29f31c82f1b43d63a866938cce3b`。同じ対象版で判定済みの Codex Review は見つからなかった。`outputs/` を除いた基準との差分と、前回・途中レビューの対象版からの差分を確認した。両 Review の「対応」と P-0001 の実装計画 3・自動テストを照合した。 [前回](R-new12-extract-issueflow-code-review.md)・[途中](R-new14-extract-issueflow-code-review.md)
- [x] Linux の Go 1.27.4 で `go build ./...`、`go vet ./...`、`go test -count=1 ./...` は終了コード 0。JSON 出力で再集計し、トップレベル 48 件が合格（CLI 4、core 26、API 4、db 5、parity 6、store 3）。コード範囲の判定と処理時間比、改行を扱う core の操作、OpenAPI のルート整合性、parity の fixture を含む。
- [ ] `ISSUEHUB_TEST_DATABASE_URL` は未設定で、ネットワーク制限下では DB 接続を行っていない。DB を使うトップレベル 116 件と下位 4 件がスキップされた。checkout・push・一式の統合試験、生成行の混在改行の store 試験、書き込み API、migration・凍結・再送・SIGTERM の結合試験を含む。ai_edu 実データの 2 件は `ISSUEHUB_AIEDU_*` などが未設定で、SIGTERM の子プロセス用入口 1 件も単独起動でスキップされた。新規指摘はコードの分岐を追って確認し、個別の実行による再現は行っていない。
- [x] 3 つの比較元からの `git diff --check` が通った。D4 はこのリポジトリに実行器が無いため、隣接する ai_edu の読み取り専用の照合関数に同じ比較元を渡し、各 0 件だった。Go の試験差分も確認し、削除済み実装の不在だけを固定する追加は見つからなかった。

BLOCKED

## 対応

取り込んだ側（Claude Code）が書く。B30・B31 は前回の直しで足した「消す」動き（slug が変わった記録の古いファイルの削除・残った一時ファイルの掃除）から出たので、issuehub が利用者の置き場のファイルを消す動きをやめる方向で直した（消さなければ、消す前の確かめも競り合いも要らない）。B30〜B32・N39 は、指摘の壊れ方を再現する試験を先に書き、直す前の版で落ちることを見てから直した。N40 は起票の本文に追記した。直したコードは a845bff585a61dfd4a53f5f79c5eb12b5cd28f17（試験を除くコードは +133 −89）。

| 指摘 | 対応 |
|---|---|
| B30 | 直した。records checkout は slug が変わった記録の古いパスのファイルを消さない。古いパスにファイルがあるときは、控えの SHA-256 との一致だけで判定する（空のファイル・新しい本文との一致では通さない）。控えと違えば何も書かずに止まる。控えと同じなら、新しいパスに書き、控えを新しいパスに付け替え、古いファイルは残して「古い名前のファイルが残っている (<パス>)。要らなければ消す」と 1 行知らせる。消さないので、比較から削除までの間の競り合いは無くなった。試験 cmd の TestCheckoutDoesNotDropTakenRecords（古いファイルを空にした未送信の編集で止まって何も書かない・控えと同じ古いファイルは残り、知らせが出て、控えが新しいパスに付け替わる） |
| B31 | 直した。残った一時ファイルを走査して消す掃除（removeTempFiles）を消した。一時ファイルは、書き込みが失敗したときに自分が作った 1 つを消すだけで、プロセスが落ちて残った一時ファイルは消さずに残る。一時ファイルの名前は `.issuehub-tmp-` + crypto/rand.Text()（base32 の 26 文字）+ `.tmp` にし、reviews kit の空の判定が数えないのは、この完全な形に当たる名前だけにした（それ以外の `.issuehub-tmp-` で始まるファイルは普通のファイルとして数える）。試験 cmd の TestWorkdirKeepsFilesWithTempPrefix（`notes/.issuehub-tmp-draft.md` と完全な形の残った一時ファイルが、checkout・止まった checkout・push --dry-run・push の後も残る。利用者のファイルのある置き場への一式は空でないとして止まり、ファイルは残る。完全な形の一時ファイルだけの置き場への一式は通り、一時ファイルは残る）・TestTempName（作った名前は完全な形に当たり、同じ接頭辞の利用者の名前は当たらない） |
| B32 | 直した。blockBreak が行をまたいで HTML のかたまりを持つようにした: `<!--` の行から `-->` を含む行までの複数行のコメントと、`<` で始まるほかの行（HTML のブロックの始まり）から空行の前までを、1 行で 1 つのブロックとして扱う。かたまりの中の各行はその行の中だけでコードを判定する（前の行ごとの判定と同じ結果）。コメントが閉じないまま文書が終わると、終わりまで行ごとに判定する。試験 core の TestCodeRangesAcrossLines に、Review の入力（複数行のコメントの直後の地の文の `{{new:zz}}` が解決できない語になる）・閉じないコメント・HTML のブロックを足した。あわせて TestCodeRangesMatchPerLineWithoutCrossLineCode を足した（下の「行ごとの判定との比べ」） |
| N39 | 直した。loadState は、控え（state.json・kit.json）の書き先が symlink か通常のファイルでなければ読む時点で止まり、控えが無いことは errNoState で返す。records checkout は控えが読めない（壊れている・symlink）と何も書かずに止まり、控えが無いときだけ新しい置き場として書く。push は控えを読む時点で止まる。reviews kit は本文を書く前に kit.json の書き先を確かめる（空のディレクトリは空と数えるので、同じ名前のディレクトリがありうる）。書き先の確かめは 1 つの関数 writeTarget にまとめ、writeFileIn・checkout の照らし合わせ・loadState が使う。試験 cmd の TestStateTargetCheckedBeforeWriting（state.json が置き場の中の通常のファイルを指す symlink なら、checkout は本文を書かずに止まり、push も書かずに止まる。壊れた state.json の置き場への checkout は「読めない」で止まって何も書かない） |
| N40 | 起票 I-new-shot-refs-code-check-unify の本文に、PR 3 でも検証の手順の複数行にまたがるインラインのコードの中の画像の記法が check_failed の 422 で保存を妨げる条件と、1 行で閉じるコードかコードフェンスに書けば保存できることを足し、PR 4 の試験に例示だけの本文を含めると書いた |

消したコード: removeTempFiles（置き場の全階層の `.issuehub-tmp-` で始まるファイルの削除）と lockWorkdir の中のその呼び出し、checkout の古い名前のファイルの削除（root.Remove）とその失敗の警告。

置き場の経路に残るファイルを消すコード（`root.Remove`）は 2 つだけ:

- writeFileIn の失敗のとき、自分が今作った一時ファイル（O_EXCL で作った乱数の名前）を消す
- lockWorkdir が返す unlock で、自分が O_EXCL で作ったロックのファイル（`.issuehub.lock`）を消す（ロックを外すために要る。依頼の「一時ファイルの後始末だけ」の例外として残した）

行ごとの判定との比べ: 試験の中に行ごとの判定（51c71ed8 の codeSpans と同じ。フェンスの行は行全体）を参照の実装として持ち、21 種の行（地の文・バッククォートの連なり・解決の要る語・区切り線・setext・引用・表・見出し・箇条書き・1 行のコメント・閉じないコメント・HTML のブロック・空行・フェンス・字下げ 4 文字の `#`・空白の無い `#`）の 4 行の全部の並び（194481 件）を今の codeRanges と比べる。差が出てよいのは、段落の中で続く 2 行（前が地の文か箇条書き、後ろが地の文で、コメント・HTML のブロック・フェンスの中でない）にまたがるコードがあるときだけ（今の版で 34020 件。意図した差）。直す前の版（7cb03192）では、行をまたぐコードで説明できない差が 3765 件出た。全部が次の 2 種で、どちらも不具合として直した:

- 閉じない HTML コメントの始まり（`<!-- \`c`）の後の行: コメントの中と `-->` の行を段落として読み、中のバッククォートが外の地の文と組になった（B32）
- HTML のブロックの始まり（`<div> \`v`）の後の行: 始まりの行だけを独立させ、続く行を段落として読んだ（B32 と同じ直しで、空行までを行ごとに判定する）

残る制約:

- プロセスが落ちて残った一時ファイル（完全な形の名前）は置き場に残る。records status は数えず、reviews kit の空の判定も数えない。消すのは利用者
- slug が変わった記録の古いファイルは、控えと同じなら置き場に残る（控えには載らず、知らせだけが出る）
- 段落の区切りは CommonMark の全部ではない（段落を割り込めない `2.` の行・インデントのコードブロック・バックスラッシュで外したバッククォート・HTML のブロックの種類の細かい終わり方は、前の行ごとの判定と同じ結果になる側に倒した）

検査: `go build ./...`・`go vet ./...`・`gofmt -l .`（出力なし）。`go test -count=1 ./...`（`ISSUEHUB_TEST_DATABASE_URL` と `ISSUEHUB_AIEDU_CLONE`・`ISSUEHUB_AIEDU_SHA`・`ISSUEHUB_ISSUEFLOW_BIN` を付けた）は全 package が ok（store 526 秒・cmd 322 秒・db 88 秒・api 73 秒・core 11 秒・parity 10 秒）。ai_edu の記録の 2 件（TestBacklogMatchesIssueflowOnAIEdu・TestIssueCreateWithin3sOnAIEdu）は PASS。飛んだのは子プロセス用の入口 TestServeSigtermChild だけ。全体を流している間に checkout の重複した確かめ（loadState が確かめる控えの書き先）を 1 行消したので、その後の版で `./cmd/issuehub` を通しで流し直して ok。`-race -count=1` は `./core` 全体と、`./cmd/issuehub` の `TestCheckout|TestPush|TestWorkdir|TestKit|TestReviewKit|TestStateTarget|TestTempName` が ok。直す前の版で、TestWorkdirKeepsFilesWithTempPrefix（checkout の後に利用者のファイルが消える）・TestStateTargetCheckedBeforeWriting（本文を書いた）・TestCheckoutDoesNotDropTakenRecords（空にした古いファイルで終了コード 0）・TestCodeRangesAcrossLines（複数行のコメントと HTML のブロック）・TestCodeRangesMatchPerLineWithoutCrossLineCode（閉じないコメント）が落ちることを見た。
