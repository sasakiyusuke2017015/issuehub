# Review: 課題の記録を issuehub の DB だけで持つ Plan の PR 3（コードレビュー・Claude Code の途中のレビュー 19 回目・置き場のファイル操作）

| 項目 | 値 |
|---|---|
| レビュー ID | extract-issueflow-claude-code-review-19-663f69f8 |
| 作成日時 | 2026-12-09 22:43 JST |
| レビュアー | Claude Code（同じ製品の途中のレビューで、最後の APPROVE に数えない。実装には関わっていない。R-new14〜R-new25 のうち Claude Code の回のレビュアーと同じ。今回は 3 人で領域を分けた回で、受け持ちは置き場（作業ディレクトリ）のファイル操作） |
| ブランチ | `feature/extract-issueflow-pr3` |
| レビュー種別 | 実装 |
| 対象行 | PR 3 |
| 対象版 | 663f69f8cdf558f836c84463af91be2f29a49066 |
| 比較元 | origin/main（22885023af12ff9259db0c2f172aedff1b4fc2e9） |
| 関連 PR | #5 |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0001 | PR 3 の途中のレビュー（Claude Code の 19 回目）。Codex v7（R-new16・BLOCKED・B40〜B43）への対応の版。受け持ちは cmd/issuehub の files.go・files_unix.go・files_other.go と、それを呼ぶ write.go・client.go の該当部分。差分（fd1db353..663f69f8）だけでなく、この領域を初めから読んだ。HEAD 132d9c9b と対象版の差は outputs/ の 3 ファイルだけ |

## 依頼

PR 3 の Claude Code のコードレビュー 19 回目。Codex の v7 が BLOCKED（B40〜B43）で、担当が直した。今回は 3 人で領域を分け、受け持ちは「置き場（作業ディレクトリ）のファイル操作」: cmd/issuehub の files.go・files_unix.go・files_other.go と、それを呼ぶ write.go・client.go の該当部分。

- 対象版 663f69f8cdf558f836c84463af91be2f29a49066（HEAD は記録の commit 132d9c9b48b2c83f2094fdb2472bddef2d53e2d0）。Codex の前回の対象版からの差分は `git diff fd1db3532372307dbc40ab9183882fb7b28416fb 663f69f8cdf558f836c84463af91be2f29a49066 -- . :!outputs`
- R-new16（Codex v7。B40・B42 と ## 対応）を読む。直し: writeFileIn(root, rel, body, want) が rename の直前に種類・有無・ハッシュを照らし直す（変わっていれば書かずに errChanged）。checkPath が根から対象までの各要素を Lstat する。readFileIn は O_NONBLOCK で開き SameFile で照らす。push は送る前に全部の記録を changedFiles で読む。saveState は読んだときの控えのハッシュを照らし直す
- 保存先: outputs/reviews/R-new26-extract-issueflow-code-review.md。R-new27・R-new28 には触らない。commit・push をしない
- やり方: 差分だけでなく領域を初めから読む。「置き場の利用者のファイルを黙って失う・置き場の外や意図しない所に書く・止まる / 待ち続ける・サーバに入ったのに手元がそう見えない」の 4 つの壊れ方を、checkout・status・push（--dry-run・--draft・取り出し直し）・kit・review-kit・ロック・控えの全部の経路について、置き場の状態ごとに表にして確かめる
- 特に: (1) errChanged の後の控えと終了コードと案内。want が "" のときに照らしと rename の間に他人が作ったファイルを上書きしないか。(2) checkPath と実際に開く / 書くまでの間の差し替え。サーバから来た slug / パスの `..`・空の要素・絶対パス・NUL。(3) O_NONBLOCK の後の読みと Windows のビルド。(4) ロックのファイルが残ったとき・ロックのパスが symlink のとき。(5) saveState の照らし直しで正当な流れが止まらないか
- 検査: gofmt -l・go build ./...・go vet ./...（GOOS=windows go vet ./cmd/issuehub/ も）・`go test -count=1 -timeout 40m ./cmd/...`（ISSUEHUB_TEST_DATABASE_URL あり）

