# Review: 道具の棚（P-new-agent-catalog）の計画レビュー（Codex の差し戻しの後の Claude Code）

| 項目 | 値 |
|---|---|
| レビュー ID | agent-catalog-claude-plan-06-0f9b44c9 |
| 作成日時 | 2026-12-18 17:54 JST |
| レビュアー | Claude Code（general-purpose） |
| ブランチ | `docs/agent-catalog` |
| 対象版 | 0f9b44c935d7e36c5a2a58686a4580716fde5366 |
| 関連 PR | TBD |
| レビュー種別 | 計画 |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-new-agent-catalog | |

## 依頼

```text
計画レビューをしてください（Codex の差し戻しの後の Claude Code の計画レビュー。あなたは Plan を書いた本人とは別のレビュアーとして読む）。

- 作業ディレクトリ: /home/sdt_op/issuehub-agent-catalog（git worktree・ブランチ docs/agent-catalog）。このディレクトリの外には書き込まない。/home/sdt_op/issuehub（本体）と /home/sdt_op/ai_edu は読むだけ
- 手順と観点は /home/sdt_op/issuehub-agent-catalog/.claude/commands/issue-plan-review.md と .claude/rules/plan-review-workflow.md に従う
- 対象: outputs/plans/P-new-agent-catalog.md（AI エージェントの道具をプロジェクト横断で持ち・育て・評価して入れる仕組み）と、起票 outputs/issues/I-new-ai-hub-later-stages.md・I-new-catalog-snapshot.md・I-new-catalog-review4-nice.md
- 対象版: 0f9b44c935d7e36c5a2a58686a4580716fde5366
- 前回のレビュー: outputs/reviews/R-new5-agent-catalog-plan-review.md（Codex・NEEDS WORK・対象版 bd97503ce61c2495417e3e757e76cc9772f0cd27・BLOCKER 6・NICE-TO-HAVE 1）。その指摘への対応を確かめる。取り込む側の対応は同じファイルの末尾の「## 対応」と Plan の判断ログの最後の行。前回からの差分は git -C /home/sdt_op/issuehub-agent-catalog diff bd97503ce61c2495417e3e757e76cc9772f0cd27 0f9b44c935d7e36c5a2a58686a4580716fde5366 -- outputs で読める。それより前の Review は R-new〜R-new4（Claude Code。R-new4 は APPROVE で、NICE-TO-HAVE 8 件は I-new-catalog-review4-nice に起票済み）
- 材料: 棚卸しの結果 /home/sdt_op/commander-notes/agent-assets-inventory.md・outputs/plans/P-0001-extract-issueflow.md（とくに棚の画面のログインと users grant）・P-0002・P-0003・P-0004（写し）・I-0002・HANDOVER.md・CLAUDE.md・migrations/0002_writes.sql（users と user_grants）
- 論点 1〜7 は人が推奨のとおり決めた（2026-12-18・D68）。決定そのものは指摘しない
- とくに見てほしいこと: 1. R-new5 の BLOCKER 6 件が閉じたか 2. 直しで足した規則（共通の範囲の門・users grant を PR 1 で作る条件・tools new|delete の --as・kits propose の比較元を書き出しの時点の中身にすること・--format files・検証 0 の Codex の参照・検証 2 と 3 の前提・写しの固定改訂）が新しく食い違いや抜け道を作っていないか 3. 検証の期待が 1 つに決まるか。前回までに閉じた所と起票済みの 8 件を蒸し返さず、BLOCKER は実装や検証が進められなくなるもの・人の門が破れるものに絞る
- 保存先: outputs/reviews/R-new6-agent-catalog-plan-review.md（新しく作る。outputs/reviews/_template.md の形。ヘッダ: レビュアー「Claude Code（general-purpose）」・ブランチ docs/agent-catalog・対象版は上の 40 桁・レビュー種別 計画・作成日時は今の JST。## 系譜 に | 対象 | P-new-agent-catalog | |。## 依頼 にはこの依頼文の全文を ```text のフェンスで入れる。仮の名前のまま、番号は振らない）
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
| 最終判定 | APPROVE | R-new5 の BLOCKER 6 件と N1 は閉じた。直しで足した規則に、実装や検証を止めるもの・人の門を破るものは無い |
| Plan 判定 | APPROVE | BLOCKER 0・NICE-TO-HAVE 5 |
| 実装判定 | N/A | 計画レビュー |
| 記録整理 | FOLLOW-UP | 写しからの戻しの文と、操作の表・PR 1 の試験の並びの細部（下の NICE-TO-HAVE） |

