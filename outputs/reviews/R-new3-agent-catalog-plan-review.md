# Review: 道具の棚（P-new-agent-catalog）の計画レビュー 3 回目

| 項目 | 値 |
|---|---|
| レビュー ID | agent-catalog-claude-plan-03-ce4bbefb |
| 作成日時 | 2026-12-18 16:13 JST |
| レビュアー | Claude Code（general-purpose） |
| ブランチ | `docs/agent-catalog` |
| 対象版 | ce4bbefb9ff395ef125566843e89237906883ead |
| 関連 PR | TBD |
| レビュー種別 | 計画 |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-new-agent-catalog | |

## 依頼

```text
計画レビューをしてください（Claude Code の計画レビュー 3 回目。あなたは Plan を書いた本人とは別のレビュアーとして読む）。

- 作業ディレクトリ: /home/sdt_op/issuehub-agent-catalog（git worktree・ブランチ docs/agent-catalog）。このディレクトリの外には書き込まない。/home/sdt_op/issuehub（本体）と /home/sdt_op/ai_edu は読むだけ
- 手順と観点は /home/sdt_op/issuehub-agent-catalog/.claude/commands/issue-plan-review.md と .claude/rules/plan-review-workflow.md に従う
- 対象: outputs/plans/P-new-agent-catalog.md（AI エージェントの道具をプロジェクト横断で持ち・育て・評価して入れる仕組み）と、起票 outputs/issues/I-new-ai-hub-later-stages.md・outputs/issues/I-new-catalog-snapshot.md
- 対象版: ce4bbefb9ff395ef125566843e89237906883ead
- 前回のレビュー: outputs/reviews/R-new2-agent-catalog-plan-review.md（Claude Code・NEEDS WORK・対象版 0e080d22376eb45f3ddb8ef869c15b3bfb414c82）。その BLOCKER 6 件と NICE-TO-HAVE 9 件への対応を確かめる。取り込む側の対応は同じファイルの末尾の「## 対応」と Plan の判断ログの 2026-12-18 の 4 行目。前回からの差分は git -C /home/sdt_op/issuehub-agent-catalog diff 0e080d22376eb45f3ddb8ef869c15b3bfb414c82 ce4bbefb9ff395ef125566843e89237906883ead -- outputs で読める。1 回目の Review は outputs/reviews/R-new-agent-catalog-plan-review.md
- 材料: 棚卸しの結果 /home/sdt_op/commander-notes/agent-assets-inventory.md・設計の正本 outputs/plans/P-0001-extract-issueflow.md・P-0002（とくに「変えるもの（PR 7）」の表）・P-0003・P-0004・outputs/issues/I-0002-ai-native-hub.md・HANDOVER.md・CLAUDE.md・core/table.go の fenceMarks・ai_edu の origin/develop（243759e436bc24d33ae9e8c77b81473a525732f9）の .claude/settings.json
- 人の意図（2026-12-18）: 道具をプロジェクト横断（ai_edu・issuehub・wanonwan）で管理・育てる・評価して取り入れる。UI はカード型でドラッグしてプロジェクトに入れる。配布はプラグインのマーケットプレイスの形が候補。主体 ID（誰が作り・直し・入れたか）も同じ Plan に入れる
- 論点 1〜7 は人が未決で、Plan は推奨で仮置きしている（人の指示で仮置き可）。仮置きそのものは指摘しないが、推奨で書いた本文が閉じているか・食い違わないかは見る
- とくに見てほしいこと: 1. 前回の BLOCKER 6 件が閉じたか 2. 直しで足した規則（人の門の作成と削除・管理のコマンドの --as・範囲・--take-over・改訂の候補の作り方と proposal-update と proposal_stale・登録の JSON の形と取り込み）が新しく食い違いや抜け道を作っていないか 3. P-0001 の決定との食い違い 4. 検証の期待が 1 つに決まるか。前回までに閉じた所を蒸し返さず、BLOCKER は実装や検証が進められなくなるものに絞る
- 保存先: outputs/reviews/R-new3-agent-catalog-plan-review.md（新しく作る。outputs/reviews/_template.md の形。ヘッダ: レビュアー「Claude Code（general-purpose）」・ブランチ docs/agent-catalog・対象版は上の 40 桁・レビュー種別 計画・作成日時は今の JST。## 系譜 に | 対象 | P-new-agent-catalog | |。## 依頼 にはこの依頼文の全文を ```text のフェンスで入れる。仮の名前のまま、番号は振らない）
- 書いてよいのは保存先の Review ファイルだけ。ほかのファイルを変更・作成・削除しない。git の commit・push をしない。pnpm issueflow sync / assign を流さない（check --draft は流してよい。Review を足した後は sync 前なので生成物の差で赤くなりうる。それは指摘にしない）
- 終わったら保存先に判定があることを確かめ、返答には verdict と指摘の一覧（ラベル付き・1 行ずつ）を書く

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
| 最終判定 | NEEDS WORK | 前回の BLOCKER 6 件はすべて閉じた。直しで足した `proposal_stale` の規則が、状態の変更でも改訂が進むことと重なって遅れた構成からの候補を採れなくし、検証 3 がそのまま通らない。検証 3 の前置きは検証 1 の結果とも食い違う。どちらも本文の直しで閉じられる |
| Plan 判定 | NEEDS WORK | BLOCKER 2 件（古い候補の判定・検証 3 の前置き） |
| 実装判定 | N/A | 本 Review では実装は見ない |
| 記録整理 | OK | `pnpm issueflow check --draft` は緑（Review を足す前）。起票 2 件は書式・系譜とも問題ない |

