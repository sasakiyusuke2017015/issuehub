# Review: 道具の棚（P-new-agent-catalog）の計画レビュー

| 項目 | 値 |
|---|---|
| レビュー ID | agent-catalog-claude-plan-01-64982dc2 |
| 作成日時 | 2026-12-18 14:17 JST |
| レビュアー | Claude Code（general-purpose） |
| ブランチ | `docs/agent-catalog` |
| 対象版 | 64982dc265db7d089ec5ac5ea8690701ddf6036b |
| 関連 PR | TBD |
| レビュー種別 | 計画 |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-new-agent-catalog | |

## 依頼

```text
計画レビューをしてください（Claude Code の計画レビュー。あなたは Plan を書いた本人とは別のレビュアーとして読む）。

- 作業ディレクトリ: /home/sdt_op/issuehub-agent-catalog（git worktree・ブランチ docs/agent-catalog）。このディレクトリの外には書き込まない。/home/sdt_op/issuehub（本体）と /home/sdt_op/ai_edu は読むだけ
- 手順と観点は /home/sdt_op/issuehub-agent-catalog/.claude/commands/issue-plan-review.md と .claude/rules/plan-review-workflow.md に従う
- 対象: outputs/plans/P-new-agent-catalog.md（新しい Plan。AI エージェントの道具をプロジェクト横断で持ち・育て・評価して入れる仕組み）と、同じ commit の起票 outputs/issues/I-new-ai-hub-later-stages.md
- 対象版: 64982dc265db7d089ec5ac5ea8690701ddf6036b
- 材料: 棚卸しの結果 /home/sdt_op/commander-notes/agent-assets-inventory.md（Plan の現状コンテキストの出どころ）・設計の正本 outputs/plans/P-0001-extract-issueflow.md（構成・記録の持ち方・番号・検査・token・users・MCP・forge・この後の段・論点・判断ログ）・P-0002・P-0003・P-0004・outputs/issues/I-0002-ai-native-hub.md・HANDOVER.md・CLAUDE.md
- 人の意図（2026-12-18）: 作ったエージェントの道具をプロジェクト横断（ai_edu・issuehub・wanonwan）で管理・育てる・評価して取り入れる。UI はカード型でドラッグしてプロジェクトに入れる（issuehub の「道具の棚」が候補）。配布はプラグインのマーケットプレイスの形が候補。主体 ID（誰が作り・直し・入れたか）も同じ Plan に入れる
- 論点 1〜7 は人が未決で、Plan は推奨で仮置きしている（人の指示で仮置き可）。仮置きそのものは指摘しないが、推奨で書いた本文が閉じているか・食い違わないかは見る
- とくに見てほしいこと: 1. P-0001（とその子 Plan）の決定と食い違う所が無いか（DB だけが正本・番号はサーバ・forge に書かない・AI を内包しない・token と users・{{id}} と {{new:}} の置き換え・export と --legacy・drop と CASCADE・読み取りは認証なし） 2. 人の意図の 4 点が満たされるか 3. 目的・対象と対象外の境界・PR の分け方と順序（P-0001 の PR 5・P-0002 の PR 7 との依存）・検証の具体性（期待の結果が 1 つに決まるか）・リスク 4. 進捗表と論点表と系譜の書式（pnpm issueflow check --draft は通っている）
- 保存先: outputs/reviews/R-new-agent-catalog-plan-review.md（新しく作る。outputs/reviews/_template.md の形。ヘッダ: レビュアー「Claude Code（general-purpose）」・ブランチ docs/agent-catalog・対象版は上の 40 桁・レビュー種別 計画・作成日時は今の JST。## 系譜 に | 対象 | P-new-agent-catalog | |。## 依頼 にはこの依頼文の全文を ```text のフェンスで入れる。仮の名前のまま、番号は振らない）
- 書いてよいのは保存先の Review ファイルだけ。ほかのファイルを変更・作成・削除しない。git の commit・push をしない。pnpm issueflow sync / assign も流さない（check --draft を読むために流すのはよい）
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
| 最終判定 | NEEDS WORK | BLOCKER が 5 件ある。どれも本文の直しで閉じられ、Plan の骨組み（論点 1〜7 の推奨・PR の分け方）は作り直さなくてよい |
| Plan 判定 | NEEDS WORK | 人の主体の門・構成に入れられる状態・フックと設定の断片・P-0002 の PR 7 が変える範囲・検証 1 の期待が閉じていない |
| 実装判定 | N/A | 本 Review では実装は見ない |
| 記録整理 | FOLLOW-UP | 進捗表の `人の確認` の漏れと、I-0002 から落ちた項目の行き先（NICE-TO-HAVE） |

