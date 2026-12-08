# Review: 課題の記録を issuehub の DB だけで持つ Plan の PR 3（コードレビュー・Codex の 4 回目）

| 項目 | 値 |
|---|---|
| レビュー ID | extract-issueflow-codex-code-review-04-efbf2fa0 |
| 作成日時 | 2026-12-09 05:53 JST |
| レビュアー | Codex |
| ブランチ | feature/extract-issueflow-pr3 |
| レビュー種別 | 実装 |
| 対象行 | PR 3 |
| 対象版 | efbf2fa02b003de0be6be507c4655ac6169d1a01 |
| 比較元 | origin/main |
| 関連 PR | #5 |
| 取得元 | ローカル作業ツリー `/home/sdt_op/issuehub` |
| 対象head SHA | efbf2fa02b003de0be6be507c4655ac6169d1a01 |
| 対象base SHA | a681e186a06d29f31c82f1b43d63a866938cce3b |
| 対象Plan SHA256 | 5f4fe9100e0ceda558aa39aafff3ca62e80a5429c58db3ebcdd4f153d0adf3e5 |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0001 | PR 3 の再レビュー（Codex の 4 回目）。前回は R-new7-extract-issueflow-code-review（Codex の v3・BLOCKED・対象版 a73738a9） |
| 派生先 | I-new-update-refers-new-record | 生成 |

## 依頼

PR 3 のコードの再レビューをしてください。

- 作業ディレクトリは issuehub のリポジトリで、レビュー対象のブランチ feature/extract-issueflow-pr3 をチェックアウトした worktree です
- 手順と観点は .claude/commands/issue-code-review.md に従ってください（ai_edu から写したルールです。ai_edu の構成（pnpm verify・apps/web・Gitea・develop など）を指す箇所は、このリポジトリ（GitHub・基準のブランチ main）に読み替えてください）
- 対象: outputs/plans/P-0001-extract-issueflow.md の PR 3（実装計画の 3 と PR 3 の自動テスト）。差分は git diff origin/main...HEAD のうち outputs の外です
- 前回のレビューは outputs/reviews/R-new7-extract-issueflow-code-review.md（Codex の v3・BLOCKED・対象版 a73738a9a1cc163366dc6afe6e3fcdd48e156534）です。その指摘（B15〜B17・N19）への対応が十分か、対応で新しい穴ができていないかを確かめてください。対応は同じファイルの末尾の「対応」の節にあります。前回の対象版からのコードの差分は git diff a73738a9a1cc163366dc6afe6e3fcdd48e156534 HEAD -- . :!outputs で読めます
- その後に Claude Code の途中のレビューが 2 回ありました（同じ製品のレビューで、最後の APPROVE には数えません）。それぞれの指摘と、末尾の「対応」の節も読んでください:
  - outputs/reviews/R-new8-extract-issueflow-code-review.md（BLOCKED・B18・B19・N20〜N24・対象版 c50dd5dc）
  - outputs/reviews/R-new9-extract-issueflow-code-review.md（BLOCKED・B20・N25・N26・対象版 73535f5a）
