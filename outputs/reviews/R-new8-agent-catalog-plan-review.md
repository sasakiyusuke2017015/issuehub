# Review: 道具の棚（P-new-agent-catalog）の計画レビュー（Codex 2 回目の差し戻しの後の Claude Code）

| 項目 | 値 |
|---|---|
| レビュー ID | agent-catalog-claude-plan-07-f6a9fdf8 |
| 作成日時 | 2026-12-19 11:55 JST |
| レビュアー | Claude Code（general-purpose） |
| ブランチ | `docs/agent-catalog` |
| 対象版 | f6a9fdf81366c04856c1c138f6391c51f75ca9aa |
| 関連 PR | TBD |
| レビュー種別 | 計画 |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-new-agent-catalog | |

## 依頼

```text
計画レビューをしてください（Codex の 2 回目の差し戻しの後の Claude Code の計画レビュー。あなたは Plan を書いた本人とは別のレビュアーとして読む）。

- 作業ディレクトリ: /home/sdt_op/issuehub-agent-catalog（git worktree・ブランチ docs/agent-catalog）。このディレクトリの外には書き込まない。/home/sdt_op/issuehub（本体）と /home/sdt_op/ai_edu は読むだけ
- 手順と観点は /home/sdt_op/issuehub-agent-catalog/.claude/commands/issue-plan-review.md と .claude/rules/plan-review-workflow.md に従う
- 対象: outputs/plans/P-new-agent-catalog.md と、起票 outputs/issues/I-new-ai-hub-later-stages.md・I-new-catalog-snapshot.md・I-new-catalog-review4-nice.md・I-new-catalog-review6-nice.md
- 対象版: f6a9fdf81366c04856c1c138f6391c51f75ca9aa
- 前回のレビュー: outputs/reviews/R-new7-agent-catalog-plan-review.md（Codex 2 回目・NEEDS WORK・対象版 c828702e30e6403edfe5bc286382cef83472c7ea・BLOCKER 2: 検証 1 の候補一覧と取り込む版の食い違い・coding-style の依存の先が検査と検証 2 の前提に合わない）。取り込む側の対応は同じファイルの末尾の「## 対応」と Plan の判断ログの最後の行。前回からの差分は git -C /home/sdt_op/issuehub-agent-catalog diff c828702e30e6403edfe5bc286382cef83472c7ea f6a9fdf81366c04856c1c138f6391c51f75ca9aa -- outputs で読める。それより前の Review は R-new〜R-new6（R-new5 は Codex 1 回目。R-new4・R-new6 は APPROVE で、NICE-TO-HAVE は I-new-catalog-review4-nice と I-new-catalog-review6-nice に起票済み）
- 論点 1〜7 は人が推奨のとおり決めた（2026-12-18・D68）。決定そのものは指摘しない
- Codex の差し戻しが 2 回続いた。2 回とも「検証の前提が実在のファイル・版と合っていない」種類だった。とくにこの種類を、Plan の検証 0〜4 と PR の自動テストの前提の全体で、実物と照らして確かめてほしい。実物: ai_edu の origin/develop（243759e436bc24d33ae9e8c77b81473a525732f9。git -C /home/sdt_op/ai_edu ls-tree と show で読む）・issuehub の origin/main（git -C /home/sdt_op/issuehub-agent-catalog の origin/main。.claude/ と .agents/ を読む）・P-0001〜P-0004 の参照先の節。wanonwan は手元に無いので、wanonwan の中身に依る期待は、取り込む時点の中身から作る形になっているかだけを見る
- 見てほしいこと: 1. R-new7 の B1・B2 が閉じたか 2. 総ざらいの直し（検証 1 の $AI・$IH・$WW の固定と期待 A・B・C・検証 2 の worktree と入れる道具とルールの選び方・検証 3 の refactor-cleaner の確かめ・検証 4 の $AI7）が新しく食い違いを作っていないか、実物と合うか 3. 検証の期待が 1 つに決まり、実際に流せるか。前回までに閉じた所と起票済みの 13 件を蒸し返さず、BLOCKER は実装や検証が進められなくなるもの・人の門が破れるものに絞る
- 保存先: outputs/reviews/R-new8-agent-catalog-plan-review.md（新しく作る。outputs/reviews/_template.md の形。ヘッダ: レビュアー「Claude Code（general-purpose）」・ブランチ docs/agent-catalog・対象版は上の 40 桁・レビュー種別 計画・作成日時は今の JST。## 系譜 に | 対象 | P-new-agent-catalog | |。## 依頼 にはこの依頼文の全文を ```text のフェンスで入れる。仮の名前のまま、番号は振らない）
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
| 最終判定 | NEEDS WORK | 検証 2 の 5 行目の選び方に当たる道具が今の実物に無い。検証 4 の期待が検証 2・3 で採った改訂と食い違う |
| Plan 判定 | NEEDS WORK | BLOCKER 2 件・NICE-TO-HAVE 3 件 |
| 実装判定 | N/A | 計画レビュー |
| 記録整理 | OK | 起票済みの 13 件は蒸し返していない |

