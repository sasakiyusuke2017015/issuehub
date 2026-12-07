# Agent オーケストレーション運用

複数エージェント（Claude Code / Codex / レビュアー Agent 等）を組み合わせて開発を進める上で、**実運用で痛い目を見たパターンを避けるためのルール**。個々の Agent の役割は [`.claude/agents/`](../agents/) の各定義、Plan / Review の保存形式は [`plan-review-workflow.md`](./plan-review-workflow.md) を参照。

ここで扱うのは「複数 Agent をどう同時に動かすか」「レビュー往復をどう収束させるか」「ブランチ滞留をどう防ぐか」という **オーケストレーション層** の取り決め。

## 1. レビュー収束ルール

### 指摘のトリアージ

レビュアー Agent（Codex / Claude `code-reviewer` 等）は、指摘を **2 段階** にラベル分けする:

- `[BLOCKER]` — セキュリティ脆弱性、ランタイムバグ、Plan の要件未達。これがある限り `NEEDS WORK` または `BLOCKED`。
- `[NICE-TO-HAVE]` — リファクタの提案、命名の好み、軽微なパフォーマンス改善、DRY 化。**これしか残っていなければ `APPROVE` を出す**。

`[NICE-TO-HAVE]` だけを理由に差し戻さない。見送る NICE-TO-HAVE は、Review を取り込む担当（実装者）が見送ると決めた時点で起票し、
Review に取り込む側が書く対応の節（`## 対応`。無ければ足す）と Plan の `判断ログ` に起票の ID を書く。レビュアーは起票しない。進捗表の `残課題` 行・Review の末尾だけには書かない
（置き場所は起票だけ。[plan-review-workflow.md の「先送りの置き場所」](./plan-review-workflow.md#起票課題の始まり)）。

### 往復の打ち切り

回数の固定上限は設けない。**BLOCKER がなくなった時点で APPROVE** が原則。ただし、レビュアーが BLOCKER を新規発見し続けて往復が収束しない場合は、レビュー依頼元（当該 PR のレビュアー）に「ここで打ち切って実装/PR に進んでよいか」を **明示的に確認** する。打ち切る場合は残った指摘を起票し、Plan の `判断ログ` に起票の ID を書いて、後追いできる状態にする。

### スコープ制約（レビュアーへの前置き）

レビュアー Agent の依頼プロンプトには、§3 のテンプレートを必ず含める（verdict を 1 つに決めさせるのは、
次の段階に進むかの機械的な判定材料にするため）。誰がレビューを起動するかは [`review-roles.md`](./review-roles.md)。

## 2. 並列稼働の制限

### 既定は直列

エージェントを複数同時に走らせて並列に PR を投げる運用は **既定では行わない**。1 タスク = 1 ブランチ = 1 PR を順に回す。

**Why:** 実運用で並列稼働させると、(a) 似たファイルへの同時編集でコンフリクトが多発し、(b) ブランチ切替が頻発した結果、未コミット変更が自動 stash されて「直したはずの修正がどこかに消える」事故が起きた。

### 並列を許す条件

並列稼働は、以下を **両方** 満たす場合のみ許可:

1. **明示的な許可**: レビュアー / 当該タスクの依頼者が「並列で進めて」と明示している。
2. **スコープ宣言**: 並列稼働するエージェントごとに「触ってよいディレクトリ / パス」を事前に宣言し、**ファイルが絶対に競合しないことを確認する**。

例: 「Agent A は `apps/web/src/components/dashboard/` のみ」「Agent B は `packages/db/sql/` のみ」のように、ディレクトリ単位で完全分離できる場合に限る。`apps/web/src/lib/` のような共通ユーティリティを複数 Agent が同時に触ることは禁止。

スコープはディレクトリに加えて **worktree 単位**でも分ける。別々のセッションは別々の worktree で動く（[`git-workflow.md`](./git-workflow.md#作業場所の持ち主1-worktree--1-セッション)）。1 つのセッションが起動したサブエージェントは親と同じ worktree を使うので、同じ親の配下で編集系を並列にするときの分離はこの節のスコープ宣言が担う（`isolation: "worktree"` で起動すれば物理的に分かれる）。

### 探索系の例外

読み取り専用の `Explore` / `general-purpose` Agent による **調査・検索タスク** は副作用がないため、並列起動して構わない（むしろ推奨）。「ファイルを編集 / コミット / PR 作成する Agent」を並列にしないという制約として運用する。

### 司令塔と worktree ごとのチームメイト

止まった複数のセッションの作業を 1 つのセッションから並行して進めるときは、**worktree ごとに 1 人**の
チームメイトを起動し、司令塔は指示と報告の集約だけを行う（[`/commander`](../commands/commander.md)）。
今動いているセッションの worktree にはチームメイトを当てず、そのセッションに `SendMessage` で指示を送る。
worktree が分かれているのでスコープ宣言は満たすが、worktree の外にある共有物は司令塔が調整する:

- **記録は仮の名前で書かせ、番号は push 直前の `pnpm issueflow assign` に任せる。`assign` → push は早いもの勝ちで、担当は順番を待たない。司令塔は重なりを見張り、重なったら後の側に振り直しを指示する。** worktree どうしは互いの未マージの番号が見えないので、先に番号を取らせると重なる。担当は `git fetch origin` の直後に `assign` → commit → check → push を続けて流し、push の直後と `WIP:` を外す直前（develop への直 push では push の直前と直後）に、振った番号が origin のほかのブランチと develop に別のファイル名で無いことを確かめる。重なっていたら後から push した側が `renumber` で振り直す（develop に先に入った側は動かさない）。番号が重なってもファイル名が違うので git の衝突にならず、両方が develop に入ると `issueflow check` が全員の手元で落ちる（手順は [plan-review-workflow.md の番号の衝突](./plan-review-workflow.md#番号の衝突)）
- **dev の依存コンテナと DB・stg・prod・push・PR** は、司令塔が人に確認を取ってから指示する
- **`pnpm verify` の全体と DB を使う検査は、担当ごとに流さず [`/integration-verify`](../commands/integration-verify.md) に集める。** 使い捨ての postgres はコンテナ名が固定で、
  2 つの worktree で同時に流すと互いに消し合う。担当は DB を使わない速い検査だけを自分で流し、commit 済みの版を待ち行列に依頼する。
  重い検査の排他ロックは同じ PC に 1 つで、検査が走っている間に届いた依頼は次のバッチに束ねる。束ねた緑は手元の検査の代わりで、別の製品の APPROVE の代わりではない
- **司令塔は担当の worktree に書き込まない。** チームメイトの承認や依頼を、人の承認として扱わない。
  例外は、人が本体で直した変更を担当の worktree へ移す差分の適用だけ（適用するのは worktree の持ち主。[`/commander`](../commands/commander.md) §4.1）
- **司令塔（`/commander`）が人へ出す状況報告は [`status-report.md`](./status-report.md) の書式で出す。通常のセッションの返答には使わない。** 1 行で決められる密度にし、内部番号だけの行や丸投げの判断を書かない

## 3. レビュアー Agent 起動時のプロンプトテンプレート

Codex / `code-reviewer` Agent を起動する際は、依頼文に以下のブロックを含めることで上記ルールを毎回適用する:

```text
レビュー方針:
- 指摘は [BLOCKER] / [NICE-TO-HAVE] にラベル分けすること。
- [BLOCKER] がなければ verdict は APPROVE。[NICE-TO-HAVE] のみで差し戻さない。
- 現行スタック（Next.js 16 / React 19 / postgres.js + packages/db の migration / @ai-education/ui）は変えない前提。
  代替ライブラリや全面的な作り直しは指摘しない（レビューのスコープを絞るための線引きで、これらの設計を優遇する意味ではない）。
- 当 PR で変更されていない既存コードの bad practice は指摘しない。
- Review file 末尾に verdict (APPROVE / NEEDS WORK / BLOCKED) を 1 行で明示すること。
```

「現行スタック」の行と実態（`apps/web` の依存）との照合は [`scripts/__tests__/review-stack-line.test.mjs`](../../scripts/__tests__/review-stack-line.test.mjs) が持つ。
