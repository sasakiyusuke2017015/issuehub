# Review: 道具の棚（P-0005）PR 1b のコードレビュー（Codex・3 回目）

| 項目 | 値 |
|---|---|
| レビュー ID | agent-catalog-pr1b-codex-code-review-3-f62ac5bb |
| 作成日時 | 2026-12-24 12:12 JST |
| レビュアー | Codex |
| ブランチ | `feature/agent-catalog-pr-1b` |
| 対象版 | f62ac5bbab67f133cea437e7fabf9b6c22fc6de8 |
| 関連 PR | TBD |
| レビュー種別 | 実装 |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0005 | PR 1b |

## 依頼

```text
コードレビューをしてください（P-0005 の PR 1b の Codex のコードレビュー 3 回目。実装は Claude Code。2 回目（R-new5-agent-catalog-pr1b-code-review・NEEDS WORK・BLOCKER 1・NICE-TO-HAVE 1・対象版 f4ce949696b92d7d1bbb6bfb52e3a9f60d33a7f8）の B1 と N1 を直し、同じ種類の漏れを探して直した。その後に、人の決定 D139 で、人の門の比べ方の抜けも直した。マージ前の最後の APPROVE は実装者と別の製品が出すので、このレビューがそれに当たる）。

- 作業ディレクトリ: /home/sdt_op/issuehub-agent-catalog（git worktree・ブランチ feature/agent-catalog-pr-1b）。/home/sdt_op/issuehub（本体）と /home/sdt_op/ai_edu は読むだけ
- 手順と観点は /home/sdt_op/issuehub-agent-catalog/.claude/commands/issue-code-review.md に従う（Gitea・develop・pnpm verify の記述は、このリポジトリ（GitHub・main・Go）に読み替える。test-history-audit のスクリプトはこのリポジトリに無いので、足したテストが消したものを否定で固定していないかは目で見る）
- 対象版: f62ac5bbab67f133cea437e7fabf9b6c22fc6de8（コードを最後に変えた commit）。読む前に、git -C /home/sdt_op/issuehub-agent-catalog -c core.quotepath=off diff --no-renames --name-only f62ac5bbab67f133cea437e7fabf9b6c22fc6de8 HEAD の全行が outputs/ で始まることを確かめる（その後の commit は記録だけ。番号を振る commit と PR 番号を書く commit を含む。違えば読まずにその旨だけを返す）
- 重点の差分（2 回目の対象版からの差）: git -C /home/sdt_op/issuehub-agent-catalog diff f4ce949696b92d7d1bbb6bfb52e3a9f60d33a7f8 f62ac5bbab67f133cea437e7fabf9b6c22fc6de8 -- . :(exclude)outputs （10 ファイル。コードの commit は 3 つ）
  - bf79873bd3b46f3cca82a503213d78dc8410bd42: 2 回目の B1・N1 の直しと、同じ種類の漏れの直し（閉じていないフェンスで終わる構成・kit-value の余りのセル）と、起票していた試験の行の足し
  - 6b094fb54599c41b99352d9833206916d7baf62e: Claude Code のコードレビュー 4 回目の N1（1 つ前の直しで、CR で終わる改行の無い構成に節を足せなくなったこと）の直し
  - f62ac5bbab67f133cea437e7fabf9b6c22fc6de8: Claude Code のコードレビュー 5 回目の N1（採用の道具の状態と範囲の行に足した余りのセルが、人の門に掛からない。main から同じ動き）の直しと、改行の種類だけを変える更新が掛からないことの直し
- PR 1b の全体の差分: git -C /home/sdt_op/issuehub-agent-catalog diff 3c57d65896c4f4473fac10ed911ca7381b05a822 f62ac5bbab67f133cea437e7fabf9b6c22fc6de8 -- . :(exclude)outputs （3c57d65896c4f4473fac10ed911ca7381b05a822 は origin/main の先頭。HEAD の祖先ではないが、分岐元 220c9437fbea16afe985021061cbc53ea7e61bdc と中身は同じなので、2 つの版の差として読む）
- Plan: outputs/plans/P-0005-agent-catalog.md（計画レビューは Codex 16 回目が APPROVE。R-new11-agent-catalog-plan-review）。PR 1b の範囲と自動テストは実装計画の「2. PR 1b」、設計は「主体 ID」「人の門」「操作の口と API とコマンド」（「値の変わらない操作」と「base と null」を含む）「表（migration）」、決定は判断ログの D124・D128〜D130・D132〜D136・D138・D139（この直しで Plan の設計・実装計画・検証の本文は変えていない）。書き込みの手順・世代・操作の ID・token・API の決まりの正本は outputs/plans/P-0001-extract-issueflow.md
- 2 回目の指摘に対して変えた所（中身の説明は R-new5-agent-catalog-pr1b-code-review の「対応」の節。書いた側の説明なので、判定の根拠にはせずに手がかりとして使う）:
  - B1（ヘッダ表の見出しが状態か範囲で始まる道具で、状態と範囲を変えられない）: core/catalog_ops.go の setToolField が、readCatalogDoc の読んだデータの行だけを書き換える。共通の setHeaderField は変えていない。試験は core/catalog_ops_test.go の TestSetToolFieldsWritesTheReadRow・internal/store/catalog_ops_test.go の TestToolOpsHeadingNamedAsField・cmd/issuehub/catalog_cmd_test.go の TestManagerAs
  - N1（空の records の応答で、対象の改訂を要求の改訂と照らさない）: cmd/issuehub/write.go の checkResult が、tool-state と tool-scope のときだけ要求の改訂と照らし、違えば同じ opId で送り直す。構成の操作には掛けない（revision の意味が違う）。試験は cmd/issuehub/write_test.go の TestWriteRejectsSuccessNotForTheRequest
- 同じ種類の漏れを探して変えた所（作成の検査を通る文書で、書く行と読む行がずれるか、必ず断られるか、頼んでいないセルが変わるもの）:
  - 閉じていないフェンスで終わる構成は、節を足す kit-add と kit-value が必ず 422 だった。core/catalog_ops.go の insertCatalogRow が、フェンスを閉じてから節を足す。試験は core/catalog_ops_test.go の TestKitOpsMakeSections・internal/store/catalog_ops_test.go の TestKitOpsUnclosedFence
  - kit-value で値を変えると、行の余りのセルが消えた。値のセルだけを変える。試験は core/catalog_ops_test.go の TestKitOpsKeepExtraCells
  - 起票していた、構成の at が 0 のときの試験の行を internal/api/catalog_pins_test.go の TestPins に足した
- 人の門で変えた所（D139。I-new-catalog-gate-extra-cells の「対応」の節も、書いた側の説明）:
  - core/catalog.go の keepComparable: 採用の道具の前後を比べる形から、状態と範囲の行を行ごと除いていたのを、値だけを除くように変えた。項目の名前と、値の後ろの余りのセルは、読んだセルで比べる。空白と揃え方の違いと、2 行の置き場所の違いは、今までどおり差に数えない
  - 同じ形に、行ごとの改行の種類（LF と CRLF）を入れた。改行だけを変える全文の更新も、token では 403、人でも 409 になる
  - 試験は core/catalog_test.go の TestCatalogAdoptedFieldRows と TestCatalogAdoptedOneEdit・internal/store/catalog_ops_test.go の TestAdoptedToolExtraCells・internal/api/catalog_test.go の TestCatalogGateTableViaAPI・cmd/issuehub/catalog_cmd_test.go の TestManagerAs
- とくに見てほしいこと:
  1. 2 回目（R-new5-agent-catalog-pr1b-code-review）の B1 と N1 が閉じたか。1 件ずつ、指摘した壊れ方が今のコードと試験でどうなるかを自分で確かめて、根拠の行と一緒に書く。B1 は、見出しが状態か範囲で始まる採用済みの道具を廃止にでき、範囲も変えられること、同じ値では本文も改訂も変わらないこと、素の token は今までどおり人の門で止まること。N1 は、違う改訂の応答を成功にせず、正しい応答（--as・dryRun・opId の再送）を断らないこと
  2. 作成の検査を通る文書で、7 つの操作（tool-state・tool-scope・tool-delete・kit-add・kit-remove・kit-pin・kit-value）のうち、書く行と読む行がずれるもの、必ず断られるもの、頼んでいない行やセルを変えるものがまだ無いか（ヘッダ表と区切りの行の形・余りのセル・フェンス・節の有無と順・BOM・CRLF と LF と CR・パイプと円記号のエスケープ）
  3. フェンスを閉じてから節を足す直しが、2 回目の対象版で通っていた文書の結果を変えていないか。ほかの行の中身と、文書の改行の種類を変えていないか
  4. 人の門の比べ方を変えたことで、止めるべき変更が通る組か、通るべき操作が止まる組ができていないか。止めるべき変更は、採用の道具の本文の、状態と範囲の値と、2 行の空白・揃え方・置き場所のほかを変える更新（token は 403 human_required、人は 409 use_proposal で、何も入らない）。通るべき操作は、人の tools state と tools scope（余りのセルのある行・改行の混ざった本文・見出しの崩れた表を含む）、同じ値の操作、候補と試用の道具の直し、廃止の道具の状態と範囲の変更
  5. 直しが、書き込みの検査・値の変わらない操作の判定（同じ値なら版も改訂も足さない）・版の遅れの読みを変えていないか
  6. 足した試験が、直す前の実装で落ちる形になっているか。PR 1b の自動テストの列挙に、試験の無いものが残っていないか
- これまでのレビュー:
  - Codex の 1 回目 R-new2-agent-catalog-pr1b-code-review（対象版 9dfe45ca35957c95e963dedbd0d1d30a7b70f39c・BLOCKED・BLOCKER 4。4 件とも 2 回目で解消と判定された）
  - Codex の 2 回目 R-new5-agent-catalog-pr1b-code-review（上のとおり）
  - Claude Code の 1 回目から 3 回目 R-new-agent-catalog-pr1b-code-review・R-new3-agent-catalog-pr1b-code-review・R-new4-agent-catalog-pr1b-code-review
  - Claude Code の 4 回目 R-new6-agent-catalog-pr1b-code-review（対象版 bf79873bd3b46f3cca82a503213d78dc8410bd42・APPROVE・NICE-TO-HAVE 1。6b094fb54599c41b99352d9833206916d7baf62e で直した）
  - Claude Code の 5 回目 R-new7-agent-catalog-pr1b-code-review（対象版 6b094fb54599c41b99352d9833206916d7baf62e・APPROVE・NICE-TO-HAVE 1。f62ac5bbab67f133cea437e7fabf9b6c22fc6de8 で直した）
  - Claude Code の 6 回目 R-new9-agent-catalog-pr1b-code-review（対象版はこのレビューと同じ・APPROVE・NICE-TO-HAVE 1。試験の足しだけなので起票した）
- 起票済みの項目は、要件の未達か実害があるときだけ BLOCKER として出す: outputs/issues/ の I-new-catalog-gate-adopted-slug（採用の道具の slug だけの更新が token で通る。main から同じ動きで、Plan に決まりが無い）・I-new-catalog-pr1b-review-nice（残りは 5 の Gitea の組織名と、9 の余りのセルの中の空白の試験）・I-new-catalog-d133-review-nice（Plan の字面と、PR 2・PR 4 の前に決めること）・I-new-catalog-same-body-update（汎用の書く口に同じ本文を送ったときの改訂）・I-0144（応答に opId が無い）・I-0072（ほかの口の null）・I-0019・I-0047（時間を測る試験）
- 人の決定（D116〜D136・D138・D139。Plan の判断ログ）そのものは指摘しない。migrations/0005_principals.sql は人が読んで確かめた版（D136）で、1 回目の対象版から変えていない。変える必要があると分かったら、その理由を指摘として書く
- 範囲の外: PR 2 から PR 5（tools import・改訂の候補・書き出し・棚の画面・評価の指標）。PR 1b に無いことは指摘しない
- 実装者が流した検査: gofmt・go build ./...・go vet ./... は指摘なし。go test は、対象版で DB を使う試験を含む全パッケージを -count=1 で流して成功（失敗 0）。時間を測る試験（core の TestCodeRangesFastOnBlockStarts と internal/store の TestLargeUpdateIsLinear）は、PC の負荷が低いことを確かめてから、ほかの試験を流さずに単独で流した。TestCodeRangesFastOnBlockStarts は 5 回とも成功（13.2〜14.0 秒）。この試験は負荷のあるときに落ちたことがある（I-0047）。環境変数が要る store の 3 本は飛ばした。ほかに、使い捨ての試験（commit していない）で次を確かめ、失敗 0: 作成の検査を通る乱数の文書に、文書を書き換える 6 つの操作（tool-delete のほか）を流して読み戻しを比べる・形を崩した乱数の採用の道具に 1 か所の変更を約 19 万件当て、token で通るのが状態と範囲の行の空白・揃え方・置き場所だけの違いであることを比べる。DB を使う試験は流さなくてよい（使える環境が無ければ、その旨を書く）
- 保存先: /home/sdt_op/issuehub-agent-catalog/outputs/reviews/R-new8-agent-catalog-pr1b-code-review.md（このファイル）。ヘッダの作成日時を今の JST に書き換え、この依頼の節の後ろに outputs/reviews/_template.md の残りの節を足す。系譜とヘッダのほかの欄と依頼の節は変えない。仮の名前のまま、番号は振らない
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
| 最終判定 | NEEDS WORK | BLOCKER 1 件、NICE-TO-HAVE 2 件 |
| Plan 判定 | N/A | P-0005 と P-0001 をコードと試験の照合に使用 |
| 実装判定 | NEEDS WORK | 構成の節の追加が既存のコードブロックの末尾を変える |
| 記録整理 | OK | 実装・試験と判断ログを照合 |

## 指摘事項

| 重大度 | ファイル / 領域 | 指摘 | 推奨修正 |
|---|---|---|---|
| [BLOCKER] B1 | [core/catalog_ops.go:204](../../core/catalog_ops.go#L204) | 閉じていないフェンスの末尾に空白だけのデータ行があると、節を追加する操作がその行をコードブロックの外へ移す。作成できる構成の末尾が Go 文字列で "~~~text\n控え\n\u00a0\n" の場合、挿入位置は U+00A0 の行の手前に戻る。その位置でフェンスを閉じて節と表を挿すため、更新は成功し、コードブロックのコピーから U+00A0 の行が消えて新しい表の後ろに出る。節のない構成への kit-add と kit-value の両方に当たる。確信度は高い。 | フェンスが開いたままなら、元の末尾の空白行もフェンスの中に残してから閉じる。末尾に改行のあるケースでは、行分割で生じた最後の空要素と元の空白行を区別する。末尾の空白データと混在する改行を含め、フェンスの中身と元の行のバイト列を試験で照合する。 |
| [NICE-TO-HAVE] N1 | [core/catalog_ops.go:146](../../core/catalog_ops.go#L146) | 作成を通る短い道具行 "\| T-0001 \| 1 \|" を kit-pin で改訂 2 にすると、読み取り時の補完まで書き戻すため "\| T-0001 \| 2 \|  \|  \|" になり、指定していない「入れた日」「備考」の空セルが出現する。固定と両セルの読み取り値は正しい。 | 照合用の補完と実際に保存するセル列を分け、既存行の列数と値を固定先以外で保つ。 |
| [NICE-TO-HAVE] N2 | [cmd/issuehub/catalog_cmd_test.go:172](../../cmd/issuehub/catalog_cmd_test.go#L172) | Plan が列挙する引数の拒否は store で網羅している。一方、CLI の表には tools scope の改訂省略・古い改訂と、明示した異なる世代を送る 5 操作の組が揃っていない。サーバが直接受けた要求を断る試験だけでは、CLI が明示指定を正しく送ることまで固定できない。現行 CLI は入力値を渡しており、実害は確認していない。 | CLI の拒否表に該当する組を追加し、エラーコードと前後の本文・改訂・版を照合する。 |

## Plan レビュー

- Plan 判定は N/A。P-0005 の主体 ID・人の門・操作の口・migration と PR 1b の試験一覧を、P-0001 の書き込み順、世代、結果の保存と再送、API の規約に照らした。 [P-0005 の人の門](../plans/P-0005-agent-catalog.md#人の門)・[P-0005 の実装計画](../plans/P-0005-agent-catalog.md#実装計画)・[P-0001 の書き込み](../plans/P-0001-extract-issueflow.md#書き込み)

## 実装レビュー

### 前回の指摘

- **前回 B1 解消。** 旧版の setHeaderField は表の先頭行から検索するため、列の見出しが「状態」または「範囲」で始まる場合にその見出しを変更し、読み直しではデータ行の古い値が返っていた。現在は読み手が飛ばした見出しと区切りが headRows に入らず、書き手は headRows の唯一のデータ行を更新する。両方の見出しで人による採用 → 廃止と範囲変更が通り、改訂と版が 1 つ進むことを store の試験が照合している。同じ状態・範囲では本文をそのまま返し、版と改訂を足さない。素の token による変更は人の門で 403 になり、CLI の --as でも見出しと本文の比較を通す。 [読み取り](../../core/catalog.go#L180)・[更新](../../core/catalog_ops.go#L41)・[core 試験](../../core/catalog_ops_test.go#L208)・[store 試験](../../internal/store/catalog_ops_test.go#L345)・[CLI 試験](../../cmd/issuehub/catalog_cmd_test.go#L285)
- **前回 N1 解消。** CLI は tool-state と tool-scope の空の records について、対象 ID の改訂が要求と一致することを確かめる。改訂 2 の要求に改訂 1 または 3 を返す 4 組は、旧版では初回に成功し、現在は同じ opId で 3 回送って終了コード 2 になる試験がある。通常の同値応答は 1 回で受ける。--as は store の結果を直接表示し、HTTP 応答の照合を経由しない。dryRun では 200 と dryRun の値を照合した後に同じ改訂を受ける。保存済み opId の結果には初回の改訂が入るので、再送でも元の要求に対する照合を通る。kit-pin の要求の改訂は固定先の道具の改訂で、構成の応答の改訂と照合しない。 [要求の改訂](../../cmd/issuehub/write.go#L253)・[照合](../../cmd/issuehub/write.go#L324)・[再送](../../cmd/issuehub/write.go#L38)・[再送試験](../../cmd/issuehub/write_test.go#L553)・[正常応答の CLI 試験](../../cmd/issuehub/catalog_cmd_test.go#L129)・[--as](../../cmd/issuehub/catalog.go#L73)・[予行と再送の API 試験](../../internal/api/catalog_pins_test.go#L383)

### 文書の操作と人の門

- tool-state と tool-scope は既述のデータ行を編集し、tool-delete は本文を組み直さず記録の削除を共通の検査に渡す。構成の 4 操作は読み手と同じ rowLines から対象行または挿入先を選び、書いた後に同じパーサーで対象行を照合する。kit-value は既存行の値のセルを置き換え、余りのセルを残す。kit-pin は余りのセルの値を保つが、短い行は N1 のとおり補完する。kit-remove は指定行を外し、kit-add は既存の表か新設した表へ追加する。区切り行、節の有無と順序、パイプとバックスラッシュを追い、B1 と N1 以外に作成を通る文書で読み書きの行がずれる組や、専用操作が一律に失敗する組は見つからなかった。先頭 BOM は CLI のファイル読み込みでは除かれ、API / store の書き込みでは拒否される。 [構成の読み](../../core/catalog.go#L243)・[構成の書き換え](../../core/catalog_ops.go#L83)・[エスケープ](../../core/table.go#L90)・[操作と削除](../../internal/store/catalog_ops.go#L75)・[BOM の書き込み検査](../../internal/store/write.go#L716)・[CLI のファイル読み込み](../../cmd/issuehub/write.go#L103)
- 節の追加でフェンスが開いていなければ、空行と節を分けて挿す結果は旧版の一括挿入と同じ。既存の節・表へ足す経路も同じ。末尾の CR が LF の追加で CRLF の一部になる場合は再分割後にフェンスを判定するため、CR 付きの閉じ行をもう一度閉じない。LF / CRLF、末尾改行なし、CR で終わるフェンスの組を確認した。B1 では手を加えていない行のバイトは残るが、コードブロックの内外と新設した表に対する位置が変わる。 [行末の分割と挿入](../../core/jsstr.go#L54)・[挿入処理](../../core/catalog_ops.go#L183)・[既存の節追加試験](../../core/catalog_ops_test.go#L79)
- D139 の比較は状態・範囲の値を除き、項目名、余りのセル、各行の改行を保持する。余りのセルの追加・削除・変更や LF / CRLF の変更は素の token と代理 token に 403 human_required、人に 409 use_proposal となり、変更を確定しない。状態・範囲の行の空白、揃え方、位置だけの違いは許可される。人の専用操作は対象行の改行を引き継ぐので、混在した行末や見出しの崩れた表でも値だけを変えられる。候補・試用の本文と廃止の道具には採用中の比較を適用せず、廃止の状態・範囲の操作は人の門と既存の検査に従う。廃止の候補が持ち込む部分の変更には従来の検査がかかる。 [比較](../../core/catalog.go#L414)・[門と廃止の検査](../../core/catalog.go#L871)・[store 試験](../../internal/store/catalog_ops_test.go#L381)・[core 試験](../../core/catalog_test.go#L365)・[API 試験](../../internal/api/catalog_test.go#L320)
- 書き込みはロックを取った後の権限の再確認、世代、保存済み opId、凍結、記録の読み、道具の改訂の照合を先に行う。入力値の拒否を経て同値なら、共通の書き込み検査に進まず今の版・改訂を返す。異なる値は共通の検査とコミットを通る。/pins は 1 回の readTx に本文と固定行の読みを置き、最新の改訂から固定した改訂を引く。道具の過去本文と現在の遅れ、構成の at の拒否、同一スナップショットを試す経路を確認した。 [書き込み順](../../internal/store/write.go#L313)・[同値と通常の分岐](../../internal/store/write.go#L376)・[道具の改訂の照合](../../internal/store/catalog_ops.go#L75)・[版の遅れ](../../internal/store/catalog.go#L130)・[スナップショット試験](../../internal/api/catalog_pins_test.go#L173)

### 試験と運用

- 旧版と試験の期待値を突き合わせた。データ行の編集、要求改訂に矛盾する成功応答の再送、閉じていないフェンスへの節追加、CR で終わる開き行への節追加、kit-value の余りセル保持、余りのセルと改行だけの変更の拒否は、それぞれ該当する直しの前に落ちる。構成の at=0 は実装が既に返す 400 を固定する追加で、コードの変更は要らない。足した否定の表明は今の入力検査・人の門・応答照合を確認するものだった。 [core の操作試験](../../core/catalog_ops_test.go#L79)・[余りのセルの試験](../../core/catalog_ops_test.go#L242)・[門の試験](../../core/catalog_test.go#L365)・[応答試験](../../cmd/issuehub/write_test.go#L553)・[at=0](../../internal/api/catalog_pins_test.go#L147)
- PR 1b の試験一覧を照合した。操作の世代と改訂、作り直し、門と削除、base / null、D133 の同値・予行・再送、/pins、T / K 作成の REST と MCP、主体と履歴、入れ先の重複・更新・競合に対応する試験を確認した。CLI の負の組で薄い箇所は N2。0005 は D136 で人が確認した版と、Codex の 1 回目の対象版から差分がない。既存データへの migration と、drop 時の主体行の削除を確認する試験がある。 [専用操作](../../internal/store/catalog_ops_test.go#L130)・[作り直し](../../internal/store/catalog_ops_test.go#L288)・[null と base](../../internal/api/catalog_pins_test.go#L267)・[同値](../../internal/store/catalog_same_test.go#L59)・[REST / MCP](../../internal/api/catalog_test.go#L186)・[履歴](../../cmd/issuehub/catalog_cmd_test.go#L254)・[入れ先](../../internal/store/catalog_test.go#L867)・[既存データの migration](../../internal/store/catalog_test.go#L265)・[drop](../../internal/store/principal_test.go#L191)

## 検証

- [x] 対象版から HEAD への差分は 8 パスすべて outputs/ 配下。PR 全体の比較元と分岐元は tree が一致。重点差分 10 ファイルと PR 全体差分 40 ファイルを対象に確認した。
- [x] PR 全体の git diff --check、変更 Go ファイルの gofmt -l、OpenAPI の JSON 構文確認。追加試験を目視で確認。
- [x] ファイルを作らない照合として、行末の分割と挿入をメモリ上で再現した。旧処理で節がフェンス外に出る 72 組の結果は同じバイト列になり、B1 の組では U+00A0 の行がフェンス外に出ることを確認した。Go の関数自体を実行した結果ではない。
- [ ] Go のビルド・vet・試験の再実行。指定ファイルだけを書き込む条件で静的に確認した。ISSUEHUB_TEST_DATABASE_URL は未設定。ビルド・vet・DB を含む Go の試験結果は依頼欄の実装者報告を参照。

## フォローアップ

- B1 を直した版で、フェンス末尾のデータ保持と旧版で成功した組の出力を照合し、対象版を更新してレビューを取り直す。
- 既起票の Gitea の組織名と余りのセル内の空白の試験は、既存の起票を参照。 [I-new-catalog-pr1b-review-nice](../issues/I-new-catalog-pr1b-review-nice.md)

verdict: NEEDS WORK

## 対応

- 2026-12-24 実装者（Claude Code）: 3 件とも正しいので直した（cef0f056）。Plan の設計・実装計画・検証の本文と、`migrations/0005_principals.sql` は変えていない
- B1: 節を足す所を決める前に、末尾の空白の行を飛ばしていた。本文がフェンスの中で終わるかを先に見て、中で終わるなら、末尾の空白の行も含めた本文の全部の後ろでフェンスを閉じ、その後ろに節を足す（`core/catalog_ops.go` の `insertCatalogRow`・`unclosedFence`）。フェンスが閉じている本文は、今までどおり末尾の空白の行の手前に足す
  - 試験: `TestKitOpsKeepUnclosedFence`（core）。末尾が空行・空白だけの行・U+00A0 の行・改行なし・CR・CRLF の混在の 12 通りを、LF・CRLF・混在の本文と、フェンスの頭で終わる本文に付け、`kit-add`・`kit-value`・両方を順に流して、足した後の本文が元の本文のバイト列で始まり、元のフェンスの中の行が中のままで、その次の行で閉じることを見る。`TestKitOpsUnclosedFence`（store）の本文も、空白の行で終わる形にした。どちらも、直す前（f62ac5bb）の実装で落ちる
  - 前の版との比べ: 作成の検査を通る乱数の構成 8.5 万件に、節と行を足す・値を変える・固定を変える・外す操作を流した（使い捨ての試験）。フェンスが閉じている本文の結果は、下の N1 の違いのほかは 1 バイトも変わらない。開いたままの本文は、足した後の本文が元の本文で始まる
- N1: 照合のために足した空のセルを、書くときには足さない（`editCatalogRow`）。`TestKitOpsKeepShortRows`（core）で、短い行への `kit-pin` と `kit-value` が、変えるセルのほかの列数と値を保つことを見る
- N2: `TestCatalogCommands` の断りの表に、`tools scope` の改訂の省略（422 `invalid`）と古い改訂（409 `tool_changed`）、明示した違う世代（409 `generation_mismatch`）を送る 5 つの操作（`tools state`・`tools scope`・`tools delete`・`kits pin`・改訂を付けた `kits add`）を足した。断った後に、版の一覧と、道具と構成の本文・改訂が前と同じことを見る。コマンドは今までも正しく送っていたので、直す前でも通る
