# Review: 課題の記録を issuehub の DB だけで持つ Plan の PR 3（コードレビュー・Claude Code の途中のレビュー 22 回目・置き場のファイル操作と CLI の送る側）

| 項目 | 値 |
|---|---|
| レビュー ID | extract-issueflow-claude-code-review-22-d8ed3c54 |
| 作成日時 | 2026-12-10 00:29 JST |
| レビュアー | Claude Code（同じ製品の途中のレビューで、最後の APPROVE に数えない。実装には関わっていない。R-new26 のレビュアーと同じ。受け持ちは置き場のファイル操作と CLI の送る側） |
| ブランチ | `feature/extract-issueflow-pr3` |
| レビュー種別 | 実装 |
| 対象行 | PR 3 |
| 対象版 | d8ed3c54e95d243afdd16fc2ffe9434b315bb067 |
| 比較元 | origin/main（22885023af12ff9259db0c2f172aedff1b4fc2e9） |
| 関連 PR | #5 |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0001 | PR 3 の途中のレビュー（Claude Code の 22 回目）。前回の受け持ちは R-new26（APPROVE・N59〜N62）。見たコードの差分は 663f69f8..d8ed3c54 の cmd（files.go・write.go・試験）。HEAD e02d8f31 と対象版の差は outputs/ の 6 ファイルだけ |

## 依頼

PR 3 の Claude Code のコードレビュー 22 回目。19〜21 の指摘を担当が直した。領域は前回と同じ「置き場のファイル操作」に、CLI の送る側（cmd/issuehub の write.go・client.go の checkUTF8・readText・withOpID・BOM の扱い）を足す。

- 対象版 d8ed3c54e95d243afdd16fc2ffe9434b315bb067（HEAD は記録の commit e02d8f31bc7005f821b72369aa7ca63d0347aac1）。差分は `git diff 663f69f8cdf558f836c84463af91be2f29a49066 d8ed3c54e95d243afdd16fc2ffe9434b315bb067 -- cmd`
- R-new26 と R-new27（B46 の CLI の側・N22）の ## 対応を読む。直し: checkout は引数の ID の重なりを最初に止める。loadState は同じ ID か同じファイルが 2 つある控えを壊れた控えとして止める。残したファイルの案内を控えの有無で分ける。書く前に無かったファイルは placeNew（os.Root.Link で付けて一時ファイルを消す。link が使えなければ rename）。localPath は Clean したパスを返し全部でそれを使う。kit の記録のパスは kitRecordPath の形に限る。CLI は送る文字列を全部 checkUTF8 に通し、ファイルから読む本文は readText（先頭の BOM を 1 つ取り除く）を通す
- 保存先: outputs/reviews/R-new29-extract-issueflow-code-review.md。R-new30・R-new31 には触らない。commit・push をしない
- 重点: (1) N59〜N62 が閉じたか（placeNew の落ちたとき・link の失敗の見分け・rename に戻したときの窓・kit と控えの初回・モード）。(2) loadState の重なりの止まりで正当な控えが止まらないか。TestKitPushOnlyTheRequestedDraft の期待の変更。(3) BOM と UTF-8: 控えのハッシュと送った本文のずれ・取り出し直しでの BOM・「BOM だけを足したファイルは変わっていない」とハッシュの照らしの食い違い・BOM が 2 つ・BOM の後に不正なバイト・空のファイル・BOM だけ・CP932 の案内。(4) kitRecordPath で正当な一式が弾かれないか。(5) 前回と同じ 4 つの壊れ方を、今回変わった経路で
- 検査: gofmt -l・go build ./...・go vet ./...（GOOS=windows と GOOS=darwin の go vet ./cmd/issuehub/ も）・`go test -count=1 -timeout 40m ./cmd/...`（ISSUEHUB_TEST_DATABASE_URL あり）

