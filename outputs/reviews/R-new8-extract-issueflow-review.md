# Review: 課題の記録を issuehub の DB だけで持つ Plan（計画レビュー・Codex の 35 回目のレビュー）

| 項目 | 値 |
|---|---|
| レビュー ID | extract-issueflow-codex-review-35-8162a0e5 |
| 作成日時 | 2026-12-08 16:41 JST |
| レビュアー | Codex |
| レビュー種別 | 計画 |
| ブランチ | `feature/extract-issueflow-pr3` |
| 対象版 | 8162a0e5515d08d0bc8b6ac0c759a3da6175ae08 |
| 関連 PR | TBD |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0001 | v35。前回 v34（NEEDS WORK）の B1〜B4 を直した版 |

## 依頼

計画レビューをしてください。

- 作業ディレクトリは issuehub のリポジトリで、レビュー対象のブランチ feature/extract-issueflow-pr3 をチェックアウトしています
- 手順と観点は .claude/commands/issue-plan-review.md に従ってください（ai_edu から写したルールです。ai_edu の構成（pnpm verify・apps/web・Gitea・develop など）を指す箇所は、このリポジトリ（GitHub・基準のブランチ main）に読み替えてください）
- 対象: outputs/plans/P-0001-extract-issueflow.md
- 前回のレビューは outputs/reviews/R-new7-extract-issueflow-review.md（Codex の v34・NEEDS WORK・対象版 1b1a6d81ba4534b2d92c606d75e90aeb42a37dde）です。その指摘（B1〜B4）への対応が十分か、対応で新しい穴ができていないかを確かめてください。取り込む側の対応は同じファイルの末尾の「対応」の節と、Plan の判断ログの計画レビュー v34 の行にあります。前回の対象版からの差分は git diff 1b1a6d81ba4534b2d92c606d75e90aeb42a37dde 8162a0e5515d08d0bc8b6ac0c759a3da6175ae08 -- outputs/plans で見られます。PR 2 の実装は main にあります（internal/・cmd/issuehub・migrations/）。ai_edu の記録はこのリポジトリの隣の ../ai_edu にあります（読むだけ）
- 保存先: outputs/reviews/R-new8-extract-issueflow-review.md（この依頼文を書いた下書きです。`## 依頼` は残し、判定と指摘を同じファイルに書いてください。仮の名前のまま、番号は振らないでください）
- 対象版: 8162a0e5515d08d0bc8b6ac0c759a3da6175ae08
- 同じ対象・同じ対象版・同じ種類で、レビュアー欄が Codex の判定付き Review が既にあれば、レビューし直さずに「済み · <既存 Review のパス> · <verdict>」と返し、保存先にも同じ判定を書いてください（判定の表を同じ値で埋め、指摘の欄に「既存 Review <ID> を再利用」、末尾の verdict も同じ値）。レビュアー欄が別の製品（Claude Code など）の Review は、同じ対象版でも済みにせずレビューしてください
- Review はこの保存先のファイルに判定を書いて完了です（「済み」も同じ）。チャットへの返答だけでは完了になりません。最後に保存先に判定があることを確かめてください
- Review のレビュアー欄は Codex と書いてください
- 指摘には下のレビュー方針の [BLOCKER] / [NICE-TO-HAVE] を付け、ファイルの末尾に verdict を 1 行で書いてください
- 書いてよいのは保存先の Review ファイル（下書き）だけです。ほかのファイルは変更・作成・削除しないでください。git の commit もしないでください
- コマンドからのネットワークは使えません。PR の画面や GitHub の API ではなく、手元のブランチを見てください

前回（v34・NEEDS WORK）からの変更（すべて反映。見送りなし）:
1. B1: 書き込みの 2 で、ロックを取った後に token と権限が今の世代のプロジェクトに対して有効かを同じトランザクションで確かめ直す。PR 3 の自動テストに、ロックの前で待たせた base なしの書き込みを drop と取り込み直しの後に再開して 401 になることを足した
2. B2: 検証 1d の書き出しの比較を outputs/ と generation を除いた manifest.json に分け、6 行目と最後の行の GET も generation を除いて比べ、generation が復元のたびに変わることを見る
3. B3: 復元で世代が変わる自動テストを PR 3 から PR 6 へ移した
4. B4: 検証 1a はヘッダの表の ステータス・状態 の行を Select-String で選ぶ