- 前回からの変更の要約:
  - B15: wontdo の取り消しは、起票の本文（## 系譜 の表より後ろ）のコードフェンスの外で、やらない理由: で始まる最後の行とその直前の空行だけを外し、ほかは改行も含めて変えない。付ける側も今の本文を変えずに末尾へ空行と理由の行を足す
  - B16: 起票済みの ng-issue は、既にある起票の ID と、同じロックの下で読んだ世代と版を返す（ロックを放してから読み直さない）
  - B17: 一式の push は、対象の Plan を読めなかったときもプロジェクトの世代を読み直し、kit.json と違えば計画行を組まずに下書きだけを kit.json の世代で送って 409 generation_mismatch を受ける。同じ世代か確かめられなければ何も送らない
  - B18: 操作の口は組み立てた全文を {{id}}・{{new:<key>}} の置き換えに通さない。ng-issue の印だけ、番号を振った後にその 1 か所に書く。全文の更新は新しく足した語だけを置き換える（判定の方法は下の N25）
  - B19: 一式の置き場の records push は送る下書きの ID を --draft <ID> で受ける。kit.json の下書きと違う・--draft が無ければ何も送らない。控えの全記録の版が一式の版と同じ・下書きの記録がちょうど 1 つ・変わったファイルが下書きだけ、も確かめる。reviews kit は --draft を含めた push のコマンドを出す
  - B20: push の後に手元のファイルが変わっていたときの控えは、送った本文と、送った変更のまとまりの版（応答の version）と、その版で入った改訂の組にし、案内の版も同じにする。取り出し直しは全部の記録の扱いを決めてから書く
  - N19: 操作の口の images は欄の有無で決め、受けない操作と起票済みの ng-issue は空のオブジェクトでも 422 invalid_image_ref。null は欄が無いのと同じ
  - N20: 操作は前の本文の行ごとの改行を保って継ぎ直す（改行が混ざった本文で、変えた行の外の改行を変えない）
  - N21: OpenAPI のエラーの code の一覧に not_found・method_not_allowed・internal を足した
  - N22: 本文が変わらない操作で版が増える件は、Plan に決まりが無いので起票した（下の一覧）
  - N23: push は取り出し直す前に手元のファイルを読み直し、送った本文と違えば上書きせずに案内を出す
  - N24: decide は理由が要り、空（空白だけを含む）なら 422 invalid（API・コマンドとも core の Decide を通る）
  - N25: 新しく足した語の判定を、前の改訂との行の差分の塊ごとにした（下の「実装で決めた点」）。起票の口（POST /issues。notes promote が使う）の題名は置き換えずにそのまま持つ
  - 横に洗って直した 1: 通常の push が送った後に取り出し直す記録の世代を見ていなかった。世代が違えば置き場と控えを書かずに止まる（B17 と同じ見方）
  - 横に洗って直した 2: wontdo の付ける側が末尾の空行を詰めていた。今の本文を変えずに足し、取り消しで外せない所（## 系譜 が無い・末尾のフェンスが閉じていない）には足さずに 422 にする（B15 と同じ見方）
- Plan が決めておらず、実装で決めた点（Plan の契約に合っているかを見てください）:
  - wontdo が 422 で断る条件: 足す理由の行が起票の本文のフェンスの外に来ないとき（## 系譜 が無い・末尾のコードフェンスが閉じていない）。取り消しで外せない形を作らない
  - images の有無の判定: 欄があれば（空のオブジェクトでも）指定ありとして扱い、null は欄が無いのと同じ
  - 操作の口は全文を置き換えない: 操作は指定の行だけを変えるので、組み立てた全文の地の文にある {{id}}・{{new:<key>}} を置き換えない。ng-issue の印だけは、作った起票の ID を番号を振った後に書く
  - 全文の更新（changeset の update・records push・issue-update）で新しく足した語だけを置き換える判定: 前の改訂との行の差分（並びを保つ最長の共通部分。空行は目印にしない。先頭と末尾の同じ行を除いた間の行の数の積が 1<<20 を超えるときは間を 1 つの塊にする）で変わらない行の語は残す。前の改訂で消えた行と同じ中身の行（動かした行）の語も残す。変わった塊の中では、消えた行ごとに、語を除いた先頭と末尾が最も長く同じ新しい行を対にしてその行の語を残し、残りは消えた行の語の数だけ塊の先頭から残す。区別できない形は置き換えない側に倒す（前からある地の文を黙って書き換えないことを優先する）。前の改訂と同じ本文の送り直しは 1 バイトも変えない
  - メモは置き換えない: Plan の「番号」の節は作る記録の置き換えだけを決めていて、メモについて書いていないので、メモの本文は書いたまま保存する。起票の口の題名も人が書いたまま持ち（メモの題名から起こすときにメモの文字を変えない）、置き換えるのは本文だけ
  - 一式の push の --draft: Plan のコマンドの表に無い引数。kit.json はレビュアーが書ける所にあるので、送る Review を起動する側が引数で決める（表に足すのは起票した）
  - push の後に手元が変わっていたときの控え: 送った本文と送った変更のまとまりの版の組にし、次の push で送った後の変更だけを送れるようにする（別の人がその間に変えていれば次の push が base_conflict で受ける）
  - decide の理由: Plan のコマンドの表の --reason <理由> を要る引数と読み、空なら 422
  - 前回までに決めた点（置き場のロック・画像を取らない操作の images・起票済みの ng-issue・wontdo の取り消しが外す行の形・images の {{id}} の指す先・記録ごとの取得版と最小の base・置き場の混在の禁止・本文でない欄の 1 MiB）は R-new7 の依頼のとおり