レビュー方針:
- 指摘は [BLOCKER] / [NICE-TO-HAVE] にラベル分けすること。
- [BLOCKER] がなければ verdict は APPROVE。[NICE-TO-HAVE] のみで差し戻さない。
- 現行スタック（Go の標準の HTTP サーバ / PostgreSQL と pgvector / Garage / React と TypeScript の SPA / @ai-education/ui）は変えない前提。代替ライブラリや全面的な作り直しは指摘しない。
- 当 PR で変更されていない既存コードの bad practice は指摘しない。
- Review file 末尾に verdict (APPROVE / NEEDS WORK / BLOCKED) を 1 行で明示すること。

## 判定

| 項目 | 判定 | スコープ / 意味 |
|---|---|---|
| 最終判定 | NEEDS WORK | N59〜N62 は閉じた。ただし「BOM だけの違いは変わっていない」を changedFiles にだけ入れたので、置き場の変更の判定が 3 か所で食い違う。BOM を付けて保存するエディタで記録を書くと、push の取り出し直しが毎回「送った後に書き換えられていた」と誤って残し、その後の checkout は「未送信の編集がある。送るなら records push」で止まり続け、push は「変わったファイルが無い」と返す（B47。この差分で生じた） |
| Plan 判定 | N/A | 受け持ちの領域のコードだけを見た |
| 実装判定 | NEEDS WORK | BLOCKER が B47。NICE-TO-HAVE が N63 |
| 記録整理 | OK | TestKitPushOnlyTheRequestedDraft の期待の変更は、一式の決まり（kit push は --draft <ID> の下書き 1 つを送る）と合う（下） |

## 指摘事項