特に見てほしい点: 前回の指摘が解消したか。対応で新しい食い違いができていないか（PowerShell のコマンドが実際に動くか）。BLOCKER は、実装や切り替えが実際に止まる・誤った結果になるものに絞ってください。

レビュー方針:
- 指摘は [BLOCKER] / [NICE-TO-HAVE] にラベル分けすること。
- [BLOCKER] がなければ verdict は APPROVE。[NICE-TO-HAVE] のみで差し戻さない。
- 現行スタック（Go の標準の HTTP サーバ / PostgreSQL と pgvector / Garage / React と TypeScript の SPA / @ai-education/ui）は変えない前提。
  代替ライブラリや全面的な作り直しは指摘しない（レビューのスコープを絞るための線引きで、これらの設計を優遇する意味ではない）。
- 当 PR で変更されていない既存コードの bad practice は指摘しない。
- Review file 末尾に verdict (APPROVE / NEEDS WORK / BLOCKED) を 1 行で明示すること。

## 判定

| 項目 | 判定 | スコープ / 意味 |
|---|---|---|
| 最終判定 | NEEDS WORK | PR 3 の自動テストの依存先を実装順に合わせる必要がある |
| Plan 判定 | NEEDS WORK | v34 の B3 に関連する復元テストが PR 3 に残っている |
| 実装判定 | N/A | 計画レビュー |
| 記録整理 | OK | 対象版、前回の対応、判断ログを照合済み |

## 指摘事項