## 指摘事項

| 重大度 | Plan 内位置 | 指摘 | 推奨修正 |
|---|---|---|---|
| BLOCKER | `### 主体 ID`・`### 取り込みと育てる`（状態の移り方）・`### 操作の口と API とコマンド`・リスク表 3 行目 | 「`採用` と `廃止` は人の主体だけ（エージェントの token は 403）」が `tool-state` の操作の口にしか掛かっていない。(1) `状態` は道具の文書のヘッダ（人が書く項目）なので、`submit_changeset`・MCP の `create_record`・`records checkout`→`push` の全文の更新で変えられる（161 行目は MCP の今の道具で読み書きできるとしている）。(2) `採用` の道具の `## ファイル` を全文の更新で直すと、改訂の候補と人の「採る」を通らずに「最新の `採用` の改訂」が進み、次の `kit-add` と「上げるボタン」で全構成に届く。(3) 門は `--agent` を付けた token にだけ掛かり、`--for`・`--agent` を省いた token（P-0001 の名前の決まりでは `sasaki/claude` のようにエージェントが今使っている token）は素通りする。(4) コマンドの `tools state`・`tools accept` は token で呼ぶので、人がコマンドから採る道が「人の主体」に当たるかが決まらない（`--for` だけの token の扱いも未定義）。(5) `proposal-accept`・`kit-pin`（上げる）の認可が書かれていない。リスク表の「`採用` は人の主体だけ」は対応として成り立っていない | 「人の主体」を 1 つに定義する（例: ブラウザでログインした人と、`--for` だけで `--agent` の無い token。素の token は人と見なさない＝既定で断る）。書き込みの手順（P-0001 の「書き込み」の 6 の後）で、口によらず「道具の `状態` を `採用`/`廃止` に変える」「`採用` の道具の `## ファイル` を変える改訂を作る」「改訂の候補を採る」を人の主体だけに許し、それ以外は 403 にする。PR 1 の自動テストに、`submit_changeset`・MCP・`records push` の各口で同じ 403 になることと、素の token が断られることを足す |
| BLOCKER | `### 道具の持ち方`（構成の文書・検査）・`### 取り込みと育てる`・検証 1・検証 2 | 構成に入れられる道具の状態と改訂の規則が、検証の手順と食い違う。構成の `## 道具` の改訂は「入れた時点の `採用` の改訂に固定」（93 行目）・`kit-add` は「最新の `採用` の改訂」（141 行目）・`試用` は 1 つの構成だけ（141 行目）だが、`候補` の道具を構成に入れられるかは書かれていない。一方で検証 1 の 2 行目は取り込んだばかりの（`候補` の）道具を全部 ai_edu の構成に入れ、検証 2 は同じ道具（issueflow 系は PR 7 まで `候補` のまま・181 行目）を issuehub の構成にも入れる。規則どおりなら検証 1・2 の構成は作れない。加えて、検査は「同じパックの中で入れ先のパスが重ならない」だけで、**1 つの構成の中**で別のパックや `プロジェクト限定` の道具と共通の道具が同じパスを持つこと（wanonwan の同名の別系はまさにこの形）を止めないので、`kits render` がどちらを書くかが決まらない | 状態ごとに、構成に入れられるか・何本の構成に入れられるか・どの改訂で固定するか（`kits pin` で改訂を明示したときを含む）を表にする。検証 1・2 で `候補` の道具を入れる手順（例: 明示の改訂で `pin` する・`試用` にしてから入れる）をその表に合わせて書き直す。検査に「1 つの構成の中で入れ先のパスが重ならない」を足し、PR 1 の自動テストに入れる |
| BLOCKER | `### 道具の持ち方`（種類・入れ先のパスの範囲）・`### 書き出しと配布`・スコープの対象外（`settings.json`） | フック・設定の断片・MCP の持ち方が閉じていない。(1) `.claude/settings.json` は道具にしないが、フックの道具は「登録の断片」を持ち、`kits render` は settings.json が無いと止まる。既にある settings.json へ断片をどう差し込むか（合わせ方・順序・控えの SHA-256 をファイル全体で取るか断片で取るか・`kits status` の手直しの判定・構成から外したときの断片の取り除き）が書かれていない。(2) ai_edu の `.claude/hooks/lib/*.mjs`（11 本）は複数のフックが共有するが、1 本のフック＝1 つの道具・同じパックで同じパスは 422 なので、共有のファイルをどの道具が持つかが決まらない。(3) 種類 `mcp` の断片の置き場（プロジェクトの MCP の設定は通常リポジトリ直下の `.mcp.json`）が、入れ先のパスの範囲（`.claude/`・`.agents/`・`AGENTS.md`）の外で 422 になる。プラグインのマーケットプレイスの置き場も範囲に入るかが未定 | 断片の種類（フックの登録・MCP の設定・settings の permissions など）ごとに、差し込む先・合わせ方・控えの取り方・手直しの判定・外し方を 1 つの表で決める。共有の lib は独立した道具（種類 `hook-lib` など、またはフックの道具の `tool` 依存）にする。入れ先のパスの範囲に `.mcp.json` を足すか、`mcp` を種類から外す。マーケットプレイスの置き場は検証 0 の後に範囲へ足すと判断ログに書く |
| BLOCKER | `### P-0001・P-0002 との関係`・スコープの対象外・リスク表 5 行目・検証 4 | P-0002 の PR 7 が書き換える ai_edu の道具は issueflow 系のパックに限らない。P-0002 の「変えるもの」の表は、`/commander`・`/myturn`・`/cleanup`・`/release-plan` ほか 20 本のコマンド、`.claude/hooks/` の `session-pending-reviews.mjs`・`session-register.mjs`・`lib/session-ledger.mjs`・`lib/main-lag.mjs`・`advise-dev-server.mjs`、`git-workflow.md`・`review-roles.md` も変える（どれも Plan の分け方では運用基盤か汎用に入る）。Plan は issueflow 系のパックだけを `候補` に留めるので、PR 7 の前の中身の運用基盤の道具が `採用` になり、ほかの構成に届く。検証 4 の期待「差分が issueflow 系のパックを取り込み直して変えた所と控えの追加だけ」も成り立たない | 「PR 7 の後まで `採用` にしない道具」を、パックではなく P-0002 の PR 7 の「変えるもの」の表に載るファイルで決め（一覧を Plan に書く）、PR 7 の後にまとめて取り込み直す。検証 4 の期待をその集合で書き直す |
| BLOCKER | 検証 1 | 期待の結果が 1 つに決まらない・棚卸しの事実と食い違う行がある。(1) 3 行目: 棚卸しのとおり issuehub の道具の本文は ai_edu の値のまま（`develop` 213 回・Gitea 59 回。git-workflow は「中身は ai のまま」）なので、issuehub の構成（main・GitHub）で書き出した中身と issuehub の今のファイルは、値を持つほぼすべての道具で違い、改訂の候補になる。「値の差だけの道具は候補が出ず、手を入れた 4 つだけが候補」にはならない（agent-orchestration の差は「現行スタック」の 1 行で、`STACK_LINE` を変数にすれば候補にならない側に入る）。(2) 2 行目: 空のディレクトリへの `kits render` は、`file`・`script` の依存（`scripts/`・`package.json`）と settings.json が無いので既定で止まる。`--allow-missing` を付けるか、比べる範囲をどう限るかが書かれていない。(3) 1 行目: hooks の数が書かれておらず、`AGENTS.md`・`hooks/lib` を何件の道具として数えるかが決まらない | (1) は期待を「issuehub の今のファイルが ai_edu の値のままである道具は、値を変数に戻した差分の候補になる」と書き直すか、issuehub の構成の値を ai_edu と同じにして取り込み、その後で値を main・GitHub に変える手順に分ける。(2) は `--allow-missing` を付けて、報告に出る欠けた依存の一覧（期待の件数）と、バイト単位で比べるファイルの集合を書く。(3) は種類ごとの期待の件数（hooks と lib と `AGENTS.md` を含む）を書く |
| NICE-TO-HAVE | `## 進捗`（参照の `人の確認`） | git-workflow.md の「例外」は migration を含む PR と、同じテーブルや画面に触る承認済みの別の Plan がある PR に `人の確認` を求める。PR 2（`tool_proposals` を作る）と PR 3（`tool_reports`）は migration を含むのに、PR 2 には `人の確認` が無く、PR 3 の理由は配布の形だけ。PR 4 は P-0001 の PR 5 と同じ SPA を、PR 1 は P-0001 の `api_tokens`・`changesets` を触る | PR 2・PR 3 に `人の確認: DB の migration`、PR 4 に `人の確認: P-0001 の PR 5 と同じ棚の画面` を足す（PR 1 は理由に P-0001 の表を足す） |
| NICE-TO-HAVE | `### 主体 ID` | `--for <人>` の人が `catalog` に `grant` されているかを見ていない。権限の無い人や、後で `users revoke` された人の代理として書き続けられ、版の主体が実態と食い違う | token を作るときと、書き込みの 2（P-0001 の権限の確かめ直し）で、代理する人の権限も確かめる。外された人の代理の token は 403 にする |
| NICE-TO-HAVE | `### 主体 ID`（Codex） | Codex が作った改訂は起動した Claude Code の token で送るので、主体は `claude-code for …` になり、指標の「直した主体の内訳」と履歴では Codex を見分けられない（版のメッセージの `by codex` は機械で読まない） | 起動する側が `--agent codex` の token を持ち、Codex の成果を送るときだけそれを使う形にするか、`by codex` を主体の列に読み替える規則を決める |
| NICE-TO-HAVE | `### 道具の持ち方`（フェンス） | 「P-0001 の検証台帳の行と同じく、読む側は開きと同じ長さの閉じだけで閉じる」は P-0001 に無い決まりで、中核の `fenceMarks`（`core/table.go`）は CommonMark のとおり開き以上の長さで閉じる。2 つの読み方が並ぶと、`## 系譜` などの読みと `## ファイル` の読みで境目がずれうる | 中核の `fenceMarks` の読み方を `## ファイル` にも使うと書き、根拠の参照を直す |
| NICE-TO-HAVE | `### 書き出しと配布`・検証 1 の 2 行目 | 「バイト単位で同じ」を約束するのに、末尾の改行の有無・CRLF・UTF-8 でない中身・スキルの付属の画像などのバイナリ・実行の権限を `## ファイル` でどう持つかが書かれていない（P-0001 の書き出しは「改行の違いを除いて同じ」） | 持てるものと持てないもの（バイナリは断るか storage に置くか）と、末尾の改行の表し方を決める |
| NICE-TO-HAVE | `### 道具の持ち方`（変数） | 本文に `{{var:` を文字どおり書きたい道具（この仕組みの説明を持つ道具など）の書き方が無い | 逃がし方（例 `{{{{var:`）を 1 つ決める |
| NICE-TO-HAVE | `### 書き出しと配布` | 入れ先の `.claude` などが symlink だと、`..` と絶対パスを断っても書き出しがリポジトリの外に出る | 書き出しの途中のディレクトリとファイルが symlink なら書かずに止まる（P-0001 の `checkout` の「置き場の外を指すパスは書かずに止まる」と同じ） |
| NICE-TO-HAVE | `### 取り込みと育てる` | `tools import --kit` が比べる相手が、構成に固定した改訂か、最新の改訂かが書かれていない（版の遅れのある構成では結果が変わる） | 固定した改訂と比べ、差分の候補の「元の改訂」にその改訂を入れると書く |
| NICE-TO-HAVE | `### 表（migration）` | P-0003 の PR 4・P-0004 の PR 6 と並んで migration を足すと、連番が重なりうる | migration の番号は main に入れる直前に取り直すこと（または番号を取る順）をリスク表に書く |
| NICE-TO-HAVE | `### 表（migration）`・P-0004 の写し | `tool_proposals`・`tool_reports`・`changesets.principal`・token の主体の列は記録ではないので、P-0004 の書き出しの写し（`export` の tar.gz）と `restore-snapshot` で戻らない | 写しから戻したときに失われることを書くか、`manifest.json` に入れる |
| NICE-TO-HAVE | 検証 0・PR 3・検証 2 | 論点 2 = b に決まったとき、PR 3 の自動テストにプラグインとマーケットプレイスの書き出し（マニフェストの中身・有効にする断片）が無い。プラグインでコマンドの呼び名が変わると、検証 2 の `/issue-plan` の期待も変わる | 検証 0 の結果で PR 3 の自動テストと検証 2 の呼び名を書き直すことを、検証 0 の行か判断ログに書く |
| NICE-TO-HAVE | I-new-ai-hub-later-stages・`## 系譜`（回収 I-0002） | Plan が I-0002 を回収するので I-0002 は閉じるが、I-0002 の次のものがどちらにも載らない: 「次の Plan で決めること」の 1 行目（埋め込みに外部のプロバイダーを許すか）と 3 行目（Studio の画面の部品）、Library の種類のうち Knowledge・Workflows・Templates、Projects（メンバー・資産の継承・複製とアーカイブ）、成長の循環のうち「課題から知見を抜き出す」 | I-new-ai-hub-later-stages の列挙に足すか、やらないものとして Plan の判断ログに理由を書く |