| 重大度 | ファイル / 領域 | 指摘 | 推奨修正 |
|---|---|---|---|
| [BLOCKER] MEDIUM B47 | [cmd/issuehub/files.go:396](../../cmd/issuehub/files.go#L396)（`changedFiles` は BOM を除いて比べる）・[:521](../../cmd/issuehub/files.go#L521)（checkout の事前の確かめは除かない）・[:855](../../cmd/issuehub/files.go#L855)（push の取り出し直しの `want` は BOM を除いた送った本文のハッシュ）・[write.go:69](../../cmd/issuehub/write.go#L69)（`readText`） | 置き場の変更の判定が 3 か所で BOM の扱いが違う。(1) **BOM だけを足したファイル**: `records status` は何も出さず、`records push` は「変わったファイルが無い（何も送っていない）」、`records checkout` は「控えと違うファイル（未送信の編集）がある … 送るなら records push」で止まる。案内どおりにしても進めず、そのファイルを消すしか出口が無い（消せば手元の BOM も消える）。(2) **BOM 付きで編集して push**: サーバには BOM なしで入る（版 2）が、取り出し直しは `fileSum`（BOM 付きのファイルのハッシュ）と `want`（BOM を除いた送った本文のハッシュ）が合わないので、「I-0001 は送った後に書き換えられていたので取り出し直していない」と誤って出し、サーバが差し込み直した生成物を取り込まない。控えは送った本文（BOM なし）のハッシュなので status は何も出さないが、次の checkout は (1) と同じく止まり続ける。BOM を付けて保存するエディタ（Windows のメモ帳の UTF-8 (BOM 付き) など）を使う人は、push のたびにこうなる。手順は下の「確かめた手順」 | 置き場の本文の比べを 1 つの関数にそろえる。例: 読んだ本文の比べはどこでも `bytes.TrimPrefix(raw, bom)` の後で行う（checkout の `check` の `string(raw) != body` と `sha256Of(raw) != taken[path]`）。push の取り出し直しの `want` は、読んだときのファイルのバイト列のハッシュ（BOM 込み）を控えて渡す（`writeFileIn` の照らしはバイト列のままでよい）。取り出し直しで BOM が外れるのは、サーバの本文で置き換える以上は仕方がないので、案内か残る制約に書く。試験に、BOM だけを足したファイルの status・push・checkout と、BOM 付きの編集の push の後の取り出し直しと checkout を足す |
| [NICE-TO-HAVE] LOW N63 | [cmd/issuehub/files.go:293-306](../../cmd/issuehub/files.go#L293-L306)（`placeNew`） | link の誤りが「既にある」でなければ、理由を見ずに rename に戻す（コメントは「ハードリンクを作れないファイルシステム」）。rename に戻すと N61 の窓（確かめた後に同じ名前で保存されたファイルを置き換える）が戻るが、R-new26 の ## 対応にはその残る制約が書かれていない。link が失敗するのは、ハードリンクを作れないファイルシステム（EPERM・ENOTSUP・Windows の FAT）のほか、EMLINK・EIO などもある | 戻す理由を `errors.Is(err, errors.ErrUnsupported)`・EPERM・ENOTSUP・EXDEV などに限り、ほかは誤りで止める。少なくとも「ハードリンクを作れない置き場では、確かめから rename までの窓が残る」を残る制約に書く |

## 実装レビュー

### N59〜N62（重点 1）

| 指摘 | 確かめた結果 |
|---|---|
| N59 | 閉じた。控えに P-0001 だけの置き場で I-0001 を取り出す間（`beforeWorkdirPlace` の継ぎ目）に同じ名前のファイルを作ると、終了 2・「0 件を書いた … 控えに無いファイル（records push では送れない）: I-0001 … 別の置き場に records checkout して差分を移す、要らなければそのファイルを消してから流し直す」。案内が控えの有無で分かれた |
| N60 | 閉じた。`records checkout sample P-0001 P-0001` は終了 2・「同じ ID を 2 回渡した（何も読み書きしていない）」で、置き場を作らない |
| N61 | 閉じた（ハードリンクの作れる置き場で）。上の手順で、利用者が置く直前に作ったファイル（`user\n`）はそのまま残り、一時ファイルも残らなかった。link の後・一時ファイルの名前を消す前に落ちると、同じ中身の一時ファイルが残るが、名前が `isTempName` の形なので空の判定と status は数えない（前からの「一時ファイルが残る」と同じ）。置いたファイルのモードは一時ファイルのもの（0644）で、前の rename と同じ。一式の本文・初めての控えも want が空なので同じ経路。rename に戻す所は N63 |
| N62 | 閉じた。`localPath` が整えたパスを返し、`writeFileIn` の確かめ・作る・書く・置き換えが全部それを使う。一式のパスは `recordFilePath(ID, slug)` と同じで、ファイル名が番号付きの ID と slug の形か台帳のときだけ受ける |

### loadState の重なりと kitRecordPath（重点 2・4）

- slug を変えた記録を取り出し直すと、控えは新しいパスの 1 件だけになり（古いファイルは控えから外れて残る）、status・もう一度の checkout は止まらなかった。kit.json はサーバの組み立てが ID で重なりを除く（`reviewKit` の `seen`）ので、正当な一式で重ならない
- TestKitPushOnlyTheRequestedDraft の期待は、下書きが 2 つある kit.json が `checkKitState` の「2 個ある」から `loadState` の「壊れている」で止まるように変わっただけで、どちらも何も送らない。一式の決まり（--draft の下書き 1 つを送る）と合う
- サーバの記録の ID は番号付きだけ（取り込みは仮の名前を拒む）で、slug はサーバの `SlugOK` と `core` の `slugSrc` が同じ形なので、番号付きの記録・台帳の一式は `kitRecordPath` を通る（cmd の一式の試験が通った）。「仮の名前の下書き」はサーバに無いので弾いても困らない

### BOM と UTF-8（重点 3）

| 入力 | 結果 | 判断 |
|---|---|---|
| BOM だけを足したファイル | status 何も無し・push「変わったファイルが無い」・checkout「未送信の編集がある。送るなら records push」 | B47 (1) |
| BOM 付きで編集して push | サーバに BOM なしで入る（版 2）。取り出し直しは「送った後に書き換えられていた」と誤って残す。手元は BOM 付きのまま。status 何も無し。次の checkout は止まる | B47 (2) |
| 不正なバイト（CP932 の `\x82\xa0`） | 「I-0001 (issues/I-0001-sample.md) が UTF-8 でない（何も送っていない。UTF-8 で保存し直す）」 | どのファイルかと直し方を言う。良い |
| BOM が 2 つ | 1 つ目だけ取り除いて送り、サーバが 422（見出しの ID が違う）。何も入らない | 止まる側。案内は分かりにくいが、BOM を 2 つ書く形はまず無い |
| BOM だけのファイル | 空の本文として送り、サーバが 422 | 止まる側 |
| 空のファイル | 同じく 422（コードを読んで同じ経路） | 止まる側 |

`checkStrings` は要求の値の文字列を構造体の欄・ポインタ・map のキーと値・slice まで全部辿り、`withOpID` は書き込みの要求のすべての口が通るので、引数の不正な UTF-8 も送らずに止まる。

### 4 つの壊れ方（重点 5。今回変わった経路）

| 経路 | 失う | 外 | 待つ | 見えない |
|---|---|---|---|---|
| checkout の重なり | ○（何も読み書きしない） | ○ | ○ | — |
| 残したファイル（控えの有無で案内） | ○ | ○ | ○ | — |
| placeNew | ○（link の置ける置き場。rename に戻すと窓は N63） | ○（整えたパスで link） | ○ | — |
| kit（kitRecordPath） | ○ | ○（控え・鍵の名前を書かない） | ○ | — |
| push の BOM | ○（手元のファイルは残す） | ○ | checkout が止まり続ける（B47） | 取り出し直しが生成物を取り込まない（B47） |

### 確かめた手順

663f69f8 と同じく、cmd の試験の仕組み（`clientFixture`・継ぎ目）で流した（試験のファイルは消した）。

1. B47 (1): `records checkout sample I-0001 --dir d` → `issues/I-0001-sample.md` の先頭に `EF BB BF` を足す → `records status d`（`M` 無し）→ `records push d -m x`（終了 0・「変わったファイルが無い」）→ `records checkout sample I-0001 --dir d`（終了 2・「控えと違うファイル（未送信の編集）がある … 送るなら records push」）
2. B47 (2): 同じ置き場で、先頭に BOM を付けて 1 行書き足す → `records push`（終了 0・「版 2: I-0001」と「送った後に書き換えられていたので取り出し直していない」）→ ファイルは BOM 付きのまま・サーバの本文は BOM なしで書き足しあり → `records status`（`M` 無し・版 2）→ `records checkout sample I-0001`（終了 2・1 と同じ文）
3. CP932・BOM 2 つ・BOM だけ・N59・N60・N61（モードと一時ファイル）・slug を変えた記録の取り出し直しは上の表のとおり

## 検証

- [x] HEAD は e02d8f31bc7005f821b72369aa7ca63d0347aac1、対象版 d8ed3c54 からの差は outputs/ の 6 ファイルだけ
- [x] files.go・write.go の差分と、関わる所（checkout の事前の確かめ・changedFiles・push の取り出し直し・placeNew・kitRecordPath・checkStrings）を読んだ。サーバの一式の組み立て（internal/store/kit.go）と ID・slug の形（core/recordid.go）を読んだ
- [x] スクラッチパッドに d8ed3c54 を `git archive` で写し、上の手順を流した。外のサービスは使っていない
- [ ] link の失敗に戻す経路（ハードリンクを作れない置き場）は流していない（コードを読んだだけ）。Windows と macOS の実機では流していない（vet だけ）

検査（d8ed3c54 を写した木で）: `gofmt -l .` は出力なし。`go build ./...`・`go vet ./...`・`GOOS=windows go vet ./cmd/issuehub/`・`GOOS=darwin go vet ./cmd/issuehub/` は通った。`go test -count=1 -timeout 40m ./cmd/...`（`ISSUEHUB_TEST_DATABASE_URL` あり）は ok（402 秒）。

NEEDS WORK

## 対応

取り込んだ側（Claude Code）が書く。この Review の N63 は R-new31 の N63 と番号が重なる（意味は別）ので、ここでは「R-new29 の N63」と呼ぶ。
B47（R-new31 の B47 と同じ穴）と R-new29 の N63 は 6aa05ab50a7003ce8fe7fb1bb92be08e5c42535e で直した。どちらも試験を先に書き、直す前の版で落ちることを確かめてから直した。

### B47（BOM の扱いが比べる所ごとに違う）

- **直し**: 置き場のファイルの「中身」を 1 つに決めた。中身は先頭の BOM を 1 つ取り除いたバイト列（`contentOf`）で、控え（`.issuehub/`）に持つ SHA-256 は今までどおりサーバの本文（BOM なし）のもの。ファイルと控え・サーバの本文を比べる所はすべて中身で比べ（`contentSum`）、書く直前の「読んだときから変わっていないか」の照らしだけは生のバイト列（BOM 込み）で比べる。比べる所の一覧:

| 比べる所 | 比べるもの | 読み方 |
|---|---|---|
| `changedFiles`（`records status` と `records push` の送るものの選び） | 置き場のファイルと控え | `contentSum(raw)` と控えの SHA-256 |
| checkout の事前の確かめ（`check`） | 置き場のファイルとサーバの本文・控え | `contentOf(raw)` とサーバの本文、`contentSum(raw)` と控え。どちらかが同じなら未送信の編集ではない |
| checkout の書く直前（`writeFileIn` の `want`） | 書く直前のファイルが、事前の確かめで読んだファイルと同じか | 生のバイト列の SHA-256（事前の確かめで読んだもの） |
| push の取り出し直し（`writeFileIn` の `want`） | 書く直前のファイルが、送る前に読んだファイルと同じか | 送る前に読んだ生のバイト列の SHA-256。同じなら「書き換えられていない」と読み、サーバの本文（BOM なし）で書き直す |
| `kit`（一式を置く） | 置く先にファイルが無いこと | `want` は空（あれば書かない） |
| 送る本文（`readText`。`records push`・`--from`・`--body-file`） | — | `contentOf` で読む |

- **残る制約（案内）**: 取り出し直しはサーバの本文で置き換えるので、BOM を付けて保存したファイルは BOM なしになる（コメントにも書いた）。中身は変わらない
- **試験**: `TestWorkdirBOMReadsTheSameEverywhere`（DB あり）。表の行は「変えていない・BOM だけを足した・BOM と編集・編集だけ・BOM が 2 つ・BOM だけのファイル・空のファイル」。行ごとに、status・checkout・push の 3 つが「変わっていない」を同じに読むこと、「書き換えられていた」の注意が出ないこと、送った行は置き場のファイルがサーバの本文になり、その後の status が空で checkout が通ることを見る。BOM が 2 つ・BOM だけ・空のファイルは、3 つの口とも「変わった」と読み（BOM が 2 つなら 2 つ目は中身に残る）、push は誤りで終わって版を進めない。直す前の版では「BOM だけを足した」（checkout が止まる）と「BOM と編集」（誤った「書き換えられていた」の注意）の 2 行で落ちた

### R-new29 の N63（`placeNew` が link のどの誤りでも rename に戻る）

- **直し**: rename に戻すのは、ハードリンクを作れない誤り（`errors.ErrUnsupported`・EPERM・EXDEV・Windows の ERROR_INVALID_FUNCTION と ERROR_NOT_SUPPORTED）のときだけにした（`linkUnsupported`）。ほかの誤り（EMLINK・EIO など）はそのまま返し、一時ファイルを消す。rename に戻した置き場では、確かめから rename までの窓（確かめた後に同じ名前で保存されたファイルを置き換える）が戻ることをコメントの残る制約に書いた
- **試験**: `TestPlaceNewFallsBackOnlyWhenLinksUnsupported`（DB なし。link の継ぎ目 `rootLink` で誤りを返す）。ErrUnsupported と EPERM は書けて、EMLINK と EIO は誤りで書かず、どれも一時ファイルが残らない。直す前の版（継ぎ目だけを足した）では EMLINK と EIO の行で落ちた（rename に戻って書いた）