## R-new5 の指摘の閉じ方

| 指摘 | 閉じたか | 確かめたこと |
|---|---|---|
| B1 範囲の門 | 閉じた | 人の門（Plan 139 行）が `共通` の道具の作成と削除を状態によらず門に入れ、範囲の変更は前か後が `共通` のもの（`共通` から限定を含む）と限定の名前の変更を入れた。143 行で、エージェントと素の token が作れる・消せるのは `候補`・`試用` かつ `プロジェクト限定` だけになり、`共通` の `候補`・`試用` の本文の編集は門の外として区別した。PR 1 の試験（270 行）が素の token と代理の token の両方から 403 で何も残らないことを見る。取り込み（156 行）は `プロジェクト限定` で作るので、エージェントの token での `tools import` は門に当たらない |
| B2 grant と人の入口 | 閉じた | `users`・`user_grants` の表は main の `migrations/0002_writes.sql` にあり、`users grant|revoke` のコマンドは main に無い（`cmd/`・`internal/` に無い）ことを確かめた。147 行が「PR 1 を切る時点の main に無ければ PR 1 で P-0001 の決めた形（P-0001 688 行。forge の API で名前を ID に引く）のまま作る」とし、forge の API の口は main の `internal/forge` にある。管理のコマンドに `tools new|delete` の `--as` が入り（145 行）、人の成功の試験は PR 1 が管理のコマンド、PR 4 がブラウザ（280 行）に分かれた |
| B3 `kits propose` の比較元 | 閉じた | 164 行が控えの構成の ID・世代・版と固定改訂から書き出した時点の中身を作り直し、作り直せなければ止まるとし、`tools import --kit` の比較元（今の固定改訂と今の値）と分けた。控えの中身（185 行）に構成の世代・版があり、作り直しの材料がそろう。PR 3 の試験（277 行）に、書き出しの後の `kit-value` と別の行の手直しを組み合わせた試験と、作り直せないときに止まる試験がある |
| B4 検証 0 の後の形と Codex の参照 | 閉じた | 実装計画の冒頭（265 行）が、検証 0 の後・PR 3 の前に検証 1・2・4 の形と比べる相手を決めて計画レビューを取り直すとし、192 行の書き直し先に検証 1 が入った。検証 0（297 行）に、clean な作業ツリーで Codex がスキルから `.claude/commands/` の正本まで読めるかと、読めないときの決め方（正本はファイルで書き出す）がある |
| B5 検証 2・3 の前提 | 閉じた | 検証 2 の 4 行目（320 行）は起動する道具を依存の整理の後に選んで判断ログに書く形になり、`code-reviewer` が `scripts/test-history-audit.mjs`（issuehub に無い）を指すことも本文が認めた。検証 3 の前置き（326 行）が、検証 2 の worktree で `refactor-cleaner` を 1 行変えて `kits propose` を流し、候補の ID と元の改訂を控える。`refactor-cleaner` の本文（ai_edu の 243759e4 と issuehub で同じ）は `npx` と `docs/DELETION_LOG.md`（作るファイル。相対リンクではない）を書くだけで、依存の整理で外れる理由が無く、「入れている構成の数は 2」の前提は崩れない |
| B6 写しと固定改訂 | 閉じた | 260 行とリスク表（351 行）に、写しから戻した構成は最新でない改訂を固定していると書き出せない（`kits render` が欠けた改訂を出して止まる）ことと、日次のバックアップからは戻ることを書き、PR 3 の試験（277 行）に固定した改訂が DB に無い構成が止まる試験がある。I-new-catalog-snapshot に固定改訂を写しに入れるかの申し送りが足された |
| N1 リスク表の状態 | 閉じた | リスク表（347 行）が `試用` にそろった |

