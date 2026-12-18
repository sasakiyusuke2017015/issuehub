# Review: 道具の棚（P-new-agent-catalog）の計画レビュー（Codex）

| 項目 | 値 |
|---|---|
| レビュー ID | agent-catalog-codex-plan-01-bd97503c |
| 作成日時 | 2026-12-18 16:46 JST |
| レビュアー | Codex |
| ブランチ | `docs/agent-catalog` |
| 対象版 | bd97503ce61c2495417e3e757e76cc9772f0cd27 |
| 関連 PR | TBD |
| レビュー種別 | 計画 |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-new-agent-catalog | |

## 依頼

```text
計画レビューをしてください（Codex の計画レビュー。Plan は Claude Code が書き、Claude Code の計画レビューは 4 回目で APPROVE。Claude Code の APPROVE の対象版 1c3b2e8d36e55545003b216827e3ad214cdf9eb7 から bd97503ce61c2495417e3e757e76cc9772f0cd27 までの差は論点の決定の記入と判断ログの 1 行だけ。マージ前の最後の APPROVE は書いた製品と別の製品が出すので、このレビューがそれに当たる）。

- 作業ディレクトリ: /home/sdt_op/issuehub-agent-catalog（git worktree・ブランチ docs/agent-catalog）。/home/sdt_op/issuehub（本体）と /home/sdt_op/ai_edu は読むだけ
- 手順と観点は /home/sdt_op/issuehub-agent-catalog/.claude/commands/issue-plan-review.md と .claude/rules/plan-review-workflow.md に従う
- 対象: outputs/plans/P-new-agent-catalog.md（AI エージェントの道具（エージェント・コマンド・スキル・ルール・フック・MCP の設定・Codex のスキル）を ai_edu・issuehub・wanonwan をまたいで issuehub の記録として持ち、育て、評価して、プロジェクトの構成へ書き出す仕組み）と、起票 outputs/issues/I-new-ai-hub-later-stages.md・outputs/issues/I-new-catalog-snapshot.md・outputs/issues/I-new-catalog-review4-nice.md
- 対象版: bd97503ce61c2495417e3e757e76cc9772f0cd27（読む前に git -C /home/sdt_op/issuehub-agent-catalog rev-parse HEAD がこの値であることを確かめる。違えば読まずにその旨だけを返す）
- これまでのレビュー: outputs/reviews/R-new-agent-catalog-plan-review.md・R-new2・R-new3（Claude Code・NEEDS WORK。各ファイルの末尾の「## 対応」が取り込みの中身）と R-new4（Claude Code・APPROVE。NICE-TO-HAVE 8 件は I-new-catalog-review4-nice に起票済み）。Plan の判断ログにも各回の取り込みがある。これらで閉じた指摘と、起票済みの 8 件は蒸し返さない。同じ指摘を BLOCKER として出すのは、閉じ方が誤っていて実装か検証が進まないときだけ
- 材料: 棚卸しの結果 /home/sdt_op/commander-notes/agent-assets-inventory.md・設計の正本 outputs/plans/P-0001-extract-issueflow.md（構成・記録の持ち方・番号・検査・token・users・MCP・この後の段・論点・判断ログ）・outputs/plans/P-0002-issuehub-cutover.md（とくに「変えるもの（PR 7）」の表）・P-0003・P-0004・outputs/issues/I-0002-ai-native-hub.md・HANDOVER.md・CLAUDE.md・core/table.go の fenceMarks・ai_edu の origin/develop（243759e436bc24d33ae9e8c77b81473a525732f9）の .claude/settings.json
- 人の意図（2026-12-18）: 道具をプロジェクト横断で管理し、育て、評価して取り入れる。UI はカード型でドラッグしてプロジェクトに入れる。配布はプラグインのマーケットプレイスの形が候補。主体 ID（誰が作り・直し・入れたか）も同じ Plan に入れる
- 論点 1〜7 は人が推奨のとおり決めた（2026-12-18・D68）。決定そのものは指摘しない。決定で書いた本文が閉じているか・食い違わないかは見る。Claude Code のプラグインの仕様は確かめておらず、検証 0 の後に論点 2 を決める作りになっている
- とくに見てほしいこと: 1. 人の門（採用・廃止・共通の変更を人の主体だけに絞る判定。作成と削除・管理のコマンドの --as・token は人の主体にならない）に抜け道が無いか 2. 改訂の候補（差分を固定した改訂に当てて作る・3 方向で最新に合わせる・proposal_conflict と proposal-rebase・proposal_changed）と取り込み・書き出し（--take-over・控え・設定への登録の JSON の項目）が閉じているか 3. P-0001 の決定（DB だけが正本・番号はサーバ・検査はサーバの中・forge に書かない・AI を内包しない）との食い違い 4. 検証 0〜4 の期待が 1 つに決まるか 5. PR の分け方と順序（P-0001 の PR 5・P-0002 の PR 7・fix/ledger-op-and-cli-5xx との前後）
- 保存先: /home/sdt_op/issuehub-agent-catalog/outputs/reviews/R-new5-agent-catalog-plan-review.md（このファイル。ヘッダの作成日時を今の JST に書き換え、この依頼の節の後ろに outputs/reviews/_template.md の残りの節（判定・指摘事項・妥当性レビュー・過去事例からの教訓・検証・フォローアップ）を足す。系譜とヘッダのほかの欄と依頼の節は変えない。仮の名前のまま、番号は振らない）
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
| 最終判定 | NEEDS WORK | 人の門、改訂の基準、配布と検証、写しからの復元を計画で詰める |
| Plan 判定 | NEEDS WORK | BLOCKER 6 件 |
| 実装判定 | N/A | 計画レビュー |
| 記録整理 | FOLLOW-UP | リスク表の状態表記を本文に揃える |

## 指摘事項

| 重大度 | ファイル / 領域 | 指摘 | 推奨修正 |
|---|---|---|---|
| [BLOCKER] B1 | [Plan 132–146 行](../plans/P-new-agent-catalog.md#L132) の人の門 | `範囲` の門は `共通` の作成と `共通` への変更、限定先の名前の変更を列挙している。`共通` から限定へ変える判定が明示されず、削除の判定も `採用`・`廃止` だけなので、構成から参照されていない共通の `候補`・`試用` の削除が門に入らない。共通の範囲を保つという要件を前後比較の条件が満たしていない。 | 前後どちらかが `共通` の範囲変更と共通の道具の削除を門に含める。共通の `候補`・`試用` の本文編集を許す規則と区別し、素の token と代理 token の両方で 403 かつ変更が残らないことを PR 1 で確かめる。 |
| [BLOCKER] B2 | [Plan 121–144、219–230、260–275 行](../plans/P-new-agent-catalog.md#L119) の人の操作と PR 順序、[P-0001 の権限付与](../plans/P-0001-extract-issueflow.md#L559) | PR 1 の `tokens create --for` と管理コマンドの `--as` は実在する `grant` が前提。権限の表は現在あるが、`users grant` と forge の名前解決を使える時点は本 Plan の PR 1 の前提に入っておらず、P-0001 ではログインの設計と PR 5 の試験に現れる。また PR 1 は人による保護対象の作成・削除が通ることを試験するとしているが、管理コマンドの一覧に作成・削除がなく、ブラウザの人の入口は本 Plan の PR 4 から。PR 1 単体の試験と PR 4 より前の人の操作を記載の入口では再現できない。 | `grant/revoke` と ID 解決を提供する PR を先行条件に置くか、CLI に要る部分を PR 1 に含める。保護対象の作成・削除を行う人の入口を決め、その入口が利用可能になる PR に成功試験を置く。PR 1 の token 拒否試験は残す。 |
| [BLOCKER] B3 | [Plan 154–162、181 行](../plans/P-new-agent-catalog.md#L150) の `kits propose` | 書き出した時点の控えは構成の世代・版と道具の固定改訂を持つが、候補作成は単に「構成の値」で基準を再現するとしている。書き出し後に `kit-value` で値だけが変わり、別の行をローカルで直した場合、現在の値で比較すると、手直ししていない旧値の行まで差分に入り、候補を採ったとき変数が固定値になる。基準を誤った差分は 3 方向の合わせでも直らない。 | `kits propose` が控えの世代・版・固定改訂から書き出し時の値と中身を復元して差分を取ること、基準が取得できない場合は候補を作らず止まることを決める。書き出し後の値変更と別の行の手直しを組み合わせ、変数が候補に残る試験を PR 3 に置く。固定した Git commit と照合する `tools import --kit` の基準と区別して書く。 |
| [BLOCKER] B4 | [Plan 187–201、260、283–300、326–331 行](../plans/P-new-agent-catalog.md#L187) の検証 0 後の配布形式、[P-0002 の Codex スキル](../plans/P-0002-issuehub-cutover.md#L46) | 検証 0 が終わるまで a とする一方、検証 1 は PR 3 の後で、b を継続するときの書き直し先に検証 1 がない。そのままではプラグインを生成する PR 3 に対し、検証 1 は元のパスと同じファイルだけを期待する。また検証 0 は Codex が `.agents/skills` を読めるところで終わるが、スキルは `.claude/commands/` の正本を参照する。スキルを発見できても、配布後に参照先を読めない構成を合格にできる。 | 検証 0 の後、PR 3 の着手前に、検証 1・2・4 がそれぞれ使う形式と比較対象を確定し、a の照合を残すならその実行方法を明示する。b の判定に、クリーンな作業ツリーで Codex がスキルからコマンドの正本まで参照できる確認を含め、結果に合わせて計画レビューを取り直す。 |
| [BLOCKER] B5 | [Plan 298–324 行](../plans/P-new-agent-catalog.md#L298) の検証 2・3 の前提と期待 | 検証 2 は依存が欠けた道具を外した後に `code-reviewer` を起動するが、現在の定義は issuehub にない `scripts/test-history-audit.mjs` を参照している。これを手順どおり依存に数えると `code-reviewer` 自体が除外対象になる。検証 3 は `kits propose` の前に `refactor-cleaner` の手直しを作る操作がなく、検証 2 で指定された変更は `coding-style` だけなので、採る対象の候補を作れない。検証 3 の構成数を 2 → 3 とする修正は、この候補生成とは両立する。 | 検証 2 の起動対象は依存整理後に残る道具を固定するか、起動対象の依存を先に満たす。検証 3 では固定改訂から書き出した `refactor-cleaner` の本文を 1 行変え、元の改訂と候補 ID を確認したうえで、その候補をブラウザから採る。 |
| [BLOCKER] B6 | [Plan 102、254–256 行](../plans/P-new-agent-catalog.md#L254) の構成の固定改訂と [P-0004 の写し](../plans/P-0004-issuehub-deploy-backup.md#L34) | P-0004 の写しは最新と依頼中の Review が参照する過去の改訂を持つ。構成が固定する道具の過去の改訂は対象外。`K` と最新の `T` が文字列として戻っても、最新より古い改訂を固定した構成は参照先を失い、書き出せない。候補・報告・主体の列の保存を扱う I-new-catalog-snapshot には、この参照が含まれていない。 | 写しで構成を使えるという前提を維持するなら、構成から参照する道具の改訂を写しに含める変更を P-0004 との依存として置き、古い改訂の構成を復元して同じ中身を出せることを確かめる。それまで日次バックアップから復元する範囲を明記する方法でも、運用上の期待を確定できる。 |
| [NICE-TO-HAVE] N1 | [Plan 252–254、341 行](../plans/P-new-agent-catalog.md#L341) の PR 7 前の状態 | 本文と検証 1 は該当する道具を `試用` に揃える。リスク表では issuehub だけ `試用`、ほかは `候補` と書かれている。PR 7 前は `採用` しないという順序は両方で一致する。 | リスク表も検証 1 の `試用` に揃える。 |

## 妥当性レビュー

- 横断管理、カードから構成への追加、改訂の固定、指標、主体 ID は依頼の範囲を満たす。Library の次の段は I-new-ai-hub-later-stages に引き継がれている。
- DB を正本とし、T・K の番号をサーバで振り、書き込みはサーバで検査する。ローカルの控えは配布状態を記録し、書き出しは Git の commit・push を伴わない。forge への参照はユーザー ID の照会で、AI の実行は利用側が担う。写しから固定改訂を戻すときの整合は B6。
- 固定改訂からの 3 方向の合わせ、競合時の `proposal_conflict` と `proposal-rebase`、読んだ候補の版を照合する `proposal_changed` は役割が揃っている。B3 は 3 方向の合わせに渡す前の差分の問題。候補の版を進める既存の起票項目はそのまま取り込める。
- `--take-over` の作業ツリー条件、控えの所有単位、登録の JSON 項目の引き取りと手直し検出の基本は定義されている。指定の ai_edu の設定には `command: node` と配列の `args` があり、`onFailure` と `statusMessage` を持つ項目もある。項目全体を保つ設計に合う。
- `fix/ledger-op-and-cli-5xx` が main に入った後に PR 1、P-0001 の PR 5 の後にカードの PR 4、P-0002 の PR 7 の後に ai_edu の検証 4、という前後は妥当。P-0003 の全文検索を使う指標も別に待てる。PR 1 より前に使える権限管理の範囲は B2 で明示が要る。
- 前回の APPROVE 対象版からの差は、D68 の決定と理由、論点 2 の見直しを反映する本文、判断ログ 1 行。R-new〜R-new4 の対応を照合した。I-new-catalog-review4-nice の 8 件は各 PR 前の申し送りとして扱い、今回の指摘に重ねていない。

## 過去事例からの教訓

- P-0001 の「書き込み」では、読んだ版を世代と組で照合し、同じ ID のプロジェクトが作り直された場合も取り違えない。この考え方を、控えから候補の比較元を読み直す場面にも適用できる。 [P-0001 の記録と世代](../plans/P-0001-extract-issueflow.md#L413)
- P-0004 が依頼中の Review の対象改訂を写しに含めるのは、復元した後も固定参照を解決するため。構成の固定改訂も、復元後の書き出しに必要な参照として扱う。 [P-0004 の取り込みと書き出し](../plans/P-0004-issuehub-deploy-backup.md#L34)

## 検証

- [x] HEAD が依頼の `bd97503ce61c2495417e3e757e76cc9772f0cd27` と一致することを、対象を読む前に確認した。
- [x] 対象 Plan と起票 3 件、過去レビュー 4 件の対応、旧版との差分、P-0001〜P-0004、I-0002、HANDOVER、棚卸し、`fenceMarks`、指定 SHA の ai_edu の設定と Codex スキルをローカルで照合した。現行の Plan 一覧に今回と重なる撤回 Plan は見当たらなかった。
- [x] レビューの確認は文書とローカルの Git オブジェクトの読み取りで行った。Claude Code のプラグインの動作は Plan の検証 0 に残る。

## フォローアップ

- [ ] B1〜B6 を Plan の規則、PR の前提、検証手順へ反映し、判断ログに残して計画レビューを取り直す。
- [ ] N1 を本文と揃えるか、先送りする場合は取り込む担当が記録する。

NEEDS WORK

## 対応

取り込む側（Plan の作成者・Claude Code）が書く。人の決定（論点 1〜7・D68）を変えずに、すべて Plan の本文で直す（次の commit）。

| 指摘 | 対応 |
|---|---|
| B1 範囲の門 | 前後のどちらかが `共通` の範囲の変更（`共通` から限定へを含む）と、`共通` の道具の削除（状態によらない）を門に入れる。`共通` の `候補`・`試用` の本文の編集は門の外のまま。PR 1 で素の token と代理の token の両方から 403 で何も残らないことを確かめる |
| B2 grant と人の入口 | `users grant|revoke`（P-0001 のログインの節が決めた形。forge の API で名前を ID に引く）が PR 1 を切る時点の main に無ければ PR 1 で作る。管理のコマンドに門に当たる作成と削除（`tools new|delete ... --as`）を足し、PR 1 は管理のコマンドの成功の試験を持ち、ブラウザの成功の試験は PR 4 に置く |
| B3 kits propose の比較元 | 控えの構成の世代・版・道具の固定改訂から、書き出した時点の値と中身を作り直して差分を取る。作り直せなければ候補を作らずに止まる。`tools import --kit`（固定した git の commit と、今の構成の固定改訂と値で比べる）とは分けて書き、書き出しの後の値の変更と別の行の手直しを組み合わせた試験を PR 3 に置く |
| B4 検証 0 の後の形と Codex の参照 | 検証 0 の後・PR 3 の着手前に、検証 1・2・4 の形式と比較の対象を決めて判断ログに書き、計画レビューを取り直す（検証 1 の a の照合を残すなら `--format files` で流す）。検証 0 に、clean な作業ツリーで Codex がスキルから `.claude/commands/` の正本まで読めることを足す |
| B5 検証 2・3 の前提 | 検証 2 で起動する道具を、依存の整理で残った道具から決めて判断ログに書く（`code-reviewer` は固定しない）。検証 3 の前置きで、wanonwan 以外の構成から書き出した `refactor-cleaner` の本文を 1 行変えて `kits propose` で候補を作り、元の改訂と候補の ID を控える |
| B6 写しと固定改訂 | 写しから戻した構成は、最新でない改訂を固定していると書き出せない（日次のバックアップからは戻る）と本文とリスク表に書き、構成が固定する改訂を写しに含める変更を I-new-catalog-snapshot に足して P-0004 との依存にする |
| N1 リスク表の状態 | リスク表を本文と検証 1 の `試用` に揃える |
