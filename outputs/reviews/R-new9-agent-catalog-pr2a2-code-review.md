# Review: 道具の棚（P-0005）PR 2a-2「小さい直し」のコードレビュー（Claude Code 6 回目）

| 項目 | 値 |
|---|---|
| レビュー ID | agent-catalog-pr2a2-claude-code-review-6-1d3697cd |
| 作成日時 | 2026-12-29 18:46 JST |
| レビュアー | Claude Code（6 回目） |
| ブランチ | `fix/agent-catalog-pr-2a-2` |
| 対象版 | 1d3697cd2764b7ceb1807e606be5f5ba929b5086 |
| 関連 PR | TBD |
| レビュー種別 | 実装 |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0005 | PR 2a-2 |
| 派生先 | I-new-dry-run-unknown-note | 生成 |

## 依頼

```text
あなたは issuehub（Go + PostgreSQL）の PR 2a-2「小さい直し」のコードレビュー役です（Claude Code の 6 回目）。コードは直しません。

■ 対象
- worktree: /home/sdt_op/issuehub-agent-catalog（ブランチ fix/agent-catalog-pr-2a-2・HEAD c380c432d2c85a3182c11973971279ad06d1cf05・作業ツリー空・未 push）
- 対象版: 1d3697cd2764b7ceb1807e606be5f5ba929b5086（HEAD との差は outputs/ だけ）
- 分岐元: 5011936231d55a360723f43b6bd2ca259921037c（PR の全体 = 分岐元..対象版。outputs/ と HANDOVER.md の外）
- 前の Claude Code のレビュー（5 回目）の対象版: 7e4fe969dd2f30cae97d789b3575a5c98c614df5 ／ Codex 3 回目の対象版: fdda4a1c5e2d1b5cc6e7324ebe35b52928ccee69
- 承認済みの計画: outputs/plans/P-0005-agent-catalog.md。書き込みの手順の正本: outputs/plans/P-0001-extract-issueflow.md の「書き込み」「API の決まり」
- 保存先: /home/sdt_op/issuehub-agent-catalog/outputs/reviews/R-new9-agent-catalog-pr2a2-code-review.md

■ 背景
Claude Code のレビューは 5 回とも APPROVE だったのに、その後の Codex が 3 回続けて BLOCKED にした。3 回目の 3 件は、計画の文を 1 つずつ実装と照らせば見つかる種類だった。これまでの結論や、担当の表・説明を正しいものとして読まないこと。

■ やること
1. 計画の文を 1 文ずつ照らす（今回の中心）。P-0005 の 299〜314 行・618〜636 行・711〜722 行と、P-0001 の書き込みの 1〜8 を文ごとに分け、「満たす / 満たさない / 読み方が 2 つある」と根拠の場所を表にする
2. 今回の直し（fdda4a1c..1d3697c）を読む: cmdNotesPromote の予行・CreateIssue と CreateNote の断りの順・opId の形の検査の移動。新しく入った問題が無いか
3. 秘密を含まない要求の code・文・順が分岐元と 1 つも変わらないことと、秘密を含む要求で値がどこにも出ないことを、自分で作った入力で両方の版に流して比べる（REST・MCP・コマンド・--as）
4. PR の全体を、最後の APPROVE のつもりで見る: 権限と認証・同時の書き込みとロックの時間・エラーの順・同じ種類の漏れの残り・試験が何も確かめていない所・README と OpenAPI の記述
5. 同じ種類の問題は 1 件で止めず、見つかる分を全部出す

■ 決まっていること（指摘にしない）
- 秘密の断りと、ロックの後に決まる断りが両方当てはまるときの順は、人に確かめている最中（D176）。組み合わせの表は I-0244 の「対応」。表に抜けがあるか、計画のはっきりした文に反する組があれば書く。順そのものの好みは書かない
- 人の決定 D166・D167・D168 と、起票済みの項目（R-new8 の「残すと決めた物」「起票済みの項目」）。根拠が崩れている・起票に無い実害があるときだけ書く
- 現行スタックは変えない前提。この PR で変えていない既存のコードの悪い書き方は指摘しない

■ 指摘の付け方
入力 → 起きること の形で再現できたものだけを [BLOCKER]、残りは [NICE-TO-HAVE]。[BLOCKER] が無ければ APPROVE。計画の本文を変えないと直せない問題は、その旨を書く。

■ 環境と決まり（要点。DB の接続先は省く）
gofmt・go build・go vet・git diff --check・全パッケージの試験（DB あり）を流す。同時に流すのは 2 本まで。写しは scratchpad の下に作り、終わったら自分の物だけ消す。書いてよいのは保存先の Review と sync が書く生成の行だけ。push・PR・assign・codex の起動・サブエージェントの起動はしない。token や鍵の値は、試験の偽の値も含めて Review に書かない。
```

## 判定

| 項目 | 判定 | スコープ / 意味 |
|---|---|---|
| 最終判定 | APPROVE | [BLOCKER] は無い。[NICE-TO-HAVE] 3 件（昇格の失敗の文・試験の穴 2 つ・起票の表の書き足し） |
| Plan 判定 | N/A | 計画の本文は、照らす相手としてだけ使った。146 文のうち、満たさない文は無い。読み方が 2 つある 3 文は、2 つが D176、1 つが「残すと決めた物」にある |
| 実装判定 | APPROVE | Codex 3 回目の必須 3 件は直っている。秘密の無い要求の `code`・文・順は、分岐元と同じ |
| 記録整理 | FOLLOW-UP | N3。対象版から HEAD（c380c43）までの差は `outputs/` だけ |

## 指摘事項

