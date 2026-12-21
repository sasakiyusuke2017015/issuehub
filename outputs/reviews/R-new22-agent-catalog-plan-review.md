# Review: 道具の棚（P-new-agent-catalog）の計画レビュー（Codex 6 回目）

| 項目 | 値 |
|---|---|
| レビュー ID | agent-catalog-codex-plan-review-06-c557ac83 |
| 作成日時 | 2026-12-21 20:46 JST |
| レビュアー | Codex |
| ブランチ | `docs/agent-catalog` |
| 対象版 | c557ac839b6c21ac60bf8430f7c344a054734459 |
| 関連 PR | TBD |
| レビュー種別 | 計画 |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-new-agent-catalog | |

## 依頼

```text
計画レビューをしてください（Codex の計画レビュー 6 回目。Plan は Claude Code が書き、Codex の 5 回目（R-new15）の差し戻しを人の決定 D79 = a のとおり取り込んだ後、Claude Code の計画レビューを 6 回受けた（R-new16・R-new17・R-new18 は NEEDS WORK で取り込み済み、R-new19 は APPROVE、人の決定 D81 = b で R-new19 の NICE-TO-HAVE 3 件を本文で直した版の R-new20 は NEEDS WORK で取り込み済み、R-new21 は APPROVE）。R-new21 の対象版 4d9edbad13511415a11d289900ac89a957d5bc6a から c557ac839b6c21ac60bf8430f7c344a054734459 までの差は、R-new21 の記録と起票 I-new-catalog-review21-nice と、判断ログ・進捗表の記入だけ。マージ前の最後の APPROVE は書いた製品と別の製品が出すので、このレビューがそれに当たる）。

- 作業ディレクトリ: /home/sdt_op/issuehub-agent-catalog（git worktree・ブランチ docs/agent-catalog）。/home/sdt_op/issuehub（本体）と /home/sdt_op/ai_edu は読むだけ
- 手順と観点は /home/sdt_op/issuehub-agent-catalog/.claude/commands/issue-plan-review.md と .claude/rules/plan-review-workflow.md に従う
- 対象: outputs/plans/P-new-agent-catalog.md（AI エージェントの道具（エージェント・コマンド・スキル・ルール・フック・MCP の設定・Codex のスキル）を ai_edu・issuehub・wanonwan をまたいで issuehub の記録として持ち、育て、評価して、プロジェクトの構成へ書き出す仕組み）と、起票 outputs/issues/I-new-ai-hub-later-stages.md・I-new-catalog-snapshot.md・I-new-catalog-review4-nice.md・I-new-catalog-review6-nice.md・I-new-catalog-review10-nice.md・I-new-catalog-review12-nice.md・I-new-catalog-review14-nice.md・I-new-catalog-review18-nice.md・I-new-catalog-review19-nice.md・I-new-catalog-review20-nice.md・I-new-catalog-review21-nice.md
- 対象版: c557ac839b6c21ac60bf8430f7c344a054734459（読む前に git -C /home/sdt_op/issuehub-agent-catalog rev-parse HEAD がこの値であることを確かめる。違えば読まずにその旨だけを返す）
- 前回の Codex のレビュー: outputs/reviews/R-new15-agent-catalog-plan-review.md（Codex 5 回目・NEEDS WORK・対象版 26fa7dc864761d7c478611bd0b08a44499f950ce・BLOCKER 3）。前回からの差分は git -C /home/sdt_op/issuehub-agent-catalog diff 26fa7dc864761d7c478611bd0b08a44499f950ce c557ac839b6c21ac60bf8430f7c344a054734459 -- outputs で読める
- 5 回目の B1〜B3 の直しの場所（R-new15 の末尾の「## 対応」と、Plan の判断ログの 2026-12-21 の Codex 5 回目の行）:
  - B1 パスの入れ替わり（ファイルとディレクトリ・親子・大文字小文字）: 設計の「道具の持ち方」の検査で「重なる」を、同じパス・親子のパス・ある所までが同じで次の名前が大文字小文字だけ違うパス（途中のディレクトリを含む。Unicode の単純な大文字小文字の畳み込み・名前は NFC）の 3 つの形に決めた。「書き出しと配布」に「表を当てる前のパスの検査と、当てる順」の節を足し、入れ先の今の種類と親を見て、管理の削除で解ける組だけを進め、ほかは書く前に止まるとした。当てる順（検査 → 深い順の削除 → 一時ファイルからの作る・上書き → 登録 → 控え）と、途中で落ちたときの戻し方を書いた
  - B2 候補を採る手順の版の受け渡し: 「操作の口と API とコマンド」に「人が読んだ版を照らす操作」の表を足し、候補を採る・断る・直す・付け替える（--version に候補の版）、構成の固定（読んだ改訂の番号）、状態・範囲・道具の削除（--revision に読んだ改訂）の読む口と渡す引数と 409 を、API・コマンド・ブラウザでつないだ。検証 1〜4 の手順をこの形に書き直した
  - B3 フックの登録の手直し: 「取り込みと育てる」に「今の現物を道具に引き当てる決まり」の表を足し、控えの登録の command を手で変えたとき、今の項目が持つフックのパスで控えの道具に引き当て、古い鍵の削除と新しい鍵の追加を 1 つの候補にする条件を決めた。kits propose は対象の道具を全部判定してから 1 回の書き込みで送る
- その後の Claude Code のレビューで直した点（各 Review の末尾の「## 対応」と判断ログの行）:
  - R-new16（NEEDS WORK・BLOCKER 3）: 控えにだけあるパスの親が今通常のファイルの行・今回のパスが今ディレクトリなら下の 0 個を含めて木ごと消してから作る・kits propose の全部判定・「重なる」を名前ごとに比べる定義にして途中のディレクトリだけが大文字小文字で違う組を入れ、名前の大文字小文字だけを変える改訂は 2 回の書き出しにした。ほかに kits status の出力の 3 つの分け方・一時ファイルの名前・取り込みの「作れなかった」・tools delete の版を照らす
  - R-new17（NEEDS WORK・BLOCKER 3）: プロジェクトが名前の大文字小文字を変えたら kits propose も止め、git mv で戻す案内・道具の本文にできない中身（秘密らしい文字列など）を持つ候補は作らない（422）・一時ファイルを書くパスに .issuehub-tmp を付けた名前にした。ほかに .gitignore で除いたファイル・空のパック・取り込みの鍵は文字列どおり・2 回の書き出しの allow-missing と共有ディレクトリ・NFC
  - R-new18（NEEDS WORK・BLOCKER 1）: 書き出しが書く範囲（.claude と .agents の下・根の AGENTS.md と .mcp.json と issuehub.lock.json と、それぞれの一時ファイル）を 1 か所で決め、控えも一時ファイルから名前を変えて書き、take-over の戻し方の git clean の範囲をこれに合わせた。ほかに道具の本文にできない中身を 1 か所で定義（NFC でないパス・途中のディレクトリの .issuehub-tmp を含む。proposal-update も 422）・1 ファイルの道具の名前の大文字小文字の引き当て・期待 A と C と検証 4 で作れなかった道具の扱い・.gitignore で除かれたパスへの書き出しは take-over によらず止まる
  - R-new19（APPROVE・NICE-TO-HAVE 7。I-new-catalog-review19-nice に起票）
  - 人の決定 D81 = b で直した 3 件（判断ログの D81 の 2 行）: 1. 除かれたの判定を 1 つにした（入れ先が git の作業ツリーの根なら git 自身の判定と同じで、各階層の .gitignore・info/exclude・core.excludesFile を含み、追跡しているファイルは除かれていない。根でなければ除かれたパスは無く、take-over は止まる）。take-over の未 commit の変更から入れ子の作業ツリーの中を除いた 2. 一時ファイルの掃除を、今回と控えのファイルのパスと設定のファイルと控えに .issuehub-tmp を付けた決まった名前だけにし（ディレクトリをたどらない。別のセッションの worktree と除かれたディレクトリの中を触らない）、git clean は -x と -ff を付けないので除かれたファイルと入れ子の作業ツリーを消さないと書いた 7. ファイルであるべき名前（.claude/settings.json・.claude/settings.local.json・AGENTS.md）と重なるパスを 422 にし、書き出しのパスの検査に設定のファイルと控えの行を足した
  - R-new20（NEEDS WORK・BLOCKER 1）: パスの検査の表の最後の行を、設定のファイルと控え（親も見る）と、一時ファイルの決まった名前（通常のファイルでないものが今あるときだけ止まり、親は元のパスの行で決まる）に分けた。除かれたの止まりを引き取って控えに載せるパスにも掛け、判定は書き出す前の作業ツリーで行う。入れ子の作業ツリーの中のパスは止まる行を足した
  - R-new21（APPROVE・NICE-TO-HAVE 5。I-new-catalog-review21-nice に起票）
- これまでのレビュー: Claude Code の R-new-agent-catalog-plan-review・R-new2・R-new3・R-new8・R-new9・R-new16・R-new17・R-new18・R-new20（NEEDS WORK。各ファイルの末尾の「## 対応」が取り込みの中身）と R-new4・R-new6・R-new10・R-new12・R-new14・R-new19・R-new21（APPROVE）。Codex の R-new5・R-new7・R-new11・R-new13・R-new15（各ファイルの末尾の「## 対応」）。これらで閉じた指摘と、起票済みの項目（I-new-catalog-review4・6・10・12・14・18・20・21-nice と、review19-nice の 3〜6 と、I-new-catalog-snapshot）は蒸し返さない。同じ指摘を BLOCKER として出すのは、閉じ方が誤っていて実装か検証が進まないときだけ
- 材料: 設計の正本 outputs/plans/P-0001-extract-issueflow.md（構成・記録の持ち方・番号・検査・token・users と grant・MCP・この後の段・論点・判断ログ）・outputs/plans/P-0002-issuehub-cutover.md（とくに「変えるもの（PR 7）」の表）・P-0003・P-0004（写し）・outputs/issues/I-0002-ai-native-hub.md・HANDOVER.md・CLAUDE.md・core/table.go の fenceMarks・migrations/0002_writes.sql。実物: ai_edu の origin/develop 243759e436bc24d33ae9e8c77b81473a525732f9（git -C /home/sdt_op/ai_edu ls-tree と show で読む）・issuehub の origin/main 21516d5fccb4113a98a05eb34e5ec02c1730f7a1（git -C /home/sdt_op/issuehub-agent-catalog ls-tree と show で読む）
- 人の意図（2026-12-18）: 道具をプロジェクト横断で管理し、育て、評価して取り入れる。UI はカード型でドラッグしてプロジェクトに入れる。配布はプラグインのマーケットプレイスの形が候補。主体 ID（誰が作り・直し・入れたか）も同じ Plan に入れる
- 人の決定: 論点 1〜7 は人が推奨のとおり決めた（2026-12-18・D68。1 = a・2 = b・3〜7 = a）。D78 = 検証の手順の指摘は切らない。D79 = a（5 回目の B1〜B3 を直して 6 回目に出す）。D81 = b（6 回目の前に R-new19 の NICE-TO-HAVE 1・2・7 を本文で直す）。決定そのものは指摘しない。決定で書いた本文が閉じているか・食い違わないかは見る。Claude Code のプラグインの仕様は確かめておらず、検証 0 の後・PR 3 の前に検証 1・2・4 の形を決めて計画レビューを取り直す作りになっている
- とくに見てほしいこと: 1. R-new15 の B1〜B3 が閉じたか 2. 直しで足した節（表を当てる前のパスの検査と当てる順・書き出しが書く範囲・一時ファイルの決まった名前と掃除・除かれたの判定・take-over の未 commit の変更と戻し方・ファイルであるべき名前・人が読んだ版を照らす操作・今の現物を道具に引き当てる決まり・道具の本文にできない中身）が、本文のほかの決まり（書き出しの 3 つの組の表・設定への登録・照合・状態の表・人の門・yes・取り込みの結果）と食い違わないか、1 つに決まらない組が無いか 3. 道具の一生（入れる・改訂を上げる・範囲や状態を変える・構成から外す・もう一度入れる）× 入れ先の状態（控えあり・控えなし・人が手で変えた・途中で落ちた）で書き出しと kits propose の結果が 1 つに決まるか、検証 0〜4 の各手順を前置きの決まりと採否のどの選び方でも順に流せるか（コマンドの引数・確認の要るフラグ・前の手順の結果が次の入力か）、前提が上の実物と合うか 4. P-0001 の決定（DB だけが正本・番号はサーバ・検査はサーバの中・forge に書かない・AI を内包しない）との食い違い
- 保存先: /home/sdt_op/issuehub-agent-catalog/outputs/reviews/R-new22-agent-catalog-plan-review.md（このファイル。ヘッダの作成日時を今の JST に書き換え、判定の表を埋め、その後ろに outputs/reviews/_template.md の残りの節（指摘事項・妥当性レビュー・過去事例からの教訓・検証・フォローアップ）を足す。系譜とヘッダのほかの欄と依頼の節は変えない。仮の名前のまま、番号は振らない）
- 書いてよいのは保存先のこのファイルだけ。ほかのファイルを変更・作成・削除しない。git の commit・push をしない。pnpm issueflow sync・assign を流さない。ネットワークに出ない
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
| 最終判定 | NEEDS WORK | 書き出し中断後の復旧と、復元前に読んだ版の扱いを決めてから再レビューする |
| Plan 判定 | NEEDS WORK | パス入れ替えの再実行と、DB の世代をまたぐ採否・固定の照合に BLOCKER がある |
| 実装判定 | N/A | 計画レビュー |
| 記録整理 | OK | 対象版・系譜・起票・判断ログ・進捗表を照合した |

## 指摘事項

行番号は対象版 `c557ac839b6c21ac60bf8430f7c344a054734459` のもの。

| 重大度 | Plan 内位置 | 指摘 | 推奨修正 |
|---|---|---|---|
| [BLOCKER] B1 | [P-new-agent-catalog 270〜284 行](../plans/P-new-agent-catalog.md#L270)・[PR 3 の自動テスト](../plans/P-new-agent-catalog.md#L398) | 控えの `agents/openai.yaml` を `agents/openai.yaml/details.yaml` に置き換える書き出しで、旧ファイルの削除と新ファイルの書き込みが済んだ後、控えを更新する前に落ちると、旧パスは控えではファイル、作業ツリーではディレクトリになる。同じコマンドで流し直しても、273 行の「控えのパスが今ディレクトリ」で止まる。新ファイル自体は行 7 の引き取りに当たるが、そこまで進まない。親ディレクトリを作った直後に落ちても旧パスで止まり、284 行の `--take-over` なしの再実行が成立しない。 | 中断した書き出しと手作業による種類変更を区別して、再開するか、ユーザーの変更を保ったまま戻す手順を定める。PR 3 で親ディレクトリ作成直後と新ファイルの書き込み直後の中断を加え、再実行または復旧後の控えまで検証する。 |
| [BLOCKER] B2 | [人が読んだ版を照らす操作](../plans/P-new-agent-catalog.md#L344)・[P-0001 の世代](../plans/P-0001-extract-issueflow.md#記録の持ち方)・[P-0004 の復元の試験](../plans/P-0004-issuehub-deploy-backup.md#実装計画) | 表が必須にする入力は候補の版番号または道具の改訂番号で、CLI の読み書きにも世代の受け渡しが無い。候補の版 1 でバックアップを取り、版 2 の文書 A を人が読んだ後にそのバックアップを戻す。復元後に同じ候補を別の文書 B に直すと、再び版 2 になる。規定どおり `tools accept <ID> --version 2 --as <自分>` を送ると番号が一致し、人が読んでいない B を採れてしまう。道具の改訂番号も復元後に再び同じ番号に到達するため、状態・範囲・削除や、読んで選んだ改訂への固定にも同じ穴がある。 | 読んだ本文・番号と一緒に世代を返し、版を照らす書き込みには同じ世代を必須にする。CLI・API・ブラウザと検証 1〜4 で受け渡しを揃え、サーバの書き込みで P-0001 の `generation_mismatch` を通す。復元後に同じ ID と番号で本文が異なるケースを試験に加える。 |

## 妥当性レビュー

- **R-new15 B1**。中断が無い場合のパス入れ替えは閉じた。通常ファイルから子のパスを作る場合は行 3 の削除を先に行い、逆向きではディレクトリの下が管理済みで消せる場合だけ通る。大文字小文字だけの変更は二度の書き出しに分ける。中断後の再実行に上の B1 が残る。 [パスの検査](../plans/P-new-agent-catalog.md#L263)
- **R-new15 B2**。同じ世代での候補の版の受け渡しは閉じた。検証 2 の「採る」は候補を更新してから読み直し、「断る」は読んだ版を渡し、「入れない」は候補を操作しない。検証 3 は候補を開いた画面の版と、最新改訂を示す構成の画面の番号をそれぞれ渡す。検証 4 は採った操作が返す改訂を固定する。復元後の照合に上の B2 が残る。 [操作の表](../plans/P-new-agent-catalog.md#L344)・[検証 2〜4](../plans/P-new-agent-catalog.md#L436)
- **R-new15 B3**。閉じた。旧鍵を失ったフック登録でも、新しい鍵に含まれるパスが控えの一つの道具に当たれば、旧鍵の削除と新鍵の追加を一つの候補にする。採って固定を上げた後の書き出しは旧鍵が行 6、新鍵が行 7 になる。該当する道具が無いか複数なら未管理の登録として残す。対象に止まる道具が一つでもあれば送信全体を止め、道具を絞れば対象外の止まりは効かない。 [引き当てと送信](../plans/P-new-agent-catalog.md#L189)・[3 つの組の表](../plans/P-new-agent-catalog.md#L241)
- 控えの無い入れ先では追加・引き取り・残すが行 7〜9 に分かれる。控えがあれば、改訂を上げた際の追加・上書き・削除と、外した後の再追加を同じ表で扱う。手直しのある管理ファイルは候補として送り、採って固定した中身と一致すれば引き取る。手で全て消した道具は候補化せず一覧に出す。登録には `--take-over` が効かず、フックまたは `lib` を含む構成の書き出しには `--yes` が要る。採用・廃止への出入りと範囲の変更は人の門で検査し、廃止後も既に入れた道具は外すまで書き出せる。 [状態の表](../plans/P-new-agent-catalog.md#L128)・[人の門](../plans/P-new-agent-catalog.md#L157)・[書き出し](../plans/P-new-agent-catalog.md#L228)
- D81 で取り込んだ変更を照合した。書き出す設定と控えの親の検査、決まった名前の一時ファイルの掃除、除外の事前判定は、それぞれ通常ファイルの表に先立つ。設定に重なる道具のパスはサーバで 422 にし、適用対象が入れ子の作業ツリー内なら書き出し前に止まる。除外されたパスの上書き・削除・引き取りにも同じ停止条件が掛かる。 [サーバの検査](../plans/P-new-agent-catalog.md#L139)・[書き出し前の検査](../plans/P-new-agent-catalog.md#L263)
- 検証 0 は手製のプラグインで調べた後、PR 3 の前に検証 1・2・4 の出力と比較相手を確定し、計画レビューを取り直す。検証 1 は固定した commit を比較元にし、検証 2 は clean な作業ツリーで `--candidates --take-over --yes` を渡す。依存で止まる道具は外し、候補を断ってもファイルの差は表で処理できる。登録に差がある場合は採るか外す。検証 3 は共通化と採用の後、wanonwan の既存行を外し、必要な値を揃えてからドラッグする。検証 4 は PR 7 後の commit に対し、最新へ固定、取り込み直し、採否、固定の更新の順で進める。 [実装計画](../plans/P-new-agent-catalog.md#L380)・[検証 0〜4](../plans/P-new-agent-catalog.md#L408)
- 道具と構成を DB の記録にし、番号はサーバが振り、変更はサーバ側で検査する。clone は取り込みの入力、控えは書き出しと手直しの照合に使う。forge への commit・push は各プロジェクトの手順が受け持ち、issuehub にエージェントの実行機能は入らない。I-0002 が求めた最初の段に、カードのドラッグ・主体の履歴・取れる評価指標が対応している。 [P-0001](../plans/P-0001-extract-issueflow.md#構成)・[I-0002](../issues/I-0002-ai-native-hub.md)・[残りの段](../issues/I-new-ai-hub-later-stages.md)

## 過去事例からの教訓

- P-0001 は同じ番号が復元後に現れることを前提に、読んだ版と世代を一緒に照合する。P-0004 の復元試験も以前の世代の操作を 409 にする。候補を読む口から採る口まで同じ条件を通せば、B2 を防げる。 [P-0001 の書き込み](../plans/P-0001-extract-issueflow.md#書き込み)・[P-0004 の実装計画](../plans/P-0004-issuehub-deploy-backup.md#実装計画)
- P-0002 では道具の置き場と `AGENTS.md` を切り替え時に変える。対象 Plan はそれらを切り替え前は試用に置き、検証 4 を PR 7 の後に置いている。P-0001 の判断ログで廃止した P-0435 の採番変更との重複も無い。道具と構成の ID は既存のサーバ採番に種類を足す。 [P-0002](../plans/P-0002-issuehub-cutover.md#ai_edu-の切り替え)・[P-0001 の判断ログ](../plans/P-0001-extract-issueflow.md#判断ログ)

## 検証

- [x] HEAD とブランチを確認し、指定コミットの Plan と起票 11 件を読んだ。作業ツリーには本レビューへの生成系譜行が既にあり、参照行番号にはコミット済みの版を使った。
- [x] `26fa7dc8` からの変更、R-new15〜R-new21 の指摘・対応、判断ログを照合した。`4d9edbad` から指定版までの変更は R-new21 と起票、Plan の系譜・判断ログ・進捗表だった。
- [x] ai_edu `243759e4` と issuehub `21516d5f` の git オブジェクトをローカルで照合した。共通の単位で内容差のあるものは期待 A の 5 件、issuehub にだけある単位は 0 件。ai_edu 側だけにフック 14、lib 11、コマンド 10、ルール 5 があり、ai_edu のフック登録 15 項目は各 1 ファイルに該当した。固定した issuehub 側に `settings.json` と `.mcp.json` は無い。
- [x] P-0001〜P-0004・I-0002・HANDOVER・`fenceMarks`・既存 migration と API の版の扱いを参照した。書き出し中断と復元のケースは手順と入力条件を追って確認した。
- [ ] 検証 0 の実機結果、wanonwan の固定 commit、切り替え後の `$AI7`、実装後の検証 1〜4 の実行結果は今回未確認。

## フォローアップ

- [ ] B1 の中断後の再実行・復旧を PR 3 の手順と自動テストに反映する。
- [ ] B2 の世代の受け渡しを操作の表、PR 1・2・4 の試験、検証 1〜4 に反映し、修正後の版で計画レビューを取り直す。

NEEDS WORK