## 妥当性レビュー

- **人の意図の 4 点**: 横断で持ち・育て・評価して入れる（道具と構成の記録・取り込み・改訂の候補・状態・指標）、カードとドラッグ（PR 4・検証 3）、プラグインのマーケットプレイス（論点 2 = b を検証 0 の後に決める）、主体 ID（token の代理する人と製品・版の主体）のどれも Plan に入っている。足りないのは、主体 ID が守るはずの「人が採る」の門の閉じ方（BLOCKER 1）
- **P-0001 との整合**: DB だけが正本（書き出したファイルは導いたもので、手直しは改訂の候補として DB に戻す）・番号はサーバ（`T`・`K` のカウンタ）・forge に書かない（`--for` は forge を読むだけ）・AI を内包しない（対象外に明記）・読み取りは認証なし（秘密を値に書かない・検査で断る）・`{{id}}` と `{{new:}}` は接頭辞が違い、`## ファイル` はフェンスの中で置き換えの対象外（中核のフェンスの読みは `~~~` を扱う）・`export` と `--legacy`・`drop` と CASCADE（表に明記・PR 1 の試験）は食い違わない。ずれは、フェンスの閉じ方の根拠の書き方（NICE-TO-HAVE）と、token の人と製品の区別が P-0001 の token の名前の決まり（`<人>/<エージェント>`）と重なったときの扱い（BLOCKER 1 の (3)）
- **対象と対象外の境界**: CLAUDE.md・issueflow.config.json を道具にしないのは棚卸しの気づき 5 と合う。settings.json を道具にしないこととフックの断片を持つことの境目が閉じていない（BLOCKER 3）
- **PR の分け方と順序**: PR 1・PR 2 が検証 0 を待たない・PR 3 が論点 2 を待つ・PR 4 が P-0001 の PR 5 を待つ・PR 1 が `fix/ledger-op-and-cli-5xx` の後、は妥当。P-0002 の PR 7 との依存は、待つ範囲がパック単位で狭すぎる（BLOCKER 4）
- **検証**: 検証 0・2・3 は期待が 1 つに決まる。検証 1 は 3 行が決まらない（BLOCKER 5）。検証 4 は BLOCKER 4 を直すと決まる
- **リスク表**: 主なリスクは挙がっている。「`採用` は人の主体だけ」の対応が実際の書き込みの口を覆っていない点だけが過小評価（BLOCKER 1）
- **書式**: 進捗表（計画行・PR 行・検証行の `未`・`保留` のトリガー）・論点表（決定は空で仮置きを本文に明記）・系譜（`回収 I-0002`）・ブランチ名（`feature/agent-catalog-pr-<N>` は命名規則どおり）は形として問題ない（`pnpm issueflow check --draft` は緑）。`人の確認` の漏れは NICE-TO-HAVE
- **起票 I-new-ai-hub-later-stages**: 書式と `派生元 I-0002` は問題ない。I-0002 から落ちた項目の行き先が要る（NICE-TO-HAVE）