## 指摘事項

照らした実物: ai_edu の `$AI` = `243759e436bc24d33ae9e8c77b81473a525732f9`、issuehub の `$IH` = `origin/main` の `21516d5fccb4113a98a05eb34e5ec02c1730f7a1`。

| 重大度 | Plan 内位置 | 指摘 | 推奨修正 |
|---|---|---|---|
| [BLOCKER] B1 | 検証 2 の 5 行目（326 行目） | 選び方の 3 つの条件（`試用` のルール・検証 1 で候補が出なかった・依存の整理の後も issuehub の構成に残った）を全部満たすルールが、今の実物には 1 本も無い。`$IH` のルールは 15 本ある。`agent-orchestration` は `$AI` と中身が違い、期待 A に入るので候補が出る（`pnpm verify` も issuehub の `package.json` に無い）。残りの 14 本は `$AI` と同じだが、全部が 1 行目で依存の欠けになる。相対リンクの先が `$IH` に無いのが 12 本: `api-design`・`check-placement`・`coding-style`・`db-migration-lifecycle`・`docs-style`・`evergreen`・`git-recovery`・`git-workflow`・`patterns`・`plan-review-workflow`・`security`・`testing`。残る 2 本も、検証 1 の 3 行目が `## 依存` に書く script が issuehub の `package.json` に無い（`package.json` の scripts は `issueflow` だけ）: `review-roles` は `pnpm reviews:prune-main`、`status-report` は `pnpm backlog:owners` を指す。2 行目でルールは全部外れるので、5 行目の手直しの確かめが進まない（R-new7 の B2 と同じ種類で、`coding-style` を名前で選ばなくしても条件を満たす道具が無い） | ルールに限らない。依存の欠けが無く、`$AI` と `$IH` で同じ道具から選ぶ（今の実物で残るのは、コマンドの `checkpoint`・`learn`・`orchestrate`・`tdd`・`update-docs`、エージェントの `build-error-resolver`・`e2e-runner`・`security-reviewer`・`tdd-guide`。`refactor-cleaner` は検証 3 で使うので外す）。`候補` でも構成に入り、候補を採れば版の遅れが出るので、期待はそのままでよい。当たる道具が 0 本のときの扱い（止めて判断ログに書く）も書く |
| [BLOCKER] B2 | 検証 4 の前置きと期待（340〜342 行目）・検証 2 の前置き（320 行目）・検証 2 の 5 行目・検証 3 の 3 行目 | 検証 2 の 5 行目と検証 3 は、書き出したファイルを 1 行だけ直した改訂の候補を採る。採った改訂は道具の最新の改訂になり、ai_edu の構成から見ると版の遅れになる。検証 4 は「検証 1 で `試用` にした道具を人が `採用` にして、ai_edu の構成をその改訂に上げておく」。今の本文では検証 2 の道具は `試用` のルールなので、`採用` にすると最新の改訂（試しに直した 1 行を含む）に上がり、`$AI7` に書き出すと 1 行の違いが出る。期待「差分が `issuehub.lock.json` の追加だけ」と食い違う。`refactor-cleaner` も、構成を最新に上げる読み方では同じになる。検証 2 の前置きで期待 A の候補を採ったとき（今の実物の期待 A は `cleanup`・`e2e`・`fix-until-green`・`verify`・`agent-orchestration` の 5 件。前の 4 件は、issuehub の写しに ai_edu が後で足した `pnpm host:check` の段落が無いだけ）も、値の差でない中身が ai_edu に入り、同じ食い違いが出る。B1 をどう直しても、検証 2・3 で採った試しの改訂がどう扱われるかが決まっていない | 検証 2 の 5 行目と検証 3 の後に、試しの 1 行を戻す改訂の候補を送って採る行を置く。または、検証 4 の期待に「検証 2・3 で採った改訂と、検証 2 で採った期待 A の候補が変えた行は差に出る」と書き、その道具とパスを判断ログに書かせる。あわせて、検証 4 で上げる改訂（PR 7 の後の候補を採った改訂だけか、最新か）を 1 つに決める |
| [NICE-TO-HAVE] N1 | 検証 2 の 2・3 行目（323・324 行目） | 2 行目は、1 行目の一覧に出た道具を 1 回外せば欠けが 0 件になる前提で書いている。検証 1 の 3 行目が「ほかの道具」を `tool` の依存として書くと、外した道具に依る道具が 2 回目で新しく欠けに出る（例: `issue-plan-review` の本文は `.claude/rules/plan-review-workflow.md` を指すが、そのルールは 1 行目で外れる）。`file` の依存として書けば 2 回目は通る。ただし 3 行目で外した道具のファイルを `git rm` すると、残った道具が消したファイルを指したまま commit され、次の書き出しで欠けに出る | 2 行目を「一覧が 0 件になるまで、外して流し直す」にする。`git rm` した後も残った道具が指すパスは、判断ログに書く |
| [NICE-TO-HAVE] N2 | 検証 1 の 7 行目（313 行目） | 照らす数の和に「既にあった道具」（構成を渡したが、構成に入っていない道具と同じパス）が無い。期待 B（`$IH` にだけあるパスの道具。今の実物では 0 件）に、`$WW` と同じパスがあれば、その道具は wanonwan の構成に入らないので「既にあった」に数えられ、和が合わない。「項目の数」が `mcpServers` の項目だけか、`settings.json` の `hooks` の項目も含むかも読み分けられない | 和に「既にあった道具」を足すか、wanonwan の構成に期待 B の道具のうち `$WW` に同じパスがあるものも入れる。「項目」は `.mcp.json` の `mcpServers` の項目、と書く |
| [NICE-TO-HAVE] N3 | 検証 3 の前置き（331 行目） | 検証 3 の前置きで issuehub の worktree に `kits propose` を流すと、検証 2 の 5 行目で直したファイルの分も、もう一度送られる。このファイルは控えの SHA-256 と違ったまま残っていて、issuehub の構成の固定改訂も古いままだからである。「できた候補の ID」が 1 つに決まらない | 検証 2 の 5 行目の後に、issuehub の構成をその改訂に上げて書き出し直す行を足す。または、検証 3 で控えるのは `refactor-cleaner` の候補の ID だと書く |