- 起票の一覧（どれも outputs/issues/ にあります。直していないことは指摘にしてよいですが、見送りの判断が誤りなら指摘してください）:
  - I-new-write-check-scope: 書き込みが全件を検査していて、Plan の「検査の範囲」と違う。人の判断（2026-12-09）で PR 3 では今の実装のままにした
  - I-new-write-check-files-from-stored-images: 書き込みの検査の Files を、保存済みの画像の対応から引く（PR 4）
  - I-new-reshape-revision-base-conflict: 生成物の行の形だけを書き直した改訂で、base_conflict と計画行の写しの「今の改訂と違う」を起こさない
  - I-new-api-resource-list-read-paths: Plan の「API の決まり」の資源の一覧に、PR 3 で足した読む口 5 つを足す
  - I-new-plan-row-copy-with-images: 画像の参照のある Plan でも、一式の判定を計画行に写す
  - I-new-review-cache-recent-order: Review の解析の控えを、使った順で捨てる
  - I-new-retry-test-head-advanced: 世代だけ変えた再送の試験で、先頭の版を進めてから世代を変える
  - I-new-unchanged-write-keeps-version: 本文が変わらない操作で版を増やさない（N22）
  - I-new-plan-command-table-kit-draft: Plan のコマンドの表と「Codex のレビュー」の 4 に、一式の push の --draft を足す（B19）
  - I-new-kit-version-tamper-overwrites-draft: 一式の版を、レビュアーの書けない所から決める（N26）
  - I-new-placeholder-rewritten-line-ambiguous: 前からある語の行を、同じ所で似ていない行に書き換えたときの語の見分け（N25 で残る形）
- 検査の流し方: Go は $HOME/sdk/go/bin にあります。go build ./... と go vet ./... と go test -count=1 ./... を流してください。DB を使うテストは環境変数 ISSUEHUB_TEST_DATABASE_URL（DB を作れる利用者の接続先）が無いと飛びます。ai_edu の記録を使うテストは ISSUEHUB_AIEDU_CLONE などが無いと飛びます。sandbox でネットワークが使えず DB に繋げない場合は DB を使うテストが飛ぶので、その旨と、どのテストを流せたかを Review の検証の節に書いてください
- 保存先: outputs/reviews/R-new10-extract-issueflow-code-review.md（この依頼文を書いた下書きです。この依頼の節は残し、判定と指摘を同じファイルに書いてください。仮の名前のまま、番号は振らないでください。計画レビューの R-new10-extract-issueflow-review.md とは別のファイルです）
- 対象版: efbf2fa02b003de0be6be507c4655ac6169d1a01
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
| 最終判定 | BLOCKED | 通常の push で手元の変更を失う経路と、全文更新でプロジェクトの書き込みを長時間止める経路が残る |
| Plan 判定 | N/A | P-0001 の実装計画 3 と PR 3 の自動テストを契約として照合 |
| 実装判定 | BLOCKED | B21〜B25 |
| 記録整理 | FOLLOW-UP | 資源一覧と kit のコマンド表などの差は既存の起票で追う |

## 指摘事項