| 重大度 | Plan 内位置 | 指摘 | 推奨修正 |
|---|---|---|---|
| [BLOCKER] B1 | [PR 3 の自動テスト](../plans/P-0001-extract-issueflow.md#L590)・[PR 3b の実装範囲](../plans/P-0001-extract-issueflow.md#L591)・[PR 6 の実装範囲](../plans/P-0001-extract-issueflow.md#L615) | 世代変更の復元テストは PR 6 に移ったが、PR 3 には「写しからの復元で番号と版と人の値が続く」という合格条件が残っている。PR 3 の migration が「履歴なしの上限」を持っていても、写しを読み込む処理は PR 6 まで無いため、PR 3 だけでこの条件は満たせない。同じ行の凍結競合の MCP 経由のテストも、MCP を実装する PR 3b を先に必要とする。 | 実際に写しから戻すテスト一式を PR 6 に置く。PR 3 に履歴なしの読み出しや Review 更新のテストを置くなら、DB の fixture で復元後相当の状態を作ると明記する。凍結競合は PR 3 で REST と操作の口を確認し、MCP 経由の確認は PR 3b に置く。 |
| [NICE-TO-HAVE] N1 | [検証 1d の manifest 比較](../plans/P-0001-extract-issueflow.md#L752) | Windows PowerShell 5.1 の `Get-Content` は BOM のないファイルを既定で ANSI として読む。Go の書き出しは BOM のない UTF-8 なので、非 ASCII の値があると比較前に文字が変わりうる。また `Compare-Object` は既定で大文字と小文字を区別しない。 | 両方のファイルを `Get-Content -Raw -Encoding UTF8` で読み、`Compare-Object -CaseSensitive` で比較する。世代を比較する前に双方に値があることも確かめる。 |
| [NICE-TO-HAVE] N2 | [検証 1a のヘッダ確認](../plans/P-0001-extract-issueflow.md#L645) | 対象の 3 件では最初の一致がヘッダにある。検索は本文全体に対して行うため、ヘッダの行が欠けて本文の別の表にだけ同名の行があれば拾ってしまう。 | 比較対象を最初のヘッダ表に限定し、その表に対象キーが無ければ不合格とする。 |

## 前回の指摘への対応

| v34 の指摘 | 確認結果 |
|---|---|
| B1 | 解消。書き込みの手順 2 でロック取得後の同一トランザクション内に認可の再確認を置いた。PR 3 のテストは認証後・ロック取得前で待たせた `base` なしの作成と操作を再開し、401 と新世代の版・記録が変わらないことを確認する。[書き込み](../plans/P-0001-extract-issueflow.md#L299)・[PR 3](../plans/P-0001-extract-issueflow.md#L590) |
| B2 | 解消。書き出しは `outputs/` と manifest を個別に照合する。初回復元後の 2 プロジェクトの GET と最後の `ai-edu-copy` の GET も世代以外を比較し、最後の世代が復元前と初回復元後の双方と異なることを確認する。[検証 1d の初回復元と比較](../plans/P-0001-extract-issueflow.md#L751)・[再復元](../plans/P-0001-extract-issueflow.md#L760) |
| B3 | 一部解消。二つの復元経路で世代が変わり、旧世代の `base` が 409 になる確認は PR 6 に移った。PR 3 に残った復元テストの依存は今回の B1 に記載した。[PR 6 の自動テスト](../plans/P-0001-extract-issueflow.md#L616) |
| B4 | 対象の記録で解消。ai_edu の `243759e4` では、指定の検索が選ぶ P-0012 の 14 行目が `❌ 撤回`、I-0005 の 6 行目が `やらない`。P-0001 の 5 行目も指定のパターンに一致する。[検証 1a](../plans/P-0001-extract-issueflow.md#L645) |

## 妥当性レビュー

- DB を正本にする範囲、取り込み時の番号の維持、切り替え前の照合とマージ後の切り戻しは明記されている。PR 3 の migration と管理コマンドの範囲も判定できる。[記録の持ち方](../plans/P-0001-extract-issueflow.md#L204)・[切り替え手順](../plans/P-0001-extract-issueflow.md#L531)・[PR 3](../plans/P-0001-extract-issueflow.md#L583)

## 過去事例からの教訓

- ai_edu の `243759e4` では P-0440 が進捗と F-0732 の対応を持ち、設計と手順を issuehub の P-0001 に委ねている。DB の外部向け公開を撤回した P-0012 とも整合し、Plan は PostgreSQL のポートを公開せず、issuehub の入口を社内 LAN に限る。[記録の持ち方](../plans/P-0001-extract-issueflow.md#L568)・[構成](../plans/P-0001-extract-issueflow.md#L169)・[論点 2](../plans/P-0001-extract-issueflow.md#L961)

## 検証

- HEAD と作業ツリーの Plan は指定版と一致した。作業ツリーとローカルの Git 履歴に同じ対象・対象版・種類の判定付き Codex Review は見つからなかった。v34 の Review の対応欄、Plan の判断ログ、版間の差分を照合し、対象差分の `git diff --check` は通った。
- ローカルの `main` は PR 2 のマージ前だったため、PR #4 のマージを含むローカルの `origin/main`（`a681e186`）を参照した。対象版との `internal/`・`cmd/issuehub/`・`migrations/` の差分は空だった。[書き出しの実装](../../internal/store/export.go#L77)・[読む API](../../internal/api/api.go#L203)
- ai_edu の Git オブジェクトから検証 1a の対象を選び、同じ正規表現で一致行を確認した。Windows PowerShell 5.1 はこの環境に無いため、PowerShell の確認は静的照合に限る。Compose と復元の通し検証は未実施。

## フォローアップ

- [ ] PR 3・PR 3b・PR 6 の合格条件を、それぞれの PR で利用できる機能に合わせる。

NEEDS WORK

## 対応

取り込む側（Claude Code）の対応。すべて反映した（見送りなし）。

- B1: PR 3 の自動テストを PR 3 で作るものだけにそろえた。写しから戻した後の状態（「履歴なしの上限」を持つ記録と、履歴なしの改訂を指す依頼中の Review）は DB の fixture で作り、履歴なしの読み出し（410・404）・Review の対象版を変えない更新・上限が広がらないことを確かめる。実際に写しから戻して番号と版と人の値が続く通しのテストは PR 6 に移した。凍結の判定の直後で待たせた書き込みは、PR 3 では REST と操作の口、MCP は PR 3b の自動テストに置いた
- N1: 検証 1d の `manifest.json` は `Get-Content -Raw -Encoding UTF8` で読み、`Compare-Object -CaseSensitive` で比べ、`generation` がどちらも空でないことも見る
- N2: 検証 1a の 4・5 行目は、`[regex]::Match($b, '(?m)^(?:\|[^\n]*\n)+').Value` で本文の最初の表（ヘッダの表）だけを取り出してから `ステータス`・`状態` の行を探し、出なければ不具合にする。H1 と表の間に引用の段落がある P-0012 を含め、ai_edu の 243759e4 の対象の 3 本（P-0012・I-0005・P-0001）で同じ正規表現がヘッダの行を 1 行だけ選ぶことを Python で確かめた