## 前回の BLOCKER の閉じ方

| 前回 | 閉じたか | 根拠 |
|---|---|---|
| B1 人の門の作成・削除と人の token | 閉じた | 作成を「前が無い」、削除を「後が無い」として同じ判定に通す。token は人の主体にならず、門の操作はブラウザとコンテナの中の `--as` だけ。PR 1 の自動テストに口ごと・作成と削除・`--as` の `grant` がある |
| B2 `範囲` の効き目 | 閉じた | `採用` のときだけ範囲の内の構成に限る規則と、3 通りの 422。検証 2（`候補`・`試用` を入れる）と検証 3（`共通` にしてから入れる）がこの規則で両立する |
| B3 `試用` の 1 構成と版の遅れ | 閉じた | 1 構成の制限をやめ、遅れを最新の改訂との差にした（ただし下の BLOCKER 1 で、状態の変更も改訂を進める点が別の所に効く） |
| B4 既にファイルのある入れ先 | 閉じた | `--take-over`（未 commit で止まる）・外した道具の `git rm`・`kits status` が 0 件、で検証 2 の 1〜3 行目の期待が 1 つに決まる |
| B5 候補の作り方と変数の検査 | 閉じた | 固定した改訂に行の差分を当てる・使わない宣言は知らせるだけ・検査に落ちても作る・`proposal-update`・構成を渡さないときは既にあるパスで何もしない・wanonwan の構成に入れる道具を決めた |
| B6 登録の形 | 閉じた | 項目を JSON 1 行で持ち知らないキーを落とさない・JSON の値で比べる・組の末尾に足す・引き取り・取り込みが `command` か `args` で当てる。ai_edu の `settings.json`（`command: node`・`args` にパス・`onFailure`）と合う |

前回の NICE-TO-HAVE 9 件は、すべて本文で直されている（PR 7 の対象を置き場で決める・`--from issuehub`・`採用` の前への pin を 422・取り込んだ道具のパックは空・古い候補を 409・削除を 422 と検査の範囲・構成の値のリスク・`--yes`・名前を `tools` にそろえる）。

## 指摘事項

