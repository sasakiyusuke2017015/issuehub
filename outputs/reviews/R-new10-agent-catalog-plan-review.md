# Review: 道具の棚（P-new-agent-catalog）の計画レビュー（R-new9 の取り込みの後の Claude Code）

| 項目 | 値 |
|---|---|
| レビュー ID | agent-catalog-claude-plan-09-1ebfb5f6 |
| 作成日時 | 2026-12-21 16:49 JST |
| レビュアー | Claude Code（general-purpose） |
| ブランチ | `docs/agent-catalog` |
| 対象版 | 1ebfb5f6603bc8e147ac3ae426e838647217469d |
| 関連 PR | TBD |
| レビュー種別 | 計画 |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-new-agent-catalog | |

## 依頼

```text
計画レビューをしてください（Claude Code の計画レビュー。あなたは Plan を書いた本人とは別のレビュアーとして読む）。

- 作業ディレクトリ: /home/sdt_op/issuehub-agent-catalog（git worktree・ブランチ docs/agent-catalog）。このディレクトリの外には書き込まない。/home/sdt_op/issuehub（本体）と /home/sdt_op/ai_edu は読むだけ（git fetch もしない）
- 手順と観点は /home/sdt_op/issuehub-agent-catalog/.claude/commands/issue-plan-review.md と .claude/rules/plan-review-workflow.md に従う
- 対象: outputs/plans/P-new-agent-catalog.md と、起票 outputs/issues/I-new-ai-hub-later-stages.md・I-new-catalog-snapshot.md・I-new-catalog-review4-nice.md・I-new-catalog-review6-nice.md
- 対象版: 1ebfb5f6603bc8e147ac3ae426e838647217469d（読む前に git -C /home/sdt_op/issuehub-agent-catalog rev-parse HEAD が同じことを確かめる）
- 前回のレビュー: outputs/reviews/R-new9-agent-catalog-plan-review.md（Claude Code・NEEDS WORK・対象版 3360a76ac3e2e821c7063c982e79b693a4c13972・BLOCKER 2・NICE-TO-HAVE 3）。取り込む側の対応は同じファイルの末尾の「## 対応」（総ざらいで直した所の表を含む）と Plan の判断ログの最後の行。前回からの差分は git -C /home/sdt_op/issuehub-agent-catalog diff 3360a76ac3e2e821c7063c982e79b693a4c13972 1ebfb5f6603bc8e147ac3ae426e838647217469d -- outputs で読める。その前は R-new8（Claude Code・NEEDS WORK）・R-new7（Codex 2 回目・NEEDS WORK）・R-new5（Codex 1 回目・NEEDS WORK）。R-new4・R-new6 は APPROVE で、NICE-TO-HAVE は I-new-catalog-review4-nice と I-new-catalog-review6-nice に起票済み
- 論点 1〜7 は人が推奨のとおり決めた（2026-12-18・D68）。決定そのものは指摘しない
- 差し戻しが続いている種類は「検証の手順を Plan 自身の決まりのとおりに流すと止まる（422・409・何も書かずに止まる）」と「検証の前提が実在のファイル・版と合っていない」。必ず次をしてほしい: 検証 0〜4 の各手順を 1 つずつ、Plan の本文の決まり（状態の表・範囲・採用の条件・検査・人の門・取り込みと改訂の候補の作り方・3 方向の合わせ・kit-pin の制限・書き出しの決まり（依存・控えに無いファイル・--take-over・symlink・--yes）・設定への登録）に照らして、書いたとおりに流すと通るか、期待が 1 つに決まるかを確かめる。実物と突き合わせる: ai_edu の 243759e436bc24d33ae9e8c77b81473a525732f9（git -C /home/sdt_op/ai_edu ls-tree と show で読む）・issuehub の origin/main 21516d5fccb4113a98a05eb34e5ec02c1730f7a1（git -C /home/sdt_op/issuehub-agent-catalog で読む）。たとえば検証 1 の 4 行目に書いた期待 A（5 つ）と期待 B（0 件）が実物と合うか、検証 2 の 5 行目の learn・update-docs が条件に当たるかを確かめる
- 見てほしいこと: 1. R-new9 の B1・B2 と NICE 3 件が閉じたか 2. 総ざらいの直し（取り込みが commit に無い道具を候補にせず「commit に無い」に出す・スキルの片方にだけあるファイル・変数の値を足す手順・検証 4 の手順 4 と 5）が新しく食い違いを作っていないか 3. 上の通しの確かめ。前回までに閉じた所と起票済みの 13 件を蒸し返さず、BLOCKER は実装や検証が進められなくなるもの・人の門が破れるものに絞る
- 保存先: outputs/reviews/R-new10-agent-catalog-plan-review.md（新しく作る。outputs/reviews/_template.md の形で、R-new9 のヘッダと節の並びを手本にする。ヘッダ: レビュー ID は agent-catalog-claude-plan-09-1ebfb5f6・レビュアー「Claude Code（general-purpose）」・ブランチ docs/agent-catalog・対象版は上の 40 桁・関連 PR TBD・レビュー種別 計画・作成日時は今の JST。## 系譜 に | 対象 | P-new-agent-catalog | |。## 依頼 にはこの依頼文の全文を ```text のフェンスで入れる。仮の名前のまま、番号は振らない）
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
| 最終判定 | APPROVE | 検証 0〜4 を本文の決まりに照らして 1 手順ずつ流した。書いたとおりに流して進めなくなる所と、人の門が破れる所は無かった |
| Plan 判定 | APPROVE | BLOCKER 0 件・NICE-TO-HAVE 4 件 |
| 実装判定 | N/A | 計画レビュー |
| 記録整理 | OK | 起票済みの 13 件は蒸し返していない |