| 重大度 | ファイル / 領域 | 指摘 | 推奨修正 |
|---|---|---|---|
| Low | [cmd/issuehub/write.go:1109](../../cmd/issuehub/write.go#L1109)（`cmdNotesPromote` の予行）・[同 70](../../cmd/issuehub/write.go#L70)（`unknownNote`） | N1 [NICE-TO-HAVE] `notes promote` が予行だけを送って失敗したときも、「先の送信は入ったか分からない。入っているかもしれないので、版の一覧で確かめる」という案内が付く。予行は何も入れないので、案内は事実と違う（下の「N1 の再現」） | `postJSON` は、送り先が予行（`dryRun=1`）なら案内を付けない。`records push --dry-run` にも前からある動きなので、1 か所で両方直る。見送るなら起票する |
| Low | [core/catalog.go:1688](../../core/catalog.go#L1688)（`cutValues`）・[同 1605](../../core/catalog.go#L1605)（`findSecrets`）・[core/catalog_test.go:773](../../core/catalog_test.go#L773) | N2 [NICE-TO-HAVE] この PR で書き直した「値の途中から読む所」を、次の 2 通りに壊しても、試験が 1 つも落ちない。(a) `範囲` の行を、ヘッダ表の外でも途中から読む (b) 系譜の節を探すときに、フェンスの印を見ない。今のコードはどちらも正しい（下の「N2 の再現」） | `TestCatalogSecretsInReadValues` に、通る組と断る組を 1 つずつ足す。(a) `## 説明` の表の `範囲` の行（通る） (b) フェンスで囲んだ系譜の例の後ろにある、本物の系譜の行（断る）。どちらも、壊した写しで結果が変わることを確かめた |
| Low | [I-0244](../issues/I-0244-catalog-proposal-message-secret.md) の「対応」の組み合わせの表 | N3 [NICE-TO-HAVE] D176 の判断に使う表に、抜けが 2 つある。(a) 3 つ重なる組 (b) 候補の、本文の失われた改訂（下の「N3 の中身」）。計画のはっきりした文に反する組は無い | 表に 2 行足す。コードは今のままでよい |

### N1 の再現

- **入力**: 道具の棚（`tools`）に、題名の行が鍵の形のメモを置き、`notes promote` を流す。サーバの手前のプロキシが 502 を返す
- **起きること**: コマンドは予行を 3 回送って 0 以外で終わる。文の終わりに「入っているかもしれない。流し直す前に版の一覧か記録の一覧で確かめる」と出る
- **ほかの失敗でも同じ**: 500・issuehub の断りの形でない 503・応答の前の切断・読めない 200。1 度だけ 503 で、次に 422 で断られたときも付く（断られたのに「入っているかもしれない」と読める）
- **付かないもの**: 401・422 だけのとき・転送（307）・題名を照らさない古いサーバ
- **害**: 余計な確かめをさせるだけ。どの失敗でも、送ったのは予行だけで、値は文に出ず、起票はできない

### N2 の再現

**(a) ヘッダ表の外の `範囲` の行**

- **入力**: 道具の `## 説明` に、`項目`・`値` の 2 列の表を置く。1 列目が `範囲`、2 列目が `プロジェクト限定: ` の後ろに鍵の形
- **今のコード**: 通る（計画の 305 行「ヘッダ表の `範囲`」「ほかの項目と列のセルは、途中から読まない」のとおり）
- **壊した写し**: `## 説明` の断りになる

**(b) フェンスの中の系譜の例**

- **入力**: 本物の `## 系譜` の前に、`## 系譜` の見出しと表の例をフェンスで囲んで置く。本物の系譜の相手の列に、行 ID として鍵の形を書く
- **今のコード**: `## 系譜` の断りになる（正しい）
- **壊した写し**: 断らずに通る。例の方を系譜と取り違えるので、本物の行を途中から読まない

2 つの壊し方を同時に入れた写しで全パッケージの試験を流し、全部成功した（DB あり）。無作為の試験（`TestSecretsInReadValuesAreCounted`）は、読む値を数え落とさないことだけを見るので (a) には当たらない。(b) は、無作為の 1,000 種に、フェンスで囲んだ系譜の例の後ろに本物が来る文書が出ないので当たらない。

### N3 の中身

- **(a) 3 つ重なる組**: 秘密に加えて、メモの本文の先頭に BOM があるか、起票の `slug` の形が違うとき、断りは `invalid` か `invalid_slug` になる。これは表の 2 行（`slug` の形・本文の先頭の BOM）のとおり。ただし、そこへ使用済みの `opId`・凍結が重なると、ロックの後に決まるはずの断りより、この 2 つが先になる
  - 例: 秘密・BOM・使用済みの `opId` のメモは、分岐元では 409（`op_id_reused`）、今は 422（`invalid`）。REST と MCP で同じ
- **(b) 本文の失われた改訂**: 秘密のある候補が、写しから戻して本文の無い改訂を元にすると、分岐元の 422（`revision_unavailable`）が 422（`check_failed`）になる（コードを読んで確かめた。[internal/store/proposals.go:246](../../internal/store/proposals.go#L246)）
- どちらも、秘密のある要求だけで起きる。D176 の答えが「秘密の断りが先」なら、(b) はそのとおりの動きで、(a) は形の断りがさらに先に来るだけなので、直す所は出ない

## Plan レビュー

- N/A

## 実装レビュー

### 1. 計画の文を 1 文ずつ照らした結果

**146 文のうち、満たす 141・満たさない 0・読み方が 2 つある 3・この PR の対象外 2。**

**A. 「検査」（299 行）**

| # | 計画の文（要約） | 結果 | 根拠 |
|---|---|---|---|
| 1 | パスは `.claude/`・`.agents/` の下と根の `AGENTS.md`。`..` と絶対パスは 422 | 満たす | `pathProblems`（core/catalog.go:906）・`TestToolPaths` |
| 2 | パスの名前は UTF-8 で 242 バイトまで | 満たす | `pathProblems`（core/catalog.go:906）・`TestToolPaths` |
| 3 | ファイルであるべき名前の 3 つと、それに重なるパスは 422。`agents-md` の `AGENTS.md` だけが例外 | 満たす | `pathProblems`（core/catalog.go:906）・`TestToolPaths` |
| 4 | 同じパックの道具どうしでパスが重ならない | 満たす | `checkPacks`（core/catalog_overlap.go:467）・`TestOverlapsMatchAllPairs` |
| 5 | 1 つの構成が入れる道具どうしで、パスと登録が重ならない | 満たす | `checkPinnedOverlap`（core/catalog_overlap.go:515）・`TestOverlapsMatchAllPairs` |
| 6 | 「重なる」は、同じパス・親子・途中か末尾の名前が大文字小文字だけ違う、のどれか | 満たす | `PathsOverlap`（core/catalog_overlap.go:19）・`TestPathsOverlap`・`TestPathsOverlapMatchesNames` |
| 7 | 大文字小文字は Unicode の単純な畳み込みで比べる | 満たす | `foldRune`（core/catalog_overlap.go:46）・`TestFoldKeyIsEqualFold` |
| 8 | 名前は NFC。NFC でないパスは 422 | 満たす | `pathProblems`・`TestToolPaths` |
| 9 | 登録の「重なる」は鍵（フックは 4 つの値、MCP は名前）が同じこと | 満たす | `registration`（core/catalog_overlap.go:421）・`TestKitRegistrationOverlapByKey` |
| 10 | `パック` が空の道具どうしは、同じパックとして見ない | 満たす | `checkPacks` は空を飛ばす（core/catalog_overlap.go:478） |
| 11 | `変数`・`依存`・`登録` の読めない行と、同じ鍵の登録を増やさない | 満たす | `checkGrown`（core/catalog.go:1267）・`TestToolUnreadRowsRefused`・`TestToolSameKeyRegistrations` |
| 12 | 構成の道具と改訂が在る | 満たす | `checkKit`・`pinnedAt`（core/catalog.go:1408・1446）・`TestCatalogKits` |
| 13 | 構成が入れる道具の変数が、全部 `値` にある | 満たす | `checkKit`・`TestCatalogKits` |
| 14 | 秘密らしい文字列の無い本文（行の字面と、読んだ値） | 満たす | `secretProblems`・`findSecrets`（core/catalog.go:1560・1603）。分岐元との比べ 60,000 組 |
| 15 | 構成が入れている道具の削除は 422 | 満たす | `checkToolRemovals`（core/catalog.go:1305） |
| 16 | 開いた候補のある道具の削除は 422 | 満たす | `openProposals`（internal/store/proposals.go:514）・`TestCheckCatalogOpenProposals` |
| 17 | 構成は入れ先 1 つに 1 件。理由に相手の構成の ID を出す | 満たす | `checkTargets`（core/catalog.go:1340）・`TestCatalogTargetsMatchAllPairs` |

**B. 「前からある分は断らない」「読んだ値の秘密」（300〜305 行）**

| # | 計画の文（要約） | 結果 | 根拠 |
|---|---|---|---|
| 18 | 足す検査は 3 つ。増えた分だけ 422、前からある分は知らせ | 満たす | `checkGrown`・`secretProblems`・`TestCatalogSecretsGrown` |
| 19 | 作るときは全部が増えた分 | 満たす | `TestCatalogSecretsInReadValues` の「作る」 |
| 20 | 候補は、できた文書を最新の改訂と比べ、知らせもできた文書から出す | 満たす | `Next`（core/catalog.go:1046）・`TestOldSecretsInProposalUpdates` |
| 21 | 読めない行を見るのは 3 つの節だけ | 満たす | `unreadLines`（core/catalog.go:360）・`TestToolUnreadRowsRefused` |
| 22 | 節ごと・同じ字の行ごとの数で比べる | 満たす | `grownLines`（core/catalog.go:396）・`TestToolUnreadRowsCount` |
| 23 | 決まった表 1 つと空行のほかの行を数える | 満たす | `TestToolUnreadRowsRefused`（13 の形） |
| 24 | 見出しよりセルの多い行を数える。後ろの空のセルと、短い行は数えない | 満たす | `TestToolUnreadRowsRefused`・`TestToolReadableForms` |
| 25 | 見出しの直後のほかの仕切り行を数える | 満たす | `TestToolUnreadRowsRefused`・`TestToolReadableForms` |
| 26 | 同じ鍵の行が 2 つ以上あり、数が増えていれば断る | 満たす | `TestToolSameKeyRegistrations` |
| 27 | 読んだ値だけに当たる分を、行の字面に当たる分と分ける | 満たす | `secretInLine` と読んだ値の 2 本立て（core/catalog.go:1603〜） |
| 28 | 値は、空白を落とした字・セル・見出し（H1 の名前も）・登録の JSON の中 | 満たす | `lineValues`・`TestSecretsInReadValuesAreCounted` |
| 29 | セルの途中から読むのは、ヘッダ表の `範囲` の後ろの名前と、系譜の相手の行 ID の 2 つだけ | 満たす | `cutValues`（core/catalog.go:1683）。ヘッダ表の外の `範囲` の行も手で流した。試験は固定していない（N2） |
| 30 | 空白を落とした字は、フェンスの中も含めてどの行でも照らす | 満たす | `TestCatalogSecretsInReadValues` |
| 31 | ほかの値は、フェンスの外の行と、ヘッダ表の行（フェンスの中でも）だけ | 満たす | `hasValues`・`TestSecretsInFencedHeader`。系譜の節の場所は試験が固定していない（N2） |
| 32 | 場所と値の組ごとの数が増えていれば断る | 満たす | `secretProblems`・`TestCatalogSecretsGrown` |
| 33 | 知らせは場所だけで、値を写さない | 満たす | `TestSecretsInReadValuesAreCounted` |
| 34 | 行の字面に当たる分は、前からあっても断る | 満たす | `secretProblems` の空の値の分岐・`TestCatalogSecretsGrown` |

**C. 構成の登録の重なり・検査の範囲・入れ先（307〜310 行）**

| # | 計画の文（要約） | 結果 | 根拠 |
|---|---|---|---|
| 35 | 構成が入れる道具どうしの登録の重なりは、前からあっても断る | 満たす | `TestOldKitRegistrationOverlap` |
| 36 | 重なる道具を 1 つ残して外せば抜けられる | 満たす | `TestOldKitRegistrationOverlap` |
| 37 | 道具を変える書き込みは、入れているすべての構成を検査する | 満たす | `checkCatalog`（internal/store/catalog.go:16）・`TestCatalogKits` |
| 38 | 入れ先はヘッダの値を文字列どおりに比べる | 満たす | `checkTargets`・`TestCatalogTargetsMatchAllPairs` |
| 39 | 照らすのは、構成を作る書き込みと入れ先を変える書き込みだけ | 満たす | `TestCatalogExistingTargetOverlapDoesNotBlock` |
| 40 | 同時の書き込みでも 2 件にならない | 満たす | `TestCatalogOneKitPerTargetRace` |
| 41 | 後に通る書き込みは、先に入った構成を見て 422 | 満たす | `TestCatalogOneKitPerTargetRace` |

**D. 「重なりの調べ方」（311〜314 行）**

| # | 計画の文（要約） | 結果 | 根拠 |
|---|---|---|---|
| 42 | 手間をファイルの数の 2 乗で増やさない。数の上限は置かない | 満たす | `TestOverlapWork` |
| 43 | 重なりの決まり・文・並び・残りの数は、全部の組を比べたときと同じ | 満たす | `TestOverlapsMatchAllPairs`・`TestOverlapShapesMatchAllPairs` |
| 44 | 名前ごとの木で見つけ、3 か所が同じ見つけ方を使う | 満たす | `eachOverlap`（core/catalog_overlap.go:60） |
| 45 | 1 つの道具の中は、組を数えずに残りの数を出す | 満たす | `overlapsIn`（core/catalog_overlap.go:130）・`TestOverlapsInMatchesPairs` |
| 46 | 道具どうしは、全部を並べずに最初の 1 組を見つける | 満たす | `partners`・`theirs`。全部並べる写しで `TestOverlapWork` が落ちる |
| 47 | 登録の重なりは鍵の表を引く | 満たす | `registrationOverlaps`（core/catalog_overlap.go:445）。全部の組に戻した写しで `TestOverlapWork` が落ちる |
| 48 | 変える前の文書を読んだ結果を使い回す（1 つの要求で 1 度） | 満たす | `Next`・`read`（core/catalog.go:1180）・`TestProposalChecksReadTheToolOnce` |
| 49 | 合わせが読む文書と、固定した改訂の文書は候補ごとに読む。2 乗にならない | 満たす | 候補の検査の全体を 5 形で数えた（下の 5） |
| 50 | 合わせた文書は 1 度で組み立てる | 満たす | `replace`（core/proposal.go:817）・`TestLineDocReplaceMatchesOneByOne` |
| 51 | ファイル 4 倍で手間は 5 倍まで | 読み方が 2 つ | 「いつも 5 倍まで」と「実装計画の組で 5 倍まで」。R-new8 の「残すと決めた物」にある 3 形は、前の読み方だと外れる。後の読み方では満たす |
| 52 | 道具どうしは、重なる道具の組の数の分だけ足す | 満たす | `TestOverlapWork` の道具の数の形 |
| 53 | 手間は時間でなく、数えた回数で見る | 満たす | `worked`（core/prs.go:471） |

**E. メッセージの秘密（618〜620 行）**

| # | 計画の文（要約） | 結果 | 根拠 |
|---|---|---|---|
| 54 | `tools` の、送られた `message` と、版のメッセージに写る題名の秘密は 422 で、何も入らない | 読み方が 2 つ | 断ることは満たす。ロックの後に決まる断りと重なったときの順に、読み方が 2 つある（D176 で確かめている） |
| 55 | `dryRun` も同じ | 満たす | `TestSecretMessages`（どの口も予行あり・なし） |
| 56 | 照らすのはこの字だけ | 満たす | 表の「照らさない」口を、秘密の形の ID・題名で流した |
| 57 | 照らし方は道具の本文と同じ | 満たす | `SecretProblem`（core/catalog.go:1594）は `findSecrets` を使う |
| 58 | 比べる相手は無く、当たれば全部断る | 満たす | `SecretProblem`（core/catalog.go:1594）は `findSecrets` を使う |
| 59 | 理由は当たった欄だけで、文字列を写さない | 満たす | REST・MCP 3,155 通りとコマンド 1,828 通りで、メッセージと題名の値が出たものは 0 |
| 60 | `message` の入力の形は変えない（複数行も受け、どの行も照らす） | 満たす | `TestPlainMessages`・`TestSecretMessages` |
| 61 | `tools` のほかのプロジェクトは変えない | 満たす | `sample` で同じ要求を流し、違い 0 |
| 62 | `message` は store の書き込みの入口で照らす | 満たす | `write`（internal/store/write.go:259）・`checkSentText`（internal/store/write.go:325） |
| 63 | 題名は、題名からメッセージを作る口がその前に照らし、欄の名前で言う | 満たす | `CreateIssue`・`CreateNote`（internal/store/create.go:24・70） |
| 64 | 候補の `message` は引数の検査で照らし、1 件でも当たれば 1 件も作らない | 満たす | `CreateProposals`（internal/store/proposals.go:95）・`TestSecretMessages` |
| 65 | どれも、認証と権限の後・ロックの前 | 満たす | 840 通りで 401・403 の文が分岐元と同じ。`notes promote` は `TestPromoteSecretAfterPermission` |
| 66 | 候補の「断る順」では「操作ごとの引数」に当たる | 満たす | `TestSecretMessageOrder` |
| 67 | 操作の名前・記録の ID・slug から作る文は照らさない | 満たす | `writeOp.sent` が偽の口。全部を照らす写しで `TestWriteEntriesHaveMessageRule` が落ちる |
| 68 | 操作の口で、記録の無いパスの ID は 404 | 満たす | `TestWriteEntriesHaveMessageRule`（操作の全部） |
| 69 | 送られたほかの字を写す口を足すときは照らす。文を後で決める書き込みも同じ | 満たす | 今ある口に漏れは無い。候補を採るときの文は番号と ID だけ |

**F. 書く口の表（622〜632 行）**

| # | 計画の文（要約） | 結果 | 根拠 |
|---|---|---|---|
| 70 | 変更のまとまり: `message` を照らす | 満たす | REST・MCP・`records push`・`notes rm` で流した。`tools import` は PR 2b |
| 71 | 起票: 題名を照らす | 満たす | `issues`・`records`・`create_record`・`issues new`・`notes promote` |
| 72 | メモ: 題名を取った行だけを照らす | 満たす | `notes`・`add_note`・`notes add`。題名でない行の秘密は通る |
| 73 | ほかの記録の作成: 照らさない | 満たす | `TestWriteEntriesHaveMessageRule` |
| 74 | 操作の口: 照らさない | 満たす | `TestWriteEntriesHaveMessageRule`。`issue-update` と `wontdo` に秘密を渡すと、分岐元と同じく通り、版のメッセージには入らない（40 通り） |
| 75 | 候補を採る: 照らさない | 満たす | `TestOldSecretMessages` |
| 76 | 候補を作る: 候補の `message` を照らす | 満たす | `tools propose`・REST・MCP。`kits propose` と `tools import` は PR 2b |
| 77 | 候補を直す・付け替える・断る: `message` を受けない | 満たす | `TestWriteEntriesHaveMessageRule`（付けると 400） |
| 78 | `projects import` と復元: 送られたメッセージを受けない | 満たす | 入口を通るコマンドを読んで確かめた |

**G. 前からあるメッセージと操作の値（634〜635 行）**

| # | 計画の文（要約） | 結果 | 根拠 |
|---|---|---|---|
| 79 | 前からあるメッセージは消さず、書き換えず、読む口は今までどおり返す | 満たす | `TestOldSecretMessages`・`TestOldSecretCommands` |
| 80 | そのメッセージを持つ候補も、直す・付け替える・採る・断るが通る | 満たす | `TestOldSecretMessages` |
| 81 | 入ってしまった token は `tokens revoke` で取り消す | 対象外 | 人の手順。この PR で変えるものは無い |
| 82 | 一覧の欄（状態・範囲・構成の値の名前と値・道具の ID・`slug`）は、秘密なら決まった文に替える | 満たす | `TestSecretValuesInReasons`。伏せ字を外す 5 通りの写しで落ちる |
| 83 | 前後に空白か改行のある値も同じ | 満たす | `TestSecretValuesInReasons`・`TestHideSecretLooksAtLines` |
| 84 | `kits new` の入れ先の名前も同じ | 満たす | `TestSecretValueCommands` |
| 85 | `tools import` の `--from` の誤りの文も同じ | 対象外 | コマンドが PR 2b でできる |
| 86 | 断るかどうか・`code`・順は変わらず、秘密でない値は写す | 満たす | 秘密の無い要求は、文まで分岐元と同じ |
| 87 | 隠すのは一覧だけで、ほかの欄は今までどおり写す | 満たす | 一覧の外の値が見えることは、分岐元と同じ（I-new-catalog-echoed-fields に起票済み） |

**H. 実装計画の PR 2a-2（711〜717 行）**

| # | 計画の文（要約） | 結果 | 根拠 |
|---|---|---|---|
| 88 | migration・新しい口・コマンド・引数は無い | 満たす | 差分に無い |
| 89 | 重なりの調べ方の 4 つを変える | 満たす | D の表 |
| 90 | メッセージと操作の値の秘密。OpenAPI の `message` の説明にも書く | 満たす | openapi.json の `message`・`title`・`body`・候補の `message` の説明が動きと合う |
| 91 | 値の途中から切り出すのを、読む側と同じ所だけにする | 満たす | `cutValues`。分岐元との違い 7,835 組は、全部がこの変更で説明が付く |
| 92 | フェンスの印を渡し直し、行ごとの改行を作らない。照らす結果は変わらない | 満たす | `findSecrets`（core/catalog.go:1605）・`TestSecretCheckAllocation` |
| 93 | 理由に写す値を隠す照らしは、広い形のまま | 満たす | `anyCutValues`（core/catalog.go:1698）・`TestHideSecret` |
| 94 | 試験だけを足すもの 3 件 | 満たす | I-0249・I-0217 の 10・I-new-catalog-pr2a2-test-gaps の試験がある |
| 95 | 秘密のあるメッセージと題名は、通っていたものから 422 | 満たす | コマンドの比べで 126 通り |
| 96 | 同じ `opId` の送り直しも、保存済みの結果より先に断る | 満たす | `write` は、保存済みの結果を引く前に照らす。使った `opId` は `TestSecretMessageOrder` |
| 97 | `notes rm` に token の形の ID を渡すと、404 から 422 | 満たす | `TestSecretMessageCommands` |
| 98 | 理由の秘密らしい値が、決まった文に替わる | 満たす | `TestSecretValuesInReasons` |
| 99 | 途中から読まない欄の値が、422 から通るに変わる | 満たす | `TestCatalogSecretsInReadValues` の 5 つの形 |
| 100 | ほかの断り・文・順・応答の形は変わらない | 読み方が 2 つ | 秘密の無い要求では違い 0。秘密のある要求がほかの理由でも断られるときの順は、D176 と同じ読み方の分かれ |

**I. 自動テスト: 重なりと手間（718〜719 行）**

| # | 計画の文（要約） | 結果 | 根拠 |
|---|---|---|---|
| 101 | 無作為のパス（5 種の形を混ぜる）で、3 か所の理由が全部の組と同じ | 満たす | `TestOverlapsMatchAllPairs` |
| 102 | 登録の鍵も同じに見る | 満たす | `TestOverlapsMatchAllPairs` |
| 103 | 道具は 3 つ以上で、並べきれない数も混ぜ、並びの全体を比べる | 満たす | `TestOverlapsMatchAllPairs`・`TestOverlapShapesMatchAllPairs` |
| 104 | 1 つの道具の 4 通りで、数えた手間が 5 倍まで | 満たす | `TestOverlapWork` |
| 105 | 同じパックの 2 つ・1 つの構成の 2 つで、重ならない組と、100 万組の重なり | 満たす | `TestOverlapWork` |
| 106 | 候補の検査で、消す・変える・足すの 3 通り | 満たす | `TestProposalComposeWork` は合わせだけを数える。検査の全体は自分で数え、5 倍まで（下の 5） |
| 107 | 道具 100 → 400 の 2 通り | 満たす | `TestOverlapWork` |
| 108 | 2 つの写しで、この試験が落ちる | 満たす | 自分でも作って落ちた（登録で 8 つ、ファイルの組で 3 つの下位の試験） |
| 109 | 候補 20 件を 1 つの要求で作ると、変える前の文書を読むのは 1 度 | 満たす | `TestProposalChecksReadTheToolOnce` |
| 110 | 組み立てが、1 つずつ当てたものと 1 字も違わない（改行の種類と CR を混ぜる） | 満たす | `TestProposalComposeMatchesOneByOne`・`TestLineDocReplaceMatchesOneByOne` |

**J. 自動テスト: メッセージ（720 行）**

| # | 計画の文（要約） | 結果 | 根拠 |
|---|---|---|---|
| 111 | `changesets`・`submit_changeset`・`records push -m` の 3 つの形が 422 `check_failed` | 満たす | `TestSecretMessages`・`TestSecretMessageCommands`（code まで見る） |
| 112 | 起票の 3 つの口の題名 | 満たす | `TestSecretMessages` |
| 113 | メモの 2 つの口の題名 | 満たす | `TestSecretMessages` |
| 114 | 候補の `message`。2 件の片方だけでも 1 件もできない | 満たす | `TestSecretMessages`（2 件目に置く） |
| 115 | 記録・版・候補・`op_results` が変わらず、応答・標準エラー・ログに出ない | 満たす | `refused` が 7 つの表の行を比べ、`hasNoSecret` が文を見る |
| 116 | `dryRun` も同じ | 満たす | `TestSecretMessages` |
| 117 | ほかのプロジェクトでは通る | 満たす | `TestSecretMessages` |
| 118 | 行の途中の鍵の形と、複数行のメッセージは通り、改行もそのまま返る | 満たす | `TestPlainMessages` |
| 119 | `notes rm` が 422 で終わり、標準エラーに出ず、版が増えない | 満たす | `TestSecretMessageCommands` |
| 120 | 操作の口のどれも、token の形の ID は 404 | 満たす | `TestWriteEntriesHaveMessageRule`（操作の一覧から回す） |
| 121 | 書く口の一覧を回し、表に無い口を足すと落ちる | 満たす | `TestWriteEntriesHaveMessageRule` |
| 122 | 前からあるメッセージが読め、候補の 4 つの操作が通り、`message` は変わらない | 満たす | `TestOldSecretMessages` |

**K. 自動テスト: 操作の値と、秘密を照らす処理（721〜722 行）**

| # | 計画の文（要約） | 結果 | 根拠 |
|---|---|---|---|
| 123 | 前後に空白か改行のある `kits value` の値 | 満たす | `TestSecretValuesInReasons` |
| 124 | 小文字を含む値の名前 | 満たす | `TestSecretValuesInReasons` |
| 125 | 決まりに無い状態と範囲 | 満たす | `TestSecretValuesInReasons` |
| 126 | 道具の ID の形でない `tool`（2 つの操作） | 満たす | `TestSecretValuesInReasons` |
| 127 | 形の違う `slug`（4 つの口） | 満たす | `TestSecretValuesInReasons` |
| 128 | 秘密でない値の同じ誤りは、値が出る | 満たす | `TestSecretValuesInReasons` |
| 129 | ほかのプロジェクトの `slug` の誤りの文は変わらない | 満たす | `TestSecretValuesInReasons`（隠すのを全プロジェクトに広げる写しで落ちる） |
| 130 | `kits new` の入れ先の名前が出ない | 満たす | `TestSecretValueCommands` |
| 131 | 途中から読まない 3 つの形が、作成・更新・候補で通る | 満たす | `TestCatalogSecretsInReadValues` |
| 132 | `範囲` の後ろの名前と、系譜の相手の行 ID は 422 のまま | 満たす | `TestCatalogSecretsInReadValues` |
| 133 | 全角空白の後の鍵の形は、新しければ 422、前からあれば知らせ | 満たす | `TestCatalogSecretsGrown` |
| 134 | 空行 2,097,152 行の文書で、割り当てが 1 回目も 2 回目も 64 MiB まで | 満たす | `TestSecretCheckAllocation` |
| 135 | 無作為の試験に、フェンスの中の `登録` の後ろの表を足し、関数を足したら並べることをコメントに書く | 満たす | `TestSecretsInReadValuesAreCounted` |
| 136 | 構成の操作が、フェンスと関係の無い理由で断る文が「本文の形を直してから行う」 | 満たす | `TestKitOpsMakeSections` |

**L. P-0001 の書き込みの順（523〜543 行）**

| # | 計画の文（要約） | 結果 | 根拠 |
|---|---|---|---|
| 137 | 1. 認証（401）と権限（403） | 満たす | `write` の初めの `Allows`。REST と MCP は要求を読む前にも見る |
| 138 | （足した断り）要求の形の後・ロックの前に秘密を照らす | 満たす | `write`（internal/store/write.go:259）。1 の後・2 の前 |
| 139 | 2. 行のロックを取り、主体を確かめ直す | 満たす | `writeTx`・`recheck`（internal/store/admin.go:154） |
| 140 | 2. 世代 → 保存済みの `opId` → 凍結 | 満たす | `writeTx`。順は分岐元と同じ |
| 141 | 3. `base` と、変える記録の競合 | 満たす | `writeTx`・`baseConflict` |
| 142 | 4・5. 番号と置き換え・生成物と H1 の ID | 満たす | `apply`。この PR で変えていない |
| 143 | 6. 検査。落ちたら戻して 422 | 満たす | `checkCatalog`。断った 212 通りで、全部の表の行が変わらない |
| 144 | 7・8. 確かめ・入れる・コミットして 201 | 満たす | この PR で変えていない |
| 145 | `dryRun` は 1〜7 の確かめまでで戻し、何も残さない | 満たす | `notes promote` の予行を含め、行と連番が変わらない |
| 146 | `opId` は同じ要求なら前の結果、違えば 409。形の誤りは 400 | 満たす | `TestSecretMessageAfterShape`・`TestSecretMessageOrder` |

**読み方が 2 つある 3 文**

- **ファイル 4 倍で手間は 5 倍まで**（314 行）: 「どんな形でも」と読むと、3 つの形が外れる。「実装計画に並べた組で」と読むと満たす。3 つの形と数は R-new8 の「残すと決めた物」にあり、私の計測でも新しい形は出なかった
- **秘密があれば `check_failed` で断る**（618 行）と、**ほかの断りの順は変わらない**（717 行）: 秘密と、ロックの後に決まる断り（世代・凍結・保存済みの `opId` など）が重なったとき、どちらを先に返すかが割れる。D176 で人に確かめている。今のコードは 619 行の「ロックの前に照らす」のとおり、秘密が先

### 2. 今回の直し（fdda4a1c..1d3697c）

**新しい問題は、N1 の案内の文だけ。**

| 見た所 | 結果 |
|---|---|
| 予行が何か残すか | 残さない。秘密の本文 10 種 × 引数 3 通り（`--json` を含む）の昇格で、全部の表の行と連番が変わらない |
| 通信の失敗と 5xx | 偽のサーバ 11 種（5xx・切断・空と HTML の 200・予行でない 200・401・転送・題名を替える古いサーバ）× 本文 2 種で、送ったのは予行だけ。0 以外で終わり、標準出力は空で、値は出ない |
| 題名を照らさない古いサーバ | 予行が通った後に、コマンドが 422（`check_failed`）の形で断る |
| 題名の長さ・前後の空白・BOM | 秘密の無いメモの昇格は、分岐元と同じ |
| ほかのプロジェクト | 予行を送らず、今までどおり起票する |
| 権限 | token なし・無効・読むだけ・別のプロジェクトで、秘密の無いメモと同じ断りになる |
| 起票とメモの断りの順 | 秘密に当たったときだけ、`opId` → `slug` か BOM → 秘密の順に返す。秘密の無い要求は、今までの所で断る |

### 3. 分岐元との比べ

**秘密の無い要求は、`code`・文・順のどれも分岐元と同じ。秘密のある要求で、計画の一覧の欄から値は出ない。**

| 突き合わせ | 量 | 結果 |
|---|---|---|
| REST と MCP の書く口 | 3,155 通り | 秘密の無い要求は違い 0。サーバのログにも値は出ない |
| コマンドと `--as` | 1,828 通り | 秘密の無い 996 通りと、ほかのプロジェクトの 234 通りは、終了コード・標準出力・標準エラーが同じ。違うのは `tools` に秘密がある 365 通りだけ。`issue-update` と `wontdo` の 14 通りは、対象の起票が無くて比べにならなかったので、別に 40 通り流し直し、違い 0 |
| 認証と権限の断り（token 5 種 × REST 14 形と MCP 7 形 × 字 4 種 × 予行の有無） | 840 通り | 分岐元と違い 0。秘密があってもなくても、401 と 403 の文が同じ |
| 断った要求が残す物（`opId` あり・なし） | 212 通り | 全部の表の行が変わらない |
| 文書の照らし（無作為の道具と構成） | 60,000 組 | 52,165 組は同じ。違う 7,835 組は、途中から読む欄を 2 つに絞った分で全部説明が付く |

- 計画の一覧に無い欄では、値が見える: 候補の番号・`N-` で始まらないメモの ID・知らないフラグ。どれも送った本人にだけ返る文で、I-new-catalog-echoed-fields の範囲
- 一覧の欄で見えたのは、前に字が付いて行の途中になった鍵の形だけ。秘密らしい文字列の決まりに当たらない
- 秘密のある要求で `code` が変わるのは、どれも 422（`check_failed`）になる向き。例外は N3 の (a) の 2 通りだけ
- 違う 7,835 組のうち 604 組は、読まない欄にあった鍵の形を、更新で読む欄へ移した形。分岐元では前からある分の知らせで、今は 422 になる。計画の「増えた分を断る」のとおり

### 4. 権限・同時の書き込み・記述

- **権限**: 足した照らしは、どの口でも認証と権限の後・ロックの前にある
- **ロックの時間**: メッセージと題名の照らしは、行のロックを取る前に終わる。ロックの中で流れる検査の手間は、下の 5
- **README・OpenAPI・コマンドの使い方**: 秘密の断りと `notes promote` の説明が、実際の動きと合う。MCP の道具の説明は openapi.json から作るので、同じ文になる

### 5. 候補の検査の手間

`TestProposalComposeWork` が数えるのは、合わせの部分だけ。計画は「候補の検査で」と書いているので、検査の全体を自分で数えた。ファイル 1,000 から 4,000 で、消す・変える・足す・足して重なる・逆順の 5 形とも、数えた手間と割り当てが 5 倍以内だった。変える前の文書を読むのは、どれも 1 度。

### 6. 試験が確かめていない所

写しを 42 通りに壊し、対象の版の試験を流した。38 通りで試験が落ちた。

| 壊した所 | 結果 |
|---|---|
| 断りの順（照らす位置・`opId`・`slug`・BOM。8 通り） | `TestSecretMessageAfterShape`・`TestSecretMessageOrder` が落ちる |
| 照らす字（送られた字だけ・直した字だけ・全プロジェクト・全部の文・候補を照らさない。7 通り） | `TestSecretMessages`・`TestWriteEntriesHaveMessageRule` などが落ちる |
| 昇格（予行を省く・通常の要求で送る・コマンドの断りを外す・全プロジェクト。4 通り） | `TestPromoteSecretAfterPermission`・`TestSecretMessageCommands` が落ちる |
| 理由の伏せ字（9 通り） | `TestSecretValuesInReasons`・`TestHideSecret` などが落ちる |
| 文書の照らし・重なり・使い回し・組み立て（8 通り） | それぞれの試験が落ちる |
| 登録を全部の組で比べる・重なるファイルの組を全部並べる（計画の 719 行の 2 つ） | `TestOverlapWork` が落ちる |
| 途中から読む所の 2 通り | **落ちない**（N2） |
| 昇格の予行で、題名の行でなく直した題名を送る | 落ちない。コマンドの断りが同じ文を返すので、違いが出るのは凍結中だけ（今は 422、壊すと 423）。D176 の答えが出たら、その順を固定する試験を足すとよい |
| 使い回す前の文書が、変える前の文書と同じかを見ない | 落ちない。違う文書を渡す経路が今のコードに無いので、答えは変わらない |

## 運用 / インフラ影響

- migration・設定・新しい口は無い
- 道具の棚で、秘密らしい文字列のあるメッセージと題名の書き込みが 422 になる。前からあるメッセージは、読むのも候補の操作も今までどおり

## 検証

- [x] 作業ツリーが空・HEAD が c380c43・対象版と HEAD の差が `outputs/` だけ
- [x] gofmt・`git diff --check`・`go build ./...`・`go vet ./...` は指摘なし
- [x] 全パッケージの試験（DB あり・`-count=1`・`-p 1`・core は単独）: 最上位で成功 637・失敗 0・飛ばし 3（`ai_edu` の clone の場所が要る 2 本と、ほかの試験が子プロセスとして使う 1 本）
- [x] 上の「実装レビュー」の突き合わせ・計測・壊した写し
- [ ] `GOARCH=386`・Windows・実ブラウザは流していない
- [ ] N3 の (b) は、写しから戻した DB を作らず、コードを読んで確かめた
- [ ] 手間は数えた回数で見た。時間の値は測り直していない

## フォローアップ

- [ ] N1: 予行の失敗に付く案内（見送るなら起票する）
- [ ] N2: 試験の組を 2 つ足す（見送るなら起票する）
- [ ] N3: I-0244 の表に 2 行足す
- [x] D176 の答えが出たら、凍結中の昇格の順を試験で固定する（47b5bc2）

## 対応

2026-12-29 Claude Code（実装者）: N2 は試験を足し、N1 は直さずに起票し、N3 は表に足した。次の対象版は 8545bc0123b83adae8c78df3e39cad218cbc5480（1d3697c との差は、`outputs/` の外では `core/catalog_test.go` だけ）。

- N2（8545bc0）: `TestCatalogSecretsInReadValues` に組を 2 つ足した。壊し方を 1 つずつ別の写しに入れて流し、どちらでも、狙った組だけが落ちることを見た。今のコードでは両方通る
  - (a) `範囲` の行をヘッダ表の外でも途中から読む: 通る組「ヘッダ表の外の表の範囲の行」が、`## 説明` の断りになって落ちた
  - (b) 系譜の節を探すときにフェンスの印を見ない: 断る組「フェンスの中の系譜の例の後ろの、系譜の相手の行 ID」が、断られずに通って落ちた
- N1（見送り）: [I-new-dry-run-unknown-note](../issues/I-new-dry-run-unknown-note.md) に起票した。害が余計な確かめだけで、`records push --dry-run` にも前からある動きなので、承認された版の製品のコードを変えない。起票の再現の表は、手元のプロキシで 2 つのコマンドを流して確かめた
- N3: [I-0244](../issues/I-0244-catalog-proposal-message-secret.md) の「対応」の表に 2 行足した。どちらも、分岐元と今の版の写しに、試験の DB で同じ要求を送って確かめた。(a) はメモ（REST と MCP）と起票（REST の `issues`）の両方、(b) は store の `CreateProposals` を直に呼んだ（写しから戻した DB ではなく、前の改訂の行を消して同じ状態にした）

2026-12-30 Claude Code（実装者）: D176 は a（秘密の断りを先に返す。今の版の動きのまま）に決まったので、「試験が確かめていない所」の昇格の行の試験を足した。次の対象版は 47b5bc2b09fe9860450121bb86c07a9716750926（1d3697c との差は、`outputs/` の外では `core/catalog_test.go` と `cmd/issuehub/messages_test.go` だけ）。

- 試験（47b5bc2）: `cmd/issuehub/messages_test.go` の `TestPromoteSecretWhileFrozen`。凍結中の `notes promote` は、題名を取った行が秘密の検査に当たれば 422 `check_failed` で、値が出ず、版と記録が増えない。秘密らしい文字列の無いメモは 423 `frozen`
- 壊した写し: 予行で、題名の行でなく直した題名を送る形にすると、見出しの値が鍵の形のメモが 423 になって、この試験が落ちた

verdict: APPROVE