| 重大度 | Plan 内位置 | 指摘 | 推奨修正 |
|---|---|---|---|
| BLOCKER | `### 取り込みと育てる`（採る・`proposal_stale`）・`### 道具の持ち方`（導出）・検証 3 の前置きと 3 行目・検証 4 の前置き | 「候補の元の改訂が道具の今の最新の改訂でなければ 409（`proposal_stale`）」と、候補の元の改訂が**構成の固定した改訂**であること（`kits propose` は控えの改訂、`tools import --kit` は構成の改訂を元にする）が重なると、**遅れている構成からの候補は必ず 409** になり、作り直しても同じ構成からは同じ元の改訂になるので採れない。P-0001 の改訂は記録の書き込みごとに進むので、`状態`・`範囲`・`パック` だけの変更でも最新が進み、遅れが生じる。具体的に: 検証 3 の前置きは `refactor-cleaner` を `共通`・`採用` にして（改訂が進む）から `kits propose` を送るが、控えを持つのは検証 2 の issuehub の worktree だけで、その控えの改訂は `採用` にする前の改訂なので、3 行目の「改訂の候補を採る」は 409 になる（前置きの順を入れ替えても、`採用` にした時点で候補が古くなる）。検証 4 の前置きでも、検証 2 の 5 行目で `coding-style` の改訂が進んだ後の ai_edu の構成は遅れているので、取り込み直しで `coding-style` に候補が出ればそれは採れない。「育てる」（プロジェクトの手直しを棚に上げる）の流れが、遅れのあるプロジェクトでは閉じない | 古い候補の判定を 1 つに決め直す。例: (a) 元の改訂から最新への `## ファイル`・`## 変数`・`## 依存`・`## 登録` の差と、候補の差が同じ行に触れなければ最新に当てて採り、触れれば 409（`proposal_stale`）にする (b) ヘッダだけを変えた改訂は遅れと古い候補の判定に数えない (c) 候補の元を最新の改訂に当て直す `proposal-rebase` を足す。選んだ形で検証 3 の前置き（`採用` にする・候補を送る順）と 3 行目の期待、PR 2 の自動テスト（状態だけを変えた後の候補・遅れた構成からの候補）を書き直す |
| BLOCKER | 検証 3 の前置きと 1 行目・検証 1 の 5 行目 | 検証 3 の前置きは「wanonwan の構成にはまだ入れない」とし、1 行目は `refactor-cleaner` を wanonwan の構成へドラッグして「入れている構成の数が 1 増え」を期待する。ところが検証 1 の 5 行目で、wanonwan の構成には「ai_edu から取り込んだ道具のうち `$WW` に同じパスがあるもの」を入れており、`refactor-cleaner`（`.claude/agents/refactor-cleaner.md`。棚卸しで 3 つとも同じ）はそこに入っている。前置きのとおりにできず、1 行目の期待も決まらない。構成に既に入っている道具をもう一度 `kit-add` したときの扱い（409・何もしない・改訂を上げる）も Plan に無い | 検証 3 の道具を wanonwan の構成に入っていない `採用` の道具にするか、前置きに「`refactor-cleaner` を wanonwan の構成から `kit-remove` する」を足す。入っている道具の `kit-add` の扱いを「操作の口」に 1 行書き、PR 1 の自動テストに足す |
| NICE-TO-HAVE | `### 人の門`（採る）・`proposal-update` | 候補の文書は書ける主体なら誰でも `proposal-update` で直せ、採るのは人。人が候補を読んでから採るまでの間にエージェントが候補を書き換えると、人は読んでいない中身を採る。候補の文書のヘッダ（`範囲`・`パック`）を採るときに取り込むかも書かれていない（`状態` だけ「そのまま」）。人が採ると門の判定は通るので、候補の中で `範囲` を `共通` にした書き換えもそのまま入る | 採る操作に候補の版（`proposal-update` のたびに進む番号）を付け、違えば 409 にする。採るときに候補から取るのは `## ファイル`・`## 変数`・`## 依存`・`## 登録`（と `## 説明`）だけで、ヘッダは今の道具から取ると書く |
| NICE-TO-HAVE | `### 人の門`・`### 道具の持ち方`（状態の意味） | `廃止` の道具は書き出され続ける（入れてある行は残せる）が、本文の変更の門は `採用` だけにかかり、`kit-pin` の制限も `採用` だけ。エージェントが `廃止` の道具の本文（フックのスクリプトを含む）を直して構成をその改訂に上げ、書き出せる | `廃止` の道具の本文の変更を禁じる（または `採用` と同じく候補を採る操作だけにする）と書き、`廃止` の道具の `kit-pin` で今の改訂より新しい改訂へは上げられないとする |
| NICE-TO-HAVE | `### 人の門`・リスク表（人の門の抜け道） | 門の境界は「コンテナに入れる人」になったが、検証 1・2 は開発 PC の compose で動かし、同じ PC の Claude Code は `docker compose exec issuehub issuehub tools accept --as <自分>` を打てる。token を人の主体にしなかった理由（同じ端末のエージェントが受け継ぐ）と同じ形の弱さが、開発 PC ではコンテナの側に残る | リスク表に「開発 PC では、エージェントがコンテナに入れる。門が効くのは、エージェントがコンテナに入れない置き場（stg・prod のサーバ）だけ」と書き、開発 PC の `.claude/settings.json` の `permissions.ask` に `docker compose exec` で管理のコマンドを打つ形を入れるかを決める |
| NICE-TO-HAVE | `### 取り込みと育てる`・検証 2 の 1 行目・論点 7 | `## 依存` の `tool`・`file`・`script`・`env` を誰がいつ書くかが無い（取り込みは作らない）。書かなければ検証 2 の 1 行目の一覧は相対リンクの欠けだけになり、期待に挙げた「scripts・hooks・rules・コマンド」の欠け（本文に `node scripts/verify.mjs` のようにリンクでなく書いた参照）は出ず、論点 7 の「壊れた参照を解く」が検証で確かめられない | 検証 1 の 3 行目に「棚卸しの壊れた参照の表から各道具の `## 依存` を書く」を足すか、取り込みが本文から `scripts/…`・`.claude/…` のパスと `pnpm <名前>` を拾って `## 依存` の案を作ると書く |
| NICE-TO-HAVE | `### 書き出しと配布` | 控えにあって**改訂が上がった**道具のファイルに手直しがあるとき、書き出しが上書きするか止まるかが無い（止まると書いてあるのは、構成から外した道具のファイルだけ）。上書きすると、まだ `kits propose` していない手直しが消える | 「控えの SHA-256 と今のファイルが違えば、上げる書き出しも止まる（先に `kits propose`）」と書き、PR 3 の自動テストに足す |
| NICE-TO-HAVE | `### 取り込みと育てる`（構成を渡したとき）・検証 1 の 5 行目 | 構成を渡した取り込みで、`hook` と `mcp` の道具の `## 登録` を入れ先の `settings.json`・`.mcp.json` の項目と比べるか（登録だけが違うときに候補ができるか）が無い。棚卸しの「3 つとも同じ hooks 2 本」が候補になるかが決まらない（5 行目の数の和は、どちらでも成り立つ） | 登録も比べて、違えば候補の `## 登録` に入れるかを 1 行書き、PR 2 の自動テストに足す |
| NICE-TO-HAVE | 検証 2 の 2 行目 | `--take-over` で、issuehub が ai_edu と違えて持つ cleanup・e2e・verify・agent-orchestration（検証 1 の 4 行目で候補になったが採っていない）が、ai_edu の改訂の中身で上書きされる。意図なら書いておかないと、上書きの一覧を見た人が誤りと読む | 2 行目の前に、その 4 つの候補を採るか断るかを決める手順を置くか、上書きされることを期待に書く |
| NICE-TO-HAVE | `### 人の門`（`採用` の `パック` の変更） | `採用` の道具の `パック` は候補を採る操作でしか変えられないが、候補を作る口は取り込みと `kits propose`（ファイルの差分）だけで、パックだけを変える候補を作る道が無い | `proposal-update` で候補のヘッダの `パック` を変えられるとするか、`tools pack <T-ID> <パック> --as` を門の操作に足す |