## 指摘事項

照らした実物: ai_edu の `$AI` = `243759e436bc24d33ae9e8c77b81473a525732f9`、issuehub の `$IH` = `origin/main` の `21516d5fccb4113a98a05eb34e5ec02c1730f7a1`（今も同じ）。

| 重大度 | Plan 内位置 | 指摘 | 推奨修正 |
|---|---|---|---|
| [NICE-TO-HAVE] N1 | 検証 1 の前置き（306 行目）・主体 ID（133 行目） | 検証 1 は「`--for <自分> --agent claude-code` の token」と「`--as <自分>` の管理のコマンド」を使う。しかし、その前に `tools` へ自分を `users grant` する手順が無い。133 行目の決まりでは、grant されていない人の `--for` の token は作れず、`--as` も止まる。grant を書いているのは検証 3 の前置き（ブラウザのログイン）だけ。止まったときの理由ははっきり出て、grant すれば進むので BLOCKER にはしない | 検証 1 の前置きに、`tools` を作った直後に `users grant <forge>:<自分> tools` を流す、と書く（検証 2〜4 もこれを使う） |
| [NICE-TO-HAVE] N2 | 検証 2 の 5 行目（329 行目） | 「`learn`・`update-docs` が依存の整理の繰り返しによらず当たる」のうち、`update-docs` は本文で `.env.example` を読む（「Read .env.example」「Single source of truth: package.json and .env.example」）。`$IH` には `.env.example` が無い。検証 1 の 3 行目の決まり（道具でないファイルは `file` で書く）のとおりに書くと、`update-docs` は検証 2 の 1 行目で欠けに出て外れる。`learn` は、ほかの道具・リポジトリのファイル・script を指さず（書く先は `~/.claude/skills/learned/` でリポジトリの外）、どの読み方でも残る。条件で選び、0 本なら止める決まりもあるので、検証は進む | 例を `learn` だけにする。または `update-docs` に「`.env.example` を `file` で書けば外れる」と添える |
| [NICE-TO-HAVE] N3 | 設定への登録（204・206・208 行目）・PR 3 の自動テスト（283 行目） | `$AI` の `settings.json` の `UserPromptSubmit` と `SessionEnd` の組は `matcher` のキーを持たない（ほかのイベントは `startup\|resume` などを持つ）。`## 登録` の表には matcher の列があり、書き出しと引き取りは「イベントと matcher の同じ組」で探す。ただし、matcher が無い組の書き方と、`""` との区別が決まっていない。実装が無いことと `""` を別に扱うと、検証 4 の期待（`settings.json` は引き取られて変わらない）で、matcher が `""` の組が新しく足されて差分が出る。検証 1 の 3 行目は `settings.json` を比べないので、この時点では見つからない | 「設定への登録」に、matcher の無い組は表の matcher の欄を空（またはそれを示す印）で持ち、書き出しでは `matcher` のキーを持たない組と同じ組とみなし、組を作るときもキーを書かない、と書く。PR 3 の自動テストに「matcher の無い組への引き取りと追加」を足す |
| [NICE-TO-HAVE] N4 | 検証 4 の期待（352 行目） | 「依存の欠けで止まったら、`$AI7` 自身の欠けなので」とある。しかし、手順 3（`## 登録` に差のある道具を構成から外す）と手順 4（「commit に無い」道具を外す・「既にある」道具を入れない）でも、残った道具の `tool` の依存が欠けうる。`--allow-missing` で流し直す扱いと期待は変わらないので、言い方だけの問題 | 「`$AI7` 自身の欠けか、手順 3・4 で外した道具への依存なので」とする |