## 妥当性レビュー

| R-new7 の指摘 | 確かめた結果 |
|---|---|
| B1 検証 1 の候補一覧と取り込む版 | 閉じた。期待 A・B は `$AI` と `$IH` の中身を比べて作るので、今の実物では、A は `cleanup`・`e2e`・`fix-until-green`・`verify`・`agent-orchestration` の 5 件、B は 0 件になる。R-new7 が挙げた `fix-until-green` も A に入る。4 行目の「`$IH` にファイルの無い道具は比べない」は実物と合う（`$IH` には `.claude/hooks/` と `.claude/settings.json` が無い）。`$IH` のスキルのディレクトリは、ファイルの組が `$AI` と同じ |
| B2 coding-style の依存の先 | 名前で選ばなくした点は直っている。ただ、選び方の条件に当たる道具が今の実物に無いので、検証は進まないまま（本 Review の B1） |

総ざらいで直したほかの所:

- 検証 1 の 1 行目の数え方は、`$AI` の実物と合う。agents 10・commands 44・rules 21 のファイル、`.claude/skills` 3・`.agents/skills` 3 のディレクトリ、`.claude/hooks` の直下 15・`hooks/lib` 11、`AGENTS.md` 1、`.mcp.json` は無いので 0。`hooks` の下に、ほかの段のディレクトリは無い。`$AI` の道具の置き場に、`-----BEGIN` の行・`{{var:`・token の接頭辞 `ih_` の形は見つからなかった。秘密の検査や変数の検査で取り込みが 422 になり、数が減る心配は見当たらない
- 検証 1 の 2 行目が P-0002 の「変えるもの（PR 7）」の表の置き場（`.claude/rules/`・`.claude/commands/`・`.agents/skills/`・`.claude/hooks/`。`AGENTS.md` を含む）を指すのは、表と合う。PR 7 が足す `.mcp.json` は、検証 4 の「`$AI7` で新しくできた道具」として扱える
- 検証 1 の 6・7 行目（wanonwan）は、期待 C を `$WW` の中身から作る形になっている（N2 は数の和の書き漏れだけ）
- 検証 2 の 1 行目の「依存の欠けが出て止まる」は実物で成り立つ（ルールの多く・`code-reviewer`・`commander` などが欠けに出る）。4 行目で起動する道具の候補（依存の整理の後も残るコマンドとエージェント）は、実物に十分ある
- 検証 3 の `refactor-cleaner` は、`$AI` と `$IH` で中身が同じで、相対リンクも `pnpm` の script も持たず、値に当たる語（`develop`・パス・forge）も無い。依存の整理の後も issuehub の構成に残り、変数が無いので、wanonwan の構成の値によらずドラッグで入る。前置きの「外れていたら選び直す」が要らないまま進む見込み
- `採用` にする書き込みと、前の改訂を固定した構成の関係（検証 3・4 の前置き）は、I-new-catalog-review4-nice の 6 に起票済みなので、ここでは扱わない