レビュー方針:
- 指摘は [BLOCKER] / [NICE-TO-HAVE] にラベル分けすること。
- [BLOCKER] がなければ verdict は APPROVE。[NICE-TO-HAVE] のみで差し戻さない。
- 現行スタック（Go の標準の HTTP サーバ / PostgreSQL と pgvector / Garage / React と TypeScript の SPA / @ai-education/ui）は変えない前提。代替ライブラリや全面的な作り直しは指摘しない。
- 当 PR で変更されていない既存コードの bad practice は指摘しない。
- Review file 末尾に verdict (APPROVE / NEEDS WORK / BLOCKED) を 1 行で明示すること。

## 判定

| 項目 | 判定 | スコープ / 意味 |
|---|---|---|
| 最終判定 | APPROVE | 4 つの壊れ方を経路と状態ごとに確かめ、利用者のファイルを黙って失う・置き場の外に書く・待ち続ける形は、R-new16 の ## 対応の残る制約（最後の確かめから rename までの間・確かめてから開く / 書くまでの経路の差し替え）のほかに見つからなかった。errChanged の後の控えと案内に 2 つの食い違い（N59・N60）と、制約の窓を狭められる所（N61）があるが、どれも手元のファイルは残り、BLOCKER ではない |
| Plan 判定 | N/A | 受け持ちの領域のコードだけを見た |
| 実装判定 | APPROVE | NICE-TO-HAVE が N59〜N62 |
| 記録整理 | OK | R-new16 の ## 対応の B40・B42 の残る制約は、下の確かめと合う |

## 指摘事項