## 妥当性レビュー

- **人の意図の 4 点**（横断で持ち・育て・評価して入れる・カードとドラッグ・プラグインのマーケットプレイス（検証 0 の後）・主体 ID）は満たしている。「育てる」の流れが遅れた構成で閉じないのが BLOCKER 1
- **直しで足した規則**: 人の門の作成と削除・`--as` と `grant`・`範囲` の 3 通りの 422・`--take-over` と未 commit の止まり・候補の作り方（固定した改訂に差分を当てる）・`proposal-update`・登録の JSON の形と取り込みは、それぞれの中では閉じている。食い違いは `proposal_stale` と遅れの組み合わせ（BLOCKER 1）と、検証 3 の前置き（BLOCKER 2）。抜け道は、候補の書き換えと採る操作の間・`廃止` の本文・開発 PC のコンテナ（NICE-TO-HAVE）
- **P-0001 との整合**: DB だけを正本・番号はサーバ（`T`・`K`）・検査はサーバの中（門も書き込みの検査の中）・forge に書かない・AI を内包しない・現行スタック・MCP の道具の名前（`list_records`・`get_record`・`create_record`・`submit_changeset`・`update_row`）・`tokens create` の形と管理のコマンドをコンテナに置く考え方・「検査の範囲」の系譜の扱いは、どれも食い違わない
- **検証の期待が 1 つに決まるか**: 検証 0・検証 1（1〜5 行目）・検証 2（1〜5 行目）・検証 4 は決まる。検証 3 の 1 行目（BLOCKER 2）と 3 行目（BLOCKER 1）は決まらない
- **PR の分け方と順序・進捗表**: 前回から変わらず妥当
- **起票**: I-new-ai-hub-later-stages・I-new-catalog-snapshot とも問題ない

## 過去事例からの教訓