P-0001 の決定（DB だけを正本・番号はサーバ・検査はサーバの中・forge に書かない・AI を内包しない）との食い違いは、今回の差分に無い。

## 過去事例からの教訓

- R-new7 の B1・B2 は、どちらも「検証の前提を、実在の版の中身と照らしていない」だった。今回の直しで期待を commit の中身から作るようにしたので、検証 1 はこの種類から外れた。検証 2 の 5 行目の選び方は、条件の書き方は正しいものの、条件に当たるものが実在するかを照らしていない（B1）。条件で選ぶ行には「当たるものが 0 のときどうするか」を書いておくと、同じ種類の差し戻しを防げる
- 検証の中で試しに直して採った改訂は、道具の最新の改訂として残る。後の検証が「元と同じ」を期待するときは、その改訂を戻すか、差として数えるかを決めておく（B2）

## 検証

- [x] 読む前に `git rev-parse HEAD` が `f6a9fdf81366c04856c1c138f6391c51f75ca9aa` であることを確かめた。対象 Plan を全文読み、R-new7 と、R-new7 の対象版からの差分を読んだ。起票 I-new-catalog-review4-nice・I-new-catalog-review6-nice を読み、起票済みの項目を指摘から外した
- [x] ai_edu の `$AI` と issuehub の `origin/main`（`21516d5f`）の道具の置き場を `git ls-tree` で数え、同じパスのファイルを CR を除いて比べた（期待 A は 5 件・B は 0 件）
- [x] `$IH` のルール・エージェント・コマンド・スキルの相対リンクの先が `$IH` にあるか、本文が指す `pnpm <名前>` が `$IH` の `package.json` にあるかを照らした（B1・N1 の根拠）
- [x] P-0002 の「変えるもの（PR 7）」の表と、検証 1 の 2 行目の置き場を照らした
- [x] 撤回された Plan との重なりは無い（前回までと同じ）
- [ ] Claude Code のプラグインの動作・wanonwan の実物・検証 0〜4 の実行は確かめていない

## フォローアップ

- [ ] B1: 検証 2 の 5 行目の道具を、ルールに限らず、依存の欠けが無く `$AI` と `$IH` で同じ道具から選ぶ。当たる道具が 0 本のときの扱いも書く
- [ ] B2: 検証 2・3 で採った試しの改訂と、期待 A の候補を採った改訂を、検証 4 でどう扱うか（戻すか、差として数えるか）を決める。検証 4 で上げる改訂も 1 つに決める
- [ ] N1〜N3 は本文で直すか、起票する

NEEDS WORK

## 対応

取り込む側（Plan の作成者・Claude Code）が書く。人の決定（論点 1〜7・D68）を変えずに、すべて Plan の本文で直した。見送った指摘は無い。

| 指摘 | 対応 |
|---|---|
| B1 検証 2 の手直しする道具の条件 | 種類を問わず、依存の整理の後も両方の構成に残り、`$AI` と `$IH` で中身が同じで、検証 3 に使う道具と別のものから選ぶ形にした（今の実物では `checkpoint`・`tdd`・`tdd-guide` が当たると書いた）。当たる道具が 0 本なら検証 2 を止めて Plan を直す |
| B2 検証 4 の期待 | 検証 4 の前に、ai_edu の構成を最新の改訂に上げてから `$AI7` を `--kit` で取り込み直す順にした。試しの 1 行と期待 A で採った差は、`$AI7` との差として候補になり、人が採れば戻る。断ったもの（ai_edu の中身を変えてよいと決めたもの）は期待 D として差に数える |
| N1 依存の整理の繰り返し | 欠けが 0 件になるまで外すのを繰り返し、`git rm` の後に残った道具の本文を消したパスの名前で検索して判断ログに書く手順にした |
| N2 検証 1 の数の和 | 「既にあった道具」を足し、数える単位を道具の単位（ファイル・ディレクトリと `mcpServers` の項目。`hooks` の項目は数えない）と書いた |
| N3 検証 3 の候補の ID | `kits propose --tool <T-ID>` を足し（操作の表と PR 3 の自動テスト）、検証 2 の 5 行目と検証 3 の前置きで使う |