| 重大度 | ファイル / 領域 | 指摘 | 推奨修正 |
|---|---|---|---|
| [NICE-TO-HAVE] LOW N59 | [cmd/issuehub/files.go:519-547](../../cmd/issuehub/files.go#L519-L547)（checkout の残したファイル） | 控えに無い記録（初めて取り出す記録）のファイルが書く直前に作られて残ったとき、案内は「records status で見て、送るなら records push」と言うが、その記録は控えに入らないので status に出ず、push でも送れない。次の checkout は「控えに無いファイルがある」で止まる。手順: 控えのある置き場に P-0001 だけを取り出した後、`beforeWorkdirRename` の継ぎ目で `issues/I-0001-sample.md` を作り、`records checkout sample I-0001` → 終了 2・`0 件を書いた … I-0001 (issues/I-0001-sample.md)`。続く `records status` は何も出さず、もう一度の checkout は「控えに無いファイル」で止まった。ファイルは残るので失わない | 残したファイルを、控えにある記録（status と push で扱える）と控えに無い記録（別の置き場に取り出して移すか、消してから流し直す）に分けて案内する（事前の確かめの edited / untracked と同じ分け方） |
| [NICE-TO-HAVE] LOW N60 | [cmd/issuehub/files.go:396-536](../../cmd/issuehub/files.go#L396-L536)（checkout の引数の ID） | 同じ ID を 2 回渡すと（`records checkout sample P-0001 P-0001`）、同じファイルを 2 回書き、控えに同じ ID の記録が 2 つ入る。前の控えが無い置き場では、2 回目の書き込みが 1 回目の結果を「確かめた後に変わった」と見て、終了 2 で「1 件を書いた。P-0001 は書いていない」と出る（ファイルは取り出した本文で正しい）。前の控えがある置き場では、サーバの本文が前と同じなら終了 0 で控えに同じ記録が 2 つ、サーバの本文が変わっていれば、新しい記録と前の控えの記録（古いハッシュ・古い版）が並び、status が変えていないファイルを M と出し、push は古い版を base に送って 409 になる（手で控えを直すまで続く）。打ち間違いで入る | 取り出す ID を最初に重ねずにそろえる（`slices.Compact(slices.Sorted(...))` か、重なりを使い方の誤りにする） |
| [NICE-TO-HAVE] LOW N61 | [cmd/issuehub/files.go:256-263](../../cmd/issuehub/files.go#L256-L263)（writeFileIn の want が空のとき） | 無かったはずのファイル（初めて取り出す記録・一式の本文・初めての控え）は、最後の確かめ（fileSum）から rename までの間に利用者が同じ名前で保存すると、rename が黙って置き換える。R-new16 の ## 対応の残る制約（最後の確かめから rename までの間）に入っているので BLOCKER にしない。ただし「無いまま」のときは、置き換えない書き方で窓を無くせる | want が空のときは、一時ファイルを `root.Link(tmp, p)`（go.mod の Go 1.27 の os.Root にある。既にあれば失敗する）で付けてから一時ファイルを消す。ハードリンクを作れないファイルシステムでは今の rename に戻す。失敗が「既にある」なら errChanged |
| [NICE-TO-HAVE] LOW N62 | [cmd/issuehub/files.go:207-263](../../cmd/issuehub/files.go#L207-L263)（writeFileIn のパスの形）・[:942-946](../../cmd/issuehub/files.go#L942-L946)（一式のパス） | サーバを信用しない側の検査は `localPath`（`filepath.IsLocal`）だけで、置き場の外（絶対パス・`..` で出る・空）は止まる。NUL は OS の呼び出しが誤りにする。ただし (a) writeFileIn は `checkPath` を `filepath.Clean` したパスで当てるのに、`MkdirAll` と `Rename` は Clean していないパスで呼ぶので、`plans/a/../x.md` のような形では、確かめた経路（`x.md`）と書く経路（`plans/a` を通る）が違う（`plans/a` を作り、そこが置き場の中を指す symlink なら別の所に書く）。(b) 一式のパスは形を見ないので、`kit.json`・`.issuehub.lock`・`.issuehub/state.json` を指す一式でも書く（一式は空の置き場に書くので利用者のファイルは失わない）。サーバは slug を `^[A-Za-z0-9]+(?:-[A-Za-z0-9]+)*$` に限り、パスは recordPath で組むので、今のサーバからは来ない | localPath で Clean したパスを返し、writeFileIn は全部の操作をそのパスで行う。一式のパスは recordFilePath と同じ形（記録の置き場の `.md`）に限る |

## 実装レビュー

### 経路と置き場の状態

「失う」= 利用者のファイルを黙って失う、「外」= 置き場の外や意図しない所に書く、「待つ」= 止まる / 待ち続ける、「見えない」= サーバに入ったのに手元がそう見えない。○ は起きないことを確かめた（試験・手で流した手順・コードを読んだ）。

| 状態 | checkout | status | push（取り出し直しまで） | push --dry-run・一式の push（--draft） | reviews kit | ロック・控え |
|---|---|---|---|---|---|---|
| 空・無い置き場 | 作って書く。○ | 控えが無いと止まる。○ | 控えが無いと何も送らない。○ | 同じ。○ | 作って書く。○ | 初めての控えは want 空（N61 の窓） |
| 控えあり（同じプロジェクト・世代） | 控えのまま・取り出す本文と同じファイルだけ上書き。○ | ○ | ○ | 書かない（dry-run）・一式は取り出し直さない。○ | 空でないので止まる。○ | 控えは読んだときのハッシュで照らす。○ |
| 別プロジェクト・別世代の控え | 何も書かずに止まる。○ | 表示だけ。○ | サーバが 409。○ | 同じ。○ | 止まる。○ | ○ |
| 未送信の編集・控えに無いファイル | 事前の確かめで止まる。書く直前の編集は残す（案内は N59） | M で出る。○ | 送る。送った後の編集は残し、控えは送った本文の組。○ | 下書き以外の変更があれば止まる。○ | 止まる。○ | ○ |
| symlink（親・末端・外も中も） | checkPath で止まる（書く前）。○ | 止まる。○ | 送る前に止まる。○ | 送る前に止まる。○ | 空でないと数えて止まる。○ | 控えの書き先も読む時点で確かめる。○ |
| FIFO・ディレクトリ | 通常のファイルでないと止まる。開いても待たない（O_NONBLOCK）。○ | ○ | 送る前に止まる。○ | ○ | 止まる。○ | ○ |
| 読めない権限・読み取り専用のディレクトリ | 誤りで止まる。前の控えは書かない（先に書いたファイルは取り出した本文。次の checkout で戻る）。○ | 誤りで止まる。○ | 送った後なら「入ったが途中で止まった」と出す（下の見えない）。○ | ○ | 誤りで止まる（一部だけ書いた置き場は次の kit で空でないと止まる）。○ | ロックは外す。○ |
| 巨大なファイル | 全部を読む（上限なし。待ち続けはしない） | 同じ | 同じ（送る大きさはサーバの上限で決まる。手元では見ていない） | 同じ | — | — |
| 同時に 2 つ | ロックで止まる。○ | ロックを取らない（読むだけ） | ロックで止まる。○ | 同じ。○ | ロックで止まる。○ | O_EXCL。symlink でも EEXIST で止まり、指す先を作らない。○ |
| 途中で落ちる・Ctrl-C | 一時ファイルとロックが残る。ロックは案内どおり人が消す。一時ファイルは空の判定と status が数えない。○ | — | 送った後に落ちると、手元は送る前の控えのまま（見えない。下） | — | 同じ。○ | ロックが残る（下） |

確かめた手順（受け持ちの試験とは別に、試験の継ぎ目と同じ置き場で流した）:

- ロックのパスが置き場の外を指す symlink: checkout は「別の issuehub が使っている」で止まり、指す先のファイルは作られなかった
- push の取り出し直しの途中で state.json を書き換える（`beforeWorkdirRename` で控えに 1 文字足す）: 終了 2・「送った分は版 2 に入ったが、取り出し直しの途中で止まった（控えは送る前のまま…別の置き場に records checkout して…）」。ファイルは取り出し直した本文で、status は M と出る。サーバに入ったことは案内に出るので、黙って見えなくなるのではない（R-new16 の ## 対応のとおり）
- 読み取り専用の `issues/` に I-0001 を取り出す: 終了 2・一時ファイルの作成の誤り。前の控えはそのまま、ロックは外れた
- N59・N60 の手順は上の表

### 重点への答え

1. **errChanged の後**: checkout は残したファイルの記録の控えを前のまま（無ければ入れない）にして終了 0 でない。push は送った本文・送った版・その改訂の組を控え、終了 0 で知らせる。push はサーバへの書き込みが入ったので 0、checkout は頼まれた取り出しが一部できなかったので 0 でない、という分け方は妥当。残したファイルは、控えにある記録なら次の status に M・push で送れる（担当の試験どおり）。控えに無い記録は N59。want が空のときの上書きの窓は N61（残る制約の中）
2. **確かめてから開く / 書くまで**: 読む口は開いた物が確かめた通常のファイルと同じかを SameFile で見るので、末端や親を差し替えても別のファイルを読まない。書く口は rename の直前に経路を確かめ直し、その後の差し替えだけが残る（R-new16 の残る制約に書かれている）。os.Root が置き場の外への symlink を拒むので、どの窓でも書く先は置き場の中。サーバから来たパスは N62
3. **O_NONBLOCK**: 開いた後は Stat で通常のファイルと確かめてから読むので、通常のファイルでは旗は効かず、待たない。FIFO に差し替えられたときも開く所で待たず、Stat で止まる。`GOOS=windows go vet ./cmd/issuehub/` と `GOOS=darwin go vet ./cmd/issuehub/` は通った
4. **ロック**: 残ったロックは案内（パス付きで消してから流し直す）で止まり、何も書かない。symlink のロックも同じく止まる。CLI は SIGINT を受けないので、Ctrl-C でロックが残り、毎回人が消すことになる（何も失わない。この PR で変えていない所なので指摘にしない）
5. **saveState の照らし直し**: 控えを書くのは checkout・push・kit のどれも 1 回だけで、同じプロセスの 2 回目の保存は無い。checkout は前の控えのハッシュを継ぎ、前の控えが無ければ「無いまま」を確かめる。正当な流れは止まらない（cmd の試験が全部通った）

client.go と write.go の該当部分: 置き場の中を読み書きするのは files.go だけで、write.go の `--body-file`・`--from` は利用者が渡したパスを `os.ReadFile` で読む（置き場の外の、利用者が選んだファイル）。HTTP の client は 60 秒の上限があるので、push や checkout がサーバを待ち続けることはない。

## 検証

- [x] HEAD は 132d9c9b48b2c83f2094fdb2472bddef2d53e2d0、対象版 663f69f8 からの差は outputs/ の 3 ファイルだけ
- [x] files.go（988 行）・files_unix.go・files_other.go を初めから読み、write.go・client.go・server.go の置き場とファイルと HTTP の所を読んだ
- [x] スクラッチパッドに 663f69f8 を `git archive` で写し、cmd の試験の仕組み（clientFixture・`beforeWorkdirRename`）で上の 6 つの手順を流した。外のサービスは使っていない
- [ ] Windows と macOS の実機では流していない（vet だけ）。大文字小文字を区別しないファイルシステム・Windows の予約名は依頼どおり見ていない。ほかの package の試験はほかのレビュアーの受け持ち

検査（663f69f8 を写した木で）: `gofmt -l .` は出力なし。`go build ./...`・`go vet ./...`・`GOOS=windows go vet ./cmd/issuehub/`・`GOOS=darwin go vet ./cmd/issuehub/` は通った。`go test -count=1 -timeout 40m ./cmd/...`（`ISSUEHUB_TEST_DATABASE_URL` あり）は ok（460 秒）。

APPROVE

## 対応

取り込んだ側（Claude Code）が書く。この Review の N59〜N62（同じ回の R-new28 にも N59 があるので、ここでは「R-new26 の N59」と呼ぶ）をすべて直した。直した commit は 3bdde499012e255cc432a987e47b1e77b6d67bff。
どれも試験を先に書き、直す前の版（fb7022b9）で落ちることを確かめてから直した。見送りはない。

| 指摘 | 対応 |
|---|---|
| R-new26 の N59（控えに無い記録の残したファイルの案内） | checkout が書く直前に変わって残したファイルを、控えにあるファイル（控えは前のまま。status に出て push で送れる）と控えに無いファイル（初めて取り出す記録・名前の変わった記録。push では送れない）に分けて案内する。案内の文は事前の確かめ（未送信の編集・控えに無いファイル）と同じ部品（`editedHint`・`untrackedHint`）を使う。試験 `TestCheckoutKeepsNewFileMadeWhileWriting`（控えに P-0001 だけの置き場で I-0001 を取り出す間に同じ名前のファイルを作る）と、`TestCheckoutKeepsEditsMadeWhileWriting` の案内の確かめ。直す前は、控えに無いファイルにも「records push」と案内して落ちた |
| R-new26 の N60（同じ ID を 2 回渡す） | checkout は引数の ID の重なりを、サーバを読む前・置き場を開く前に使い方の誤りとして止める（ID を並べて受けるコマンドは checkout だけ。reviews kit は ID を 1 つ受ける）。控えを読む `loadState` は、同じ ID か同じファイル（整えたパスで比べる）の記録が 2 つある控えを壊れた控えとして止める（status・push・checkout のどれも）。試験 `TestCheckoutRejectsRepeatedIDs`。直す前は、重ねた checkout が書いて置き場を作り、重なった控えで status が通った。一式の kit.json に下書きが 2 つある場合は、前は `checkKitState` の「2 個ある」で止まり、今は `loadState` の「壊れている」で先に止まる（`TestKitPushOnlyTheRequestedDraft` の期待を合わせた。どちらも何も送らない） |
| R-new26 の N61（無かったファイルの rename の窓） | go1.27.4 の `os.Root` に `Link` があることを `go doc os.Root.Link` で確かめた。書く前に無かったファイル（初めて取り出す記録・一式の本文・初めての控え）は、一時ファイルを `root.Link` で書く先の名前に付けてから一時ファイルの名前を消す（`placeNew`）。書く先が既にあれば `errChanged` で書かない。ハードリンクを作れないファイルシステムでは今の rename に戻す。試験 `TestCheckoutKeepsNewFileMadeWhileWriting` の「最後の確かめの後・置く直前」（継ぎ目 `beforeWorkdirPlace` で同じ名前に保存する）。直す前は終了 0 で利用者のファイルを置き換えた |
| R-new26 の N62（確かめる経路と書く経路のずれ・一式のパス） | `localPath` が `filepath.Clean` で整えたパスを返し、`writeFileIn` は確かめ（`checkPath`・`fileSum`）・`MkdirAll`・一時ファイル・置き換えのすべてをそのパスで行う。一式の記録のパスは `kitRecordPath` で、`recordFilePath(ID, slug)` と同じで、ファイル名が番号付きの ID と slug の形（`core.ParseFileName`）か台帳のときだけ受ける（kit.json・`.issuehub/`・`..` を含む slug・メモ・仮の ID を受けない）。試験 `TestWorkdirPathShapes`。直す前は `plans/a/../x.md` を整えずに返し、一式のパスの 7 つの形をどれも受けた |