## 過去事例からの教訓

- P-0001 は「人が書く状態」（`❌ 撤回`・`やらない`）を全文の更新・操作の口・取り込み・書き出しのどれでも同じに扱うと決めている（「記録の持ち方」）。道具の `状態` と `採用` の門も、同じく口によらず 1 か所で扱うべきで、操作の口だけに置くと P-0001 が避けた抜け道ができる（BLOCKER 1）
- P-0001 の `drop` は「新しく足す表は `projects` から `ON DELETE CASCADE`」で揃えた。この Plan も表に明記していて、教訓は反映されている
- 棚卸しの気づき 1（元の判定は手元の checkout でなく origin/develop で）は、検証 1 の取り込み元に反映されている。気づき 2 の「issuehub は値を読み替えずに ai のまま」は、検証 1 の 3 行目の期待に反映されていない（BLOCKER 5）

## 検証 (この Review 自体の)

- [x] 対象 Plan と起票を全文 Read 済み
- [x] P-0001 の目的・スコープ・設計（記録の持ち方・番号・検査・書き込み・操作の口・API・Review の対象版・取り込みと書き出し・コマンド・MCP・forge）・論点・この後の段、P-0002 の変えるもの、I-0002、棚卸しを読んだ
- [x] 中核のフェンスの読み（`core/table.go`・`core/sections.go`）と token の形（`internal/store/admin.go` の `ih_`）を grep した
- [x] ai_edu の `origin/develop` の `.claude/hooks/`・`settings.json` の構成と、秘密らしい文字列の有無（当たり 0 件）を確かめた
- [x] `pnpm issueflow check --draft` が緑であることを確かめた
- [x] 撤回された Plan との被り: このリポジトリに撤回された Plan は無い