| 重大度 | ファイル・行 | 指摘 | 推奨修正 |
|---|---|---|---|
| [BLOCKER] HIGH B21 | [files.go:495](../../cmd/issuehub/files.go#L495)・[files.go:511](../../cmd/issuehub/files.go#L511) | 複数記録の push で、先に取得したファイル A が送信時と同じなら、上書きするフラグが立つ。その後ファイル B の GET を待つ間にエディタで A を保存しても、書き込みループは A を読み直さず上書きする。置き場のロックはエディタの保存を止めない。N23 の試験は 1 ファイルだけで、保存もそのファイルを比較する前に済ませるため、この変更消失を検出しない。 | サーバから必要な本文と送信版の改訂をそろえた後、各ファイルを置き換える直前に送信本文と照らす。差があればファイルを保持し、控えは B20 の送信版・送信本文・送信版の改訂へ進める。複数ファイルで B の取得中に A を編集する回帰テストを足す。 |
| [BLOCKER] HIGH B22 | [core/write.go:170](../../core/write.go#L170)・[core/write.go:234](../../core/write.go#L234)・[core/write.go:274](../../core/write.go#L274)・[store/write.go:286](../../internal/store/write.go#L286) | 行数の積の上限は LCS だけに効く。上限を超えて差分の中央を 1 塊にした後も、語を含む旧行ごとに新しい塊の全候補を走査し、比較ごとに正規表現とルーン変換を実行する。新本文に語が 1 個も無くてもここを通る。本文が 5 MiB 以下でも比較回数は行数の積に増え、処理中は同じプロジェクトの書き込みと凍結が行ロックを待つ。通常の負荷計測で見送った全件検査とは別の問題。 | 語が無い場合は終了し、候補の前処理を各行で一度にする。類似行の探索にも比較量の上限を設け、超えたら語を保持する線形の処理などに切り替える。規模の大きい置換でも比較量に上限があることを試験する。 |
| [BLOCKER] MEDIUM B23 | [files.go:492](../../cmd/issuehub/files.go#L492)・[files.go:505](../../cmd/issuehub/files.go#L505)・[files.go:534](../../cmd/issuehub/files.go#L534)・[read.go:387](../../internal/store/read.go#L387) | 手元が変わっていた分岐は本文 GET の世代だけを照合し、送信版の改訂の一覧は別の GET で引く。両 GET 間で同じプロジェクトが作り直され、同じ記録 ID と版番号が再利用されると、改訂一覧の `Generation` を見ないため、新世代の改訂を旧世代の送信本文・版の控えに保存する。カーソルの世代検査では初回ページを守れない。 | 送信結果の世代を基準に、改訂一覧のすべてのページで `Generation` を照合し、不一致なら書き込みループに入る前に止める。本文 GET と改訂一覧 GET の間で作り直されたケースを試験する。 |
| [BLOCKER] MEDIUM B24 | [ops.go:309](../../core/ops.go#L309)・[ops.go:374](../../core/ops.go#L374)・[ops.go:414](../../core/ops.go#L414)・[jsstr.go:95](../../core/jsstr.go#L95)・[store/ops.go:138](../../internal/store/ops.go#L138) | `KeepLineEndings` が戻すのは同じ先頭・末尾と行数の等しい中間だけ。混在した本文で `decide` が論点の行を編集し、離れた判断ログへ行を挿入すると、中間の未変更の LF が CRLF に変わる。同様に `wontdo` はヘッダの状態変更と末尾の行追加をまとめて復元するため、その間の改行を保てない。また、改行で終わらない起票では、付ける側が元の最終行に補った改行を取り消し側が残す。現在の往復テストは改行で終わる入力だけ。 | 各操作の編集箇所を行末込みの元テキストに適用し、触らない行と行末をそのまま継ぐ。元の末尾に改行がある場合と無い場合を区別できる形で理由を足し、取り消しで復元する。離れた 2 箇所の変更と、中間に LF/CRLF が混じる場合をバイト比較で試験する。 |
| [BLOCKER] MEDIUM B25 | [core/write.go:178](../../core/write.go#L178)・[core/write.go:184](../../core/write.go#L184) | N25 の類似度が同点なら、先に現れた行だけが既存行と対になる。たとえば元が `仕様 {{id}} の例` で、その直前に `仕様 {{id}} の例を追加` を足し、元の行を `仕様 {{id}} の例を更新` に変えると、両方の類似度が同じになる。追加行の語を残し、更新した既存の地の文の語を記録 ID に置き換える。「区別できない形は置き換えない側に倒す」という今回の判断に反し、既存の文書を黙って変える。 | 同点や複数の旧行が競合する場合は、どの出現が新規か確定できるまで候補中の語を残す。既存行と追加行を前後入れ替えても、どちらの順序でも既存の語が書き換わらない試験を足す。 |

## 実装レビュー

| 前回の指摘 | 対応の確認 |
|---|---|
| B15 | 系譜の表より後ろの、フェンス外にある最後の理由行と直前の空行を選ぶようになった。コード例を消す元の経路は閉じた。系譜が無い場合とフェンスが閉じていない場合を 422 にする扱いは、理由を後から外せる形に限る点で操作表と整合する。改行の保持は B24。 |
| B16 | 既存起票 ID と版・世代をロック内の同じモデルから応答に写す。通常と dry run はその結果を返し、ロック解放後のプロジェクトの再取得は無い。 |
| B17 | 下書き確認後に Plan を読めなくても、異世代が確認できれば旧世代付きで下書きだけを送る。同世代または世代不明なら送信しない。本文 GET で異世代を読んだ通常 push も置き場を更新せず止まる。新設の改訂一覧の確認は B23。 |
| B18・N25 | 操作は組み立てた全文を展開せず、`ng-issue` の手順の印だけを採番後に確定する。メモと起票 API の利用者指定の題名をそのまま持つ扱いは、本文を介した作成記録間の参照およびメモのゆるい検査と両立する。全文更新で同じ本文・移動行を維持する経路は確認できた。類似行の探索量と同点の扱いは B22・B25。 |
| B19 | 同じプロジェクトで別の ID を下書きに選ぶ元の経路は `--draft` との照合で閉じた。下書き欄の欠落・重複、版の不一致、下書き以外のローカル差分も送る前に止める。起動側が ID を渡す手順はこの制約に合う。コマンド表の追記は既存起票で追える。 |
| B20・N23 | 手元の変更を検出した分岐では送信本文と `res.Version` を控えに使い、案内も同じ版を示す。サーバに別の編集が入ったときに控えがその版まで進む元の経路は閉じた。複数記録で照合から書き込みまでの間が開く問題と、送信版の改訂を引く際の世代は B21・B23。 |
| N19・N21・N24 | 非対応の操作と起票済みの `ng-issue` は `images: {}` も拒否し、`null` は省略と同じ。OpenAPI に 3 種類のエラーが加わった。空白だけを含む理由を `Decide` で 422 にする扱いはコマンド表の必須引数と整合する。 |
| N20・N22・N26 | 単一箇所の改行保持は改善した。離れた変更の組み合わせは B24。変更なしで進む版は Plan に定めがなく、起票で扱える。kit 内で版をそろえて改変した場合の競合回避は N26 の起票に対応する。B23 は kit を使わない通常 push の世代の問題。 |

前回までに決めた、同じ置き場の CLI 同士の排他、kit と通常の控えの混在拒否、記録ごとの取得版の最小を base にすること、作成記録が一意な場合の画像の `{{id}}`、本文以外の 1 MiB 上限を照合した。これらは PR 3 の契約と両立する。新しい問題は指摘事項に記載した。

## 運用・インフラへの影響

- migration は既存プロジェクトに世代を振り、既存 Review の依頼中の印は偽を既定にする。追加のプロジェクト従属テーブルは削除時に連鎖して消える。前回版から migration の差分は無い。 [0002_writes.sql](../../migrations/0002_writes.sql)
- 全件検査は 2026-12-09 の人の判断と既存の計測記録を確認した。保存済み画像と画像付き Plan への判定転記は PR 4 の作業と合わせて扱える。生成物の形による競合、資源一覧、Review キャッシュの順序、先頭版を進める再送試験も、既存起票の対応範囲を確認した。 [全件検査](../issues/I-new-write-check-scope.md)・[保存済み画像](../issues/I-new-write-check-files-from-stored-images.md)・[計画行への転記](../issues/I-new-plan-row-copy-with-images.md)・[生成物と競合](../issues/I-new-reshape-revision-base-conflict.md)・[資源一覧](../issues/I-new-api-resource-list-read-paths.md)・[キャッシュ](../issues/I-new-review-cache-recent-order.md)・[再送試験](../issues/I-new-retry-test-head-advanced.md)
- 変更なしの版、kit の引数の文書化、kit の取得版の確定、似ていない書き換え行の語の判定は既存起票を確認した。B25 は、似ている候補が複数ある場合にも既存の語が変わる問題。 [変更なしの版](../issues/I-new-unchanged-write-keeps-version.md)・[kit の引数](../issues/I-new-plan-command-table-kit-draft.md)・[kit の版](../issues/I-new-kit-version-tamper-overwrites-draft.md)・[書き換え行の語](../issues/I-new-placeholder-rewritten-line-ambiguous.md)

## 検証

- [x] HEAD とローカルの `origin/main` をヘッダの対象版・比較元 SHA と照合した。基準からの差分と前回の Codex 対象版 `a73738a9a1cc163366dc6afe6e3fcdd48e156534` からの差分を `outputs` の外で確認した。過去 3 件の指摘と対応を読んだ。同一対象版で判定済みの Codex コード Review は手元の記録に見つからなかった。
- [x] Go 1.27.4（Linux）で `go build ./...`、`go vet ./...`、`go test -count=1 ./...` はすべて終了コード 0。テストは個別集計のため `-json` 付きでも実行した。下位ケースまで実行されたトップレベルのテストは 44 件合格（CLI 4、core 24、API 4、db 5、parity 6、store 1）。理由行とコードフェンス、置き換えの差分判定、OpenAPI のルートとエラー一覧、レート制限を含む。
- [ ] `ISSUEHUB_TEST_DATABASE_URL` が未設定で、ネットワーク制限下で DB へ接続していない。トップレベル 103 件と、別の親テスト 2 件に属する下位ケース 4 件がスキップされた。うち ai_edu の実データを使う 2 件は `ISSUEHUB_AIEDU_CLONE` などが未設定。SIGTERM の子プロセス用エントリ 1 件も単独実行ではスキップされた。DB を使う kit と push の競合、起票済み `ng-issue` の世代、API の書き込み、migration・凍結・再送は未実行。B21〜B25 はコードを追って確認し、割り込みを入れた再現実行と処理時間の計測は実施していない。
- [x] 両方のコード差分で `git diff --check` は成功した。D4 は issuehub に実行器が無いため、隣接する ai_edu の読み取り専用の照合関数に対象ツリーと 2 つの比較元を渡した。両方 0 件。実行器は Go を認識しないため、Go の試験差分は目視で確認した。変更前に存在した部品の不在だけを固定する追加は確認できなかった。

BLOCKED

## 対応

取り込んだ側（Claude Code）が書く。5 件のうち 4 件（B22・B23 の一部・B24・B25）は前の直しで足した込み入った処理（語の新旧の推定・改行の後からの復元・取り出し直しの分岐）から出ていたので、継ぎ足さずに作りを単純にして種類ごと無くした。見送りなし。直したコードは 10fef586aa49ef8112af6b7c991bf3d1f1964001。

| 指摘 | 対応 |
|---|---|
| B21 | 直した。push の後の取り出し直しを 1 本の流れにした（[files.go](../../cmd/issuehub/files.go) の `cmdRecordsPush`）。(1) 送った全部の記録の本文と、送った版の改訂を先にそろえる。(2) ファイルを 1 つずつ、置き換える直前に読み直して送った本文と比べ、同じなら取り出した本文で置き換え、違えば残す。(3) 控えを最後に 1 回書く。控えは、置き換えた記録は取り出した本文・その版・その改訂、残した記録は送った本文・送った版・その改訂の組。分岐ごとに別の経路で控えを書かない。試験 cmd の TestPushComparesEachFileJustBeforeWriting（2 つの記録を送り、後の記録の GET の間に先の記録のファイルを書き換える。書き換えたファイルは残り、もう一方は取り出し直され、控えはどちらも送った版・改訂 2 で本文の組が合う）。エディタとの競り合いは、置き換える直前の比較までしか防げない。比較してから書き込むまでの数行の隙間に保存されると上書きする（ファイルの比較と置き換えを原子的に行う手段が無い）。 |
| B22 | 直した。語の新旧を推定する処理（`ReplaceAddedPlaceholders`・`addedPlaceholders`・行の差分・類似度）を消した。Plan の「番号」の節の決めに戻し、`{{id}}` と `{{new:<key>}}` を置き換えるのはその変更のまとまりで作る記録（本文・ヘッダ・系譜。コードの外。解決できない `{{new:…}}` は 422）だけにした。更新する記録（changeset の update・records push・issue-update・操作の口が組み立てた全文）は置き換えず、解決できない語にも数えず、送った文字のまま保存する（[store/write.go](../../internal/store/write.go) の `placeholders`）。比べる処理が無いので、更新は本文の長さに比例する。試験 store の TestLargeUpdateIsLinear（語を含む 5 MiB 弱の本文の更新が 20 秒以内で済み、送ったまま保存される。手元では約 3 秒）。 |
| B23 | 直した。取り出し直しの (1) で、本文の GET と改訂の一覧のすべてのページの `generation` を、送った結果の世代と照らし、1 つでも違えば何も書かずに止まる（[files.go](../../cmd/issuehub/files.go) の `revisionAt`）。試験 cmd の TestPushStopsWhenRecreatedBeforeRevisions（本文の GET の後・改訂の一覧の GET の前に作り直すと、置き場の本文と控えが変わらずに止まる）。 |
| B24 | 直した。後からの復元（`KeepLineEndings`）をやめ、行の中身と行ごとの改行を持つ土台（[jsstr.go](../../core/jsstr.go) の `lineDoc`）を作り、操作が書き換える関数（表のセル・ヘッダの値・状態・人が書く値・手順・判断ログ・論点・題名・本文・メモ・手順の起票の印・作るときの状態の行・置き換え）をすべてこの土台に通した。触らない行の中身と改行は元のバイト列のまま継ぐ。新しく書く行の改行は直前の行の改行にそろえる（先頭に足すときは次の行。改行の無い最後の行の後ろに足すときは、その行に本文で最初に出てくる改行を付け、足した最後の行を改行なしにする）。最後の行まで消すと、残った最後の行が消した最後の行の改行を継ぐので、`wontdo` は末尾に改行が無い起票でも付ける → 取り消すで元のバイト列に戻る。sync・assign の書き換え（issueflow と同じ出力を出す側）は今のまま。試験 core の TestOpsKeepEveryLineEnding（全部の操作を、LF・CRLF・混在・末尾に改行なしの 6 通りの入力に当て、変えた行と足した行のほかがバイト単位で同じで、中身は LF の入力に当てた結果と同じ。decide（論点の行と離れた判断ログ）と wontdo（ヘッダと末尾）を含む）・TestWontdoRoundTripKeepsBytes。 |
| B25 | 直した。B22 と同じ直しで、更新の語を推定で置き換える処理そのものが無くなった。試験 store の TestUpdateKeepsPlaceholders（同じ変更で key `a` の起票を作りつつ、既にある記録の更新に `{{id}}`・`{{new:a}}`・`{{new:zz}}` を書くと、更新は送ったまま保存され、作る記録の `{{id}}`・`{{new:a}}` は置き換わる）・TestPlaceholdersInProseAreKept（このリポジトリの P-0001 と R-0009 の行を持つ記録への操作と全文の更新が、地の文を変えない）。 |

決めた点:

- `ng-issue` の印・起票の口の題名・メモの本文の扱いは今のまま。issue-update の `images` のキーは起票の ID で書く（更新なので `{{id}}` は更新する記録を指さず、422 `invalid_image_ref`）。OpenAPI の説明を直した
- 更新する記録から同じ変更で作る記録の番号を指す使い方は、Plan の fixture・検証の手順・コマンドに無いことを確かめた（fixture の作る記録どうしは同じ変更の中で参照し、棚の系譜は人が既にある起票の ID を書く）。2 回の書き込みで行うものとして I-new-update-refers-new-record に起票した
- 起票 I-new-placeholder-rewritten-line-ambiguous は、作りを変えて要らなくなったので取り下げた（やらない）。ファイルを消すと、書き換えない Review（R-new9・この Review）と判断ログの参照が解決できず `assign` が止まるので、消さずに `やらない` にした

消したコード: core の `ReplaceAddedPlaceholders`・`addedPlaceholders`・`placeholderAt`・`commonLines`・`lineLikeness`・`KeepLineEndings` と、`Change` の `raw`。core/write.go は +21 −214。コード（試験を除く）全体で +201 −359（OpenAPI を含む）。

検査: `go build ./...`・`go vet ./...`・`gofmt -l .`（出力なし）。`go test -count=1 ./...`（`ISSUEHUB_TEST_DATABASE_URL` あり・ai_edu の記録の試験 `ISSUEHUB_AIEDU_CLONE` あり）は全 package が ok（store 314 秒・cmd 164 秒・api 61 秒・db 52 秒・core 8 秒・parity 8 秒。TestBacklogMatchesIssueflowOnAIEdu・TestIssueCreateWithin3sOnAIEdu が PASS）。`-race -count=1` は `./core ./internal/store` の置き換え・改行・操作・並行の試験と、`./cmd/issuehub` の `TestPush|TestKit|TestWorkdirLock|TestCheckout|TestWriteCommands` が ok。改訂の一覧の世代の確かめを外すと TestPushStopsWhenRecreatedBeforeRevisions が落ちることを見た。改行の土台を全部の行を同じ改行で継ぐ形に壊すと TestOpsKeepEveryLineEnding が落ちることを見た。