## 妥当性レビュー

| R-new9 の指摘 | 確かめた結果 |
|---|---|
| B1 検証 4 の `採用` と範囲 | 閉じた。手順 5 で、ほかの構成に入っている道具は `--as` で `範囲 = 共通` にしてから `採用` にし、`パック` が空の道具は `採用` にしない。118・119 行目と合う。期待は `試用` でも `採用` でも変わらないと書いてある。`採用` にしたときに、前の改訂を固定した構成が残る件は I-new-catalog-review4-nice の 6 なので扱わない |
| B2 検証 4 の `--take-over` | 閉じた。clean な `$AI7` の worktree で `--candidates --take-over --yes` を流す。控えが無いので、全部のファイルが「控えに無い」ものになり、同じなら引き取り、違えば（期待 D）上書きする。192 行目の決まりと合い、未 commit の変更が無いので止まらない。`--allow-missing` で流し直す前の 1 回目は何も書かないので、clean のまま |
| N1 検証 2 の例と依存の書き方 | 閉じた。検証 1 の 3 行目で `tool`・`file`・`script` の書き分けが決まった。例の `update-docs` だけは、この決まりのとおりに書くと外れる（N2） |
| N2 登録の差のある候補 | 閉じた（手順 3）。構成から外した hook の道具は控えに無いので、書き出しは `$AI7` の `settings.json` の項目に触らない |
| N3 固定する先の書き分け | 閉じた（343 行目） |

総ざらいで直した所:

- **「commit に無い」**（162 行目）: 検証 1 の 5 行目では、ai_edu の構成のうち `$IH` にパスの無い道具（フック 18・`lib` 11・コマンド 10・ルール 5）が「commit に無い」に出て、候補を作らない。`$IH` にある道具はフックでも MCP でもないので、`## 登録` の比較に当たらない（I-new-catalog-review4-nice の 5 にも当たらない）。検証 1 の 7 行目の構成は `$WW` にパスのある道具だけなので「commit に無い」は出ず、数の和と食い違わない。検証 4 の手順 4 もこの決まりで読める
- **スキルの片方にだけあるファイル**: `.claude/skills` の 3 つと `.agents/skills` の 3 つ（`issue-review/agents/openai.yaml` を含む 4 ファイル）は、`$AI` と `$IH` でファイルの組も中身も同じ。期待 A に入るスキルは無い
- **変数の値を足す手順**（323・344 行目）: 構成の値の検査は固定した改訂について読むので、合っている（検証 2 の前置きの理由「手順 1 で上げると 422」がこの読み方を前提にしている）。wanonwan の構成は検証 4 で上げないので、足さなくても止まらない。検証 3 の上げるボタンは `refactor-cleaner` だけを上げ、前置きで値を確かめている
- **検証 4 の手順 4・5**: P-0002 の PR 7 は `.mcp.json` に issuehub の MCP を足す（P-0002 の「変えるもの」）。この項目は手順 2 で新しい `mcp` の道具（`候補`・パックは空）になり、手順 4 で構成に入れ、手順 5 では `採用` にしない。書き出しでは同じ項目として引き取られ、期待と合う。token は環境変数から読むので、秘密らしい文字列の検査にも当たらない

通しの確かめ（実物と照らした所）:

- **検証 1 の 1 行目の数**: `$AI` は agents 10・commands 34・rules 20・`.claude/skills` 3・`.agents/skills` 3・hooks の直下 18・`hooks/lib` 11・`AGENTS.md` 1・`.mcp.json` 無し（0）。棚卸しの数（commands 44 など）とは違うが、期待は commit から数えるので食い違わない
- **期待 A・B**（312 行目）: `$IH` の 57 ファイルはどれも `$AI` に同じパスがあり（期待 B は 0 件）、CR を除いて比べて違うのは `cleanup`・`e2e`・`fix-until-green`・`verify`・`agent-orchestration` の 5 つ。Plan の書いたとおり
- **検査に止められないか**: `$AI` の道具の本文に、`{{var:`・`{{!var:` の文字、P-0001 の token の形（接頭辞 `ih_`。`internal/store/admin.go` の `tokenPrefix`）、`-----BEGIN` の行は無い（R-new9 の「対応」で確かめていなかった token の形も、今回確かめた）
- **登録**: `$AI` の 15 項目は、どれも `command: node` と `args` に hook の道具のパスを 1 つだけ持つ。どの道具にも当たらない項目は無い。`session-track.mjs` は 4 つのイベントに登録があり、1 つの道具が 4 行を持つ。同じイベント・matcher・`command`・`args` の重なりは無い。`session-claim.mjs` と `session-lookup.mjs` は登録の無い hook の道具になる（matcher の無い組は N3）
- **人の門**: 検証 1〜2 でエージェントの token が行う操作（`候補`・`試用` の `プロジェクト限定` の道具の作成・`試用` への変更・パックと本文の直し・構成の操作・候補の作成と `proposal-update`）は、どれも門に当たらない。門に当たる操作（候補を採る・断る・`共通`・`採用`）は、どの手順でも `--as` かブラウザで行う
- **3 方向の合わせ**: 検証 3 の 3 行目は、元の改訂から最新までの差がヘッダの `範囲`・`状態` の 2 行で、候補の差は `## ファイル` の 1 行。触れる行が違うので 409 にならない。検証 2 の 5 行目と検証 4 の手順 2 は、候補の元が最新なので合わせは要らない
- **検証 2 の 3 行目「控えに無いファイル 0 件」**: `$IH` の置き場のファイルは、どれも 1 行目で構成に入れた 56 の道具のもの。外した道具のファイルを `git rm` すれば残らない。フックの道具が入らないので、`settings.json` も書かれない
- **検証 2 の 2・3 行目の相対リンク**: 2 回目以降の書き出しでは、外した道具のファイルが worktree に残っている（控えに無いので消さない）。そのため、そのファイルへの相対リンクは欠けに出ない。3 行目の `git rm` の後にリンクの先が消えることは、3 行目の検索（消したパスの名前で探す）で拾える。手順は止まらない

P-0001 の決定（DB だけを正本・番号はサーバ・検査はサーバの中・forge に書かない・AI を内包しない）との食い違いは、今回の差分に無い。

## 過去事例からの教訓

- R-new9 の教訓（検証に門の操作や上書きを足すときは、本文の 422・止まる条件を並べて照らす）は、検証 4 の手順 5 と期待に反映された。今回の N3 は同じ種類の残り（本文の決まりが実物の形の一部（matcher の無い組）を想定していない）で、実物の `settings.json` を照らして見つけた。設定への登録の決まりを PR 3 で詰めるときは、`$AI` の `settings.json` の全部の形（matcher の有無・`args`・`onFailure`・`statusMessage`）を fixture にするとよい

## 検証

- [x] 読む前に `git rev-parse HEAD` が `1ebfb5f6603bc8e147ac3ae426e838647217469d` であることを確かめた。`origin/main` が `21516d5fccb4113a98a05eb34e5ec02c1730f7a1` であることも確かめた
- [x] 対象 Plan の全文と、R-new9（「対応」を含む）、前回の対象版からの差分を読んだ。起票 4 件を読み、起票済みの項目を指摘から外した
- [x] `$AI` と `$IH` の `.claude`・`.agents`・`AGENTS.md`・`.mcp.json` を `git ls-tree` で一覧にし、共通のパスの中身を CR を除いた SHA-256 で比べた（期待 A・B）
- [x] `$IH` の `learn`・`update-docs` の本文と、`$IH` の根のファイルの一覧・`package.json` を読んだ（N2）
- [x] `$AI` の `settings.json` の `hooks` の全項目を、イベント・matcher つきで一覧にした（N3・登録の重なり）
- [x] `$AI` の道具の本文から `{{var:`・`{{!var:`・`ih_` で始まる語・`-----BEGIN` の行を探した（無かった）
- [x] P-0002 の「変えるもの（PR 7）」の表を読み、置き場と `.mcp.json` の追加を照らした
- [ ] Claude Code のプラグインの動作・wanonwan の実物・`$AI7`・検証 0〜4 の実行は確かめていない
- [x] 撤回された Plan との重なりは無い（前回までと同じ）

## フォローアップ

- [ ] N1〜N4 は、本文で直すか起票する（APPROVE の後に本文を変えたら計画レビューを取り直す）

APPROVE

## 対応

取り込む側（Plan の作成者・Claude Code）が書く。NICE-TO-HAVE 4 件はすべて見送り、I-new-catalog-review10-nice に起票した（APPROVE の後に本文を変えると計画レビューを取り直すため。検証 1・検証 2・検証 4・PR 3 に着手する前に決めて Plan に書く）。Plan の判断ログに起票の ID を書いた。