## フォローアップ

- [ ] BLOCKER 5 件を Plan に反映し、計画レビューを取り直す
- [ ] 見送る NICE-TO-HAVE は、取り込む側が起票して判断ログに ID を書く

verdict: NEEDS WORK

## 対応

取り込む側（Plan の作成者・Claude Code）が書く。Plan の判断ログの 2026-12-18 の 3 行目と同じ。

| 指摘 | 対応 |
|---|---|
| BLOCKER 1（人の門の抜け道） | 「人の門」の節を足した。判定は書き込みの検査の中で変える前と後の文書を比べて行い、どの口でもエージェントと素の token は 403（`human_required`）。`採用` の本文は `proposal-accept` でしか変わらず、人の直接の変更も 409（`use_proposal`）。主体を人（ブラウザ・`--for` だけの token）・エージェント（`--for` と `--agent`）・素の token の 3 通りにし、採る・断る・`範囲` を共通にする操作も人だけにした。PR 1 の自動テストを口ごとにした |
| BLOCKER 2（状態と構成の規則） | 「構成に入れられる道具」を足した（`採用` はどこでも・`試用` は 1 構成・`候補` は入れられるが `--candidates` のときだけ書き出し、ドラッグでは入れない・`廃止` は新しく入れない）。1 つの構成の中で入れ先のパスと登録の名前が重なる変更を 422 にした |
| BLOCKER 3（フック・設定・MCP） | 「設定への登録」の節を足した（`## 登録` の表・控えに自分の項目と SHA-256・控えに無い項目は触らない・同じ中身は引き取り違えば止まる・外すと自分の項目だけ消す）。種類 `lib`（共有のファイル）と `agents-md` を足し、`.claude/settings.json`・`.mcp.json` はファイルとして書けず登録だけが触る形にした |
| BLOCKER 4（P-0002 の PR 7 の範囲） | PR 7 の「変えるもの」の表に当たる道具は、パックによらず PR 7 の後まで `候補` にし、検証 1 の 2 行目で一覧を判断ログに書く。issuehub は今の形の道具を `試用` で使う。検証 4 は取り込み直して `採用` にした後の期待にした |
| BLOCKER 5（検証 1 の期待） | 数は取り込む commit の `git ls-tree` の数と照らす形にした。書き出しの比較は `--candidates --allow-missing --yes` で、控えと設定のファイルを除いて比べる。issuehub の取り込みは ai_edu の構成の値と比べ、候補は cleanup・e2e・verify・agent-orchestration の 4 つ。wanonwan は wanonwan の値の構成で取り込み、3 つで同じ道具は候補が出ないことと数の和で照らす |
| NICE-TO-HAVE（人の確認） | PR 1〜PR 4 の参照に `人の確認` を足した |
| NICE-TO-HAVE（`--for` の grant） | token を作るときと書き込みのたびに `grant` を確かめる形にした |
| NICE-TO-HAVE（Codex の主体） | Codex の改訂は `--agent codex` の token で送る形にした |
| NICE-TO-HAVE（フェンス） | 閉じの判定を中核の `fenceMarks`（CommonMark どおり）と同じにした |
| NICE-TO-HAVE（バイト単位で同じ） | UTF-8 のテキストだけ・LF・末尾の改行の印・実行の権限を持たない、を決め、「同じ」を LF にそろえたバイト列で比べることにした |
| NICE-TO-HAVE（`{{var:` の逃がし） | `{{!var:` を足した |
| NICE-TO-HAVE（symlink） | 入れ先のパスに symlink があれば何も書かずに止まる形にし、PR 3 の自動テストに足した |
| NICE-TO-HAVE（`--kit` の比較の相手） | 構成が固定した改訂と比べる形にした |
| NICE-TO-HAVE（migration の連番） | 「表（migration）」に PR ごとの migration と番号の付け直しを書き、リスクに足した |
| NICE-TO-HAVE（写し） | 見送り、I-new-catalog-snapshot に起票した（P-0004 への申し送り） |
| NICE-TO-HAVE（論点 2 = b の後の書き直し） | 「書き出しと配布」に、決まるまでは a の形で書き、b に決まったら判断ログに書いて PR 3 の自動テストと検証 2・4 を書き直し、計画レビューを取り直すと書いた |
| NICE-TO-HAVE（I-0002 の残り） | I-new-ai-hub-later-stages に、Knowledge・Workflows・Templates・取り込まない置き場・Projects の機能・知見を抜き出す流れ・埋め込みの外部のプロバイダー・Studio の部品・論点 6 の b を足した |