- P-0001 は書き込みの競合を「`base` の版が今の版でなければ 409」で守るが、それは同じ記録を直すときの楽観ロックで、読んでから送るまでが短い前提。改訂の候補は、遅れた構成の改訂を元に長く開いたままになるので、同じ「最新でなければ 409」を当てると採れなくなる（BLOCKER 1）
- 前回の教訓（人が書く状態は作成も含めて同じ扱い）は門の作成と削除に反映された。同じ考え方で `廃止` の本文にも門をかけるとよい（NICE-TO-HAVE）

## 検証 (この Review 自体の)

- [x] 対象 Plan と起票 2 件を全文 Read 済み・前回の Review と「対応」・判断ログの 4 行目を読み、前回からの差分を確かめた
- [x] P-0001 の token・MCP の道具・`records push`・検査の範囲を grep で照らした
- [x] 棚卸しで `refactor-cleaner` が 3 つで同じ（wanonwan にも同じパスで在る）こと、`coding-style` が ai_edu と issuehub で同じで wanonwan で違うことを確かめた
- [x] ai_edu の `origin/develop`（243759e43）の `.claude/rules/` の一覧を `git show` で確かめた
- [x] `pnpm issueflow check --draft` が緑であることを確かめた（Review を足す前）
- [x] 撤回された Plan との被り: このリポジトリに撤回された Plan は無い

## フォローアップ

- [ ] BLOCKER 2 件を Plan に反映し、計画レビューを取り直す
- [ ] 見送る NICE-TO-HAVE は、取り込む側が起票して判断ログに ID を書く

verdict: NEEDS WORK

## 対応

取り込む側（Plan の作成者・Claude Code）が書く。見送った指摘は無い（すべて本文で直した）。

| 指摘 | 対応 |
|---|---|
| BLOCKER 1 遅れた構成からの候補が採れない | `proposal_stale` をやめた。採ると、元の改訂から候補への差分を、元の改訂から最新への差分と 3 方向で合わせて最新の改訂に当てる。同じ行に触れたときだけ 409（`proposal_conflict`）で、`tools proposal-rebase` が最新に付け替えて作り直す。PR 2 の自動テストに、ヘッダだけの改訂の後でも採れることと conflict と rebase を足した。検証 3 の 3 行目に 3 方向で合わせることを書いた |
| BLOCKER 2 検証 3 の前置きと既に入っている道具 | 既に入っている道具の `kit-add` を 409（`already_in_kit`。上げるのは `kit-pin`）にした。検証 3 の前に wanonwan の構成から `refactor-cleaner` を外し、期待を「入れている構成の数が 2 から 3」にした。PR 1・PR 4 の試験に足した |
| NICE-TO-HAVE 読んだ後の書き換え | 候補に版を持たせ、採る操作は読んだ版を付け、違えば 409（`proposal_changed`）。候補が道具に持ち込む部分（`パック` と本文の節）を決め、`状態`・`範囲` は使わないとした |
| NICE-TO-HAVE `廃止` の道具の改訂と固定 | `廃止` の道具は新しい改訂を作れず（候補も採れない）、構成の固定も変えられない（外すだけ）とした |
| NICE-TO-HAVE 開発 PC のコンテナ | リスク表に行を足した（コンテナに入れる者は人として扱う線・stg と prod は手の届かない所・開発 PC は `permissions.ask` で人の確認を通す） |
| NICE-TO-HAVE `## 依存` を書く人 | 検証 1 の 3 行目のデータの作業で書くとし、取り込みは書かない（相対リンクだけは書き出しが調べる）と書いた。検証 2 の 1 行目の期待をそれに合わせた |
| NICE-TO-HAVE 改訂を上げるときの手直し | 外すときも改訂を上げて書き直すときも、手直しがあれば止まる（`kits propose` か `--take-over`）とし、PR 3 の自動テストに足した |
| NICE-TO-HAVE 取り込みでの登録の比較 | 構成を渡した取り込みは `## 登録` の項目も入れ先の設定と比べ、違いを候補にするとし、PR 2 の自動テストに足した |
| NICE-TO-HAVE 検証 2 の 4 つの候補 | 検証 2 の前に人が読み、変数に戻して採るか断るかを決めて判断ログに書く。断った道具は `--take-over` で置き換わる（意図した置き換え）と書いた |
| NICE-TO-HAVE `パック` だけを変える口 | `tools propose <T-ID> --from <ファイル>`（`proposal-create`）を足し、`採用` の道具の `パック` もここで変えるとした |