## 指摘事項

| 重大度 | ファイル / 領域 | 指摘 | 推奨修正 |
|---|---|---|---|
| [NICE-TO-HAVE] N1 | [Plan 164 行・260 行](../plans/P-new-agent-catalog.md#L164) の `kits propose` と写し | B3 の直しで `kits propose` は控えの世代が今の世代と違えば止まる。P-0004 の PR 6 の試験（P-0004 77 行）では、`backups restore` と `restore-snapshot` のどちらも新しい世代を振る。そのため 260 行の「開いた改訂の候補は `kits propose` を流し直せば作り直せる」は、どちらの戻し方の後も成り立たない。さらに、戻す前に書き出したリポジトリに手直しが残っていると、`kits propose` は世代で止まり、`kits render` は手直しで止まり、`--take-over` は手直しを上書きする。手直しを送る道が本文に無い | 260 行を「戻した後は控えの世代が合わないので `kits propose` は止まる。手直しは `tools propose <T-ID> --from <ファイル>` で送り、`kits render --take-over` で書き出し直して控えを今の世代にする」のように、実際に通る手順に直す（世代が違っても版と改訂が残る日次のバックアップの後に限って作り直しを許すかは、PR 3 の前に決める） |
| [NICE-TO-HAVE] N2 | [Plan 270 行](../plans/P-new-agent-catalog.md#L270) の PR 1 の人の門の試験 | `--as` を付けた管理のコマンドで通る試験に `accept` があるが、改訂の候補（`tool_proposals`・`proposal-accept`）は PR 2 で作るので PR 1 では試せない。同じ段落に「`--as` の人が `grant` されていなければ止まる」が 2 回ある | PR 1 の一覧から `accept` を外し、PR 2 の試験（275 行）に「`--as` を付けた `tools accept|reject` は通る」を足す。重なった句を 1 つにする |
| [NICE-TO-HAVE] N3 | [Plan 223 行](../plans/P-new-agent-catalog.md#L223) の操作の口とコマンドの表 | B2 の直しで、人の門の節（145 行）と PR 1（267 行）に `tools delete` と `tools new|delete ... --as` が入ったが、表の 1 行目は `tools new` に `--as` が無く、`tools delete` も無い | 表の 1 行目を `tools new|delete <project> ... [--as <forge>:<名前>]` にし、`--as` は門に当たる作成と削除だけが要ることを添える |
| [NICE-TO-HAVE] N4 | [Plan 297 行](../plans/P-new-agent-catalog.md#L297) の検証 0 の 6 行目 | 検証 0 は PR 3 の前（手で作ったプラグインで行う）なのに、作業ツリーを「プラグインの形で書き出して commit したもの」と書いていて、`kits render` で書き出すと読める | 「手で作ったプラグインの形（スキルが指すコマンドをプラグインに入れたもの）を commit した clean な作業ツリー」と書く |
| [NICE-TO-HAVE] N5 | [Plan 351 行](../plans/P-new-agent-catalog.md#L351) のリスク表の写し | 「写しで戻すときは、書き出す前に構成を最新の改訂に上げる」は、`廃止` の道具には使えない（167 行。`廃止` の道具は構成の固定を変えられず、外すことだけができる）。最新でない改訂の `廃止` の道具を固定した構成は、写しから戻すと外すしかない | 対応の欄に「`廃止` の道具は外す」を足す（I-new-catalog-snapshot の決め方の材料にもなる） |

## 妥当性レビュー

- 直しで足した規則のうち、人の門（B1）は前後の文書を比べる判定のまま範囲の両向きと削除を足しただけで、口ごとの抜け道は増えていない。`tools import` が `プロジェクト限定` で作る・候補の `状態` と `範囲` を使わない（162 行）・`proposal-accept` は人だけ、の組み合わせで、エージェントが `共通` か `採用` の道具を生む経路は無い
- `users grant|revoke` を PR 1 で作る条件（B2）は、P-0001 の決めた形（コンテナの中・forge の API で ID に引く・引けなければ止まる）のままで、P-0001 の PR 5 と二重に作らない書き方になっている。`tools` は forge なしのプロジェクトだが、P-0001 は「プロジェクトの forge と違う forge の人にも書かせられる」としており、`grant` の前提と食い違わない
- `kits propose` の比較元（B3）は、P-0001 の「読んだ版を世代と組で照合する」考え方と同じで、書き出しの後の値の変更を差に入れない。戻した後の扱いだけが本文と合っていない（N1）
- `--format files`（B4）は、検証 0 の後に b のまま進めて検証 1 の照合を残すときだけ PR 3 に入れる条件付きの規則で、計画レビューを取り直す前提に置かれている。今の版で期待が 2 つに割れることは無い
- 検証の期待: 検証 2 の 1・2 行目は、issuehub に hooks が無い（棚卸し）ので `--yes` が無くても止まる所と通る所が 1 つに決まる。検証 2 の 5 行目（`coding-style` の手直しを採ると ai_edu の構成に版の遅れ 1）・検証 3 の 1〜3 行目（構成の数 2 → 3・ログアウトで入らない・3 方向で合わせて wanonwan に版の遅れ 1）も 1 つに決まる。検証 3 の前置きで `refactor-cleaner` を `採用` にする書き込みが、前の改訂を固定した構成で 422 になりうる読み方は I-new-catalog-review4-nice の 6 で起票済みなので、ここでは数えない
- P-0001 の決定（DB だけが正本・番号はサーバ・検査はサーバの中・forge に書かない・AI を内包しない）との食い違いは、今回の差分にも無い

## 過去事例からの教訓

- P-0004 は `backups restore` と `restore-snapshot` のどちらでも新しい世代を振り、前の世代の `base` を 409 にする（P-0004 77 行・95 行）。控えに世代を持たせた B3 の直しは同じ線に乗るが、その結果として戻した後に控えが使えなくなることまで本文に書く必要がある（N1）
- P-0001 は `users` を PR 3 の migration（0002）に入れ、コマンドは使う PR に任せた（P-0001 判断ログ 2026-12-08）。この Plan の PR 1 が「main に無ければ作る」とする書き方はこの分け方に合う

## 検証

- [x] 対象 Plan を全文読み、`git diff --word-diff` で bd97503c から 0f9b44c9 までの本文の差を R-new5 の「対応」と突き合わせた
- [x] 起票 3 件（I-new-ai-hub-later-stages・I-new-catalog-snapshot・I-new-catalog-review4-nice）を読み、起票済みの 8 件と重ねていないことを確かめた
- [x] P-0001 の「棚の画面」のログインと `users grant`、`migrations/0002_writes.sql` の `users`・`user_grants`、main の `cmd/`・`internal/` に `users grant` のコマンドが無いことと `internal/forge` があることを確かめた
- [x] P-0004 の写しと復元（新しい世代を振ること）を読んだ
- [x] `refactor-cleaner` と `code-reviewer` の本文（issuehub と ai_edu の 243759e4）で、検証 2・3 の前提を確かめた
- [x] 撤回された Plan との被りは無い

## フォローアップ

- [ ] N1〜N5 は NICE-TO-HAVE。取り込むか、見送るなら取り込む側が起票する（APPROVE の後に本文を変えたら計画レビューを取り直す）

APPROVE

## 対応

取り込む側（Plan の作成者・Claude Code）が書く。NICE-TO-HAVE 5 件はすべて見送り、I-new-catalog-review6-nice に起票した（APPROVE の後に本文を変えると計画レビューを取り直すため。各 PR に着手する前に決めて Plan に書く）。Plan の判断ログに起票の ID を書いた。
