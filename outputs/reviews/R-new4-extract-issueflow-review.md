# Review: 課題の記録を issuehub の DB だけで持つ Plan（計画レビュー・Codex の 21 回目のレビュー）

| 項目 | 値 |
|---|---|
| レビュー ID | extract-issueflow-codex-review-21-46641419 |
| 作成日時 | 2026-12-07 22:24 JST |
| レビュアー | Codex |
| ブランチ | `docs/extract-issueflow` |
| 対象版 | 466414192b1ab4a6ac0f3b9c0ff390e9f7907872 |
| 関連 PR | TBD |
| レビュー種別 | 計画 |
| 対象行 | 計画 v21 |
| 取得元 | ローカルの `docs/extract-issueflow` |
| 対象Plan SHA256 | `938d3f37687200104f7b5f8c3942fffcc7d32c60c057f8917eaf4c7e7bcd36a0` |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0001 | v21。前回 v20（NEEDS WORK）の B1〜B5 と N1・N2 の反映を見る |

## 依頼

計画レビューをしてください。

- 作業ディレクトリは issuehub のリポジトリで、レビュー対象のブランチ docs/extract-issueflow をチェックアウトしています
- 手順と観点は .claude/commands/issue-plan-review.md に従ってください（ai_edu から写したルールです。ai_edu の構成を指す箇所は、このリポジトリに読み替えてください）
- 対象: outputs/plans/P-0001-extract-issueflow.md（回収する起票は outputs/issues/I-0001-extract-issueflow.md、フローは outputs/flows/F-0001-extract-issueflow.md）
- 前回のレビューは outputs/reviews/R-new3-extract-issueflow-review.md（v20・NEEDS WORK・対象版 8665857e63fbe549652ae08085ee1fbbc761a6ee）です。その指摘（B1〜B5 と N1・N2）への対応が十分か、対応で新しい穴ができていないかを確かめてください。取り込む側の対応は同じファイルの末尾の「対応」の節と Plan の判断ログの最後の行にあります。前回の対象版からの差分は git diff 8665857e63fbe549652ae08085ee1fbbc761a6ee 466414192b1ab4a6ac0f3b9c0ff390e9f7907872 -- outputs で見られます
- 元の Plan（P-0247・P-0302・P-0332 など、表 4 の行）と ai_edu の P-0440・F-0732 は ai_edu の記録で、このリポジトリの隣の ../ai_edu の outputs/ にあります
- 保存先: outputs/reviews/R-new4-extract-issueflow-review.md（この依頼文を書いた下書きです。`## 依頼` は残し、判定と指摘を同じファイルに書いてください。仮の名前のまま、番号は振らないでください）
- 対象版: 466414192b1ab4a6ac0f3b9c0ff390e9f7907872
- 同じ対象・同じ対象版・同じ種類で、レビュアー欄が Codex の判定付き Review が既にあれば、レビューし直さずに「済み · <既存 Review のパス> · <verdict>」と返し、保存先にも同じ判定を書いてください（判定の表を同じ値で埋め、指摘の欄に「既存 Review <ID> を再利用」、末尾の verdict も同じ値）。レビュアー欄が別の製品（Claude Code など）の Review は、同じ対象版でも済みにせずレビューしてください
- Review はこの保存先のファイルに判定を書いて完了です（「済み」も同じ）。チャットへの返答だけでは完了になりません。最後に保存先に判定があることを確かめてください
- Review のレビュアー欄は Codex と書いてください
- 指摘には下のレビュー方針の [BLOCKER] / [NICE-TO-HAVE] を付け、ファイルの末尾に verdict を 1 行で書いてください
- 書いてよいのは保存先の Review ファイル（下書き）だけです。ほかのファイルは変更・作成・削除しないでください。git の commit もしないでください
- コマンドからのネットワークは使えません。PR の画面や Gitea の API ではなく、手元のブランチを見てください

前回（v20・NEEDS WORK）からの変更（B1〜B5 と N1・N2 をすべて反映した。見送りなし）: B1 は new R で作った Review だけが依頼中の印を持ち、印のある Review だけをレビュー待ちに出す形にし、1g の 11 行目で取り込んだ判定の無い Review と並べて確かめる。B2 は 3b の 12 行目の前に今の改訂で計画の承認を揃える操作を足した。B3 は F-0732 と F-0001 の起票の対応に担当が確認を書く工程を足し、3a の 5 行目と 3b の 13 行目で状態を見る。B4 は切り替えの 3 では担当だけに grant と token を付け、ほかの人は 6 で付け、途中で止めるときの戻し先を書いた。B5 は 1c の Plan が 1e の確認待ちの起票を回収して同じフローに入る形にした。

特に見てほしい点: 前回の B1〜B5 が解消したか。対応で新しい食い違い（行番号の参照・前提と手順の不一致）ができていないか。BLOCKER は、実装や切り替えが実際に止まる・誤った結果になるものに絞ってください。

レビュー方針:
- 指摘は [BLOCKER] / [NICE-TO-HAVE] にラベル分けすること。
- [BLOCKER] がなければ verdict は APPROVE。[NICE-TO-HAVE] のみで差し戻さない。
- 現行スタック（Next.js 16 / React 19 / postgres.js + packages/db の migration / @ai-education/ui）は変えない前提。
  代替ライブラリや全面的な作り直しは指摘しない（レビューのスコープを絞るための線引きで、これらの設計を優遇する意味ではない）。
- 当 PR で変更されていない既存コードの bad practice は指摘しない。
- Review file 末尾に verdict (APPROVE / NEEDS WORK / BLOCKED) を 1 行で明示すること。

## 判定

| 項目 | 判定 | スコープ / 意味 |
|---|---|---|
| 最終判定 | NEEDS WORK | 保留中のレビュー依頼を復元できるようにし、棚の検証データとフローの完了確認の順序を修正してから実装へ進む |
| Plan 判定 | NEEDS WORK | 復元時の仕様と検証 1c・3b の成立条件に修正が必要 |
| 実装判定 | N/A | 計画レビュー |
| 記録整理 | FOLLOW-UP | 参照する手順番号と検証の前提に補足が必要 |

## 指摘事項

| 重大度 | Plan 内位置 | 指摘 | 推奨修正 |
|---|---|---|---|
| [BLOCKER] B1 | レビュー待ちの下書き、取り込みと書き出し、検証 1d | `restore-snapshot` が復元するのは issuehub 自身が書き出した写しだが、git からの `import` と同じく全 Review の `review_open` を外す。たとえば判定のない依頼を `new R` で作ってから写しを取ると、復元後は同じ Review の本文と ID があっても `turn` とフロー詳細から依頼が消える。計画行がすでに `承認` の場合、計画行からも依頼を見つけられない。1d は復元後に新しい下書きを作るため、この消失を検出しない。 [復元](../plans/P-0001-extract-issueflow.md#L331) · [掲載規則](../plans/P-0001-extract-issueflow.md#L368) · [検証 1d](../plans/P-0001-extract-issueflow.md#L676) | git からの取り込みでは印を付けない。issuehub の写しでは印を manifest に保存して復元する。既存の未判定の依頼と取り込んだ未判定の Review を復元前後で照合し、同じ依頼だけが待ちに出ることを確かめる。 |
| [BLOCKER] B2 | 検証 1c の前提と 19 行目、レビュー待ちの下書き | `回収` で棚の Plan は 1e のフローに入る。一方、1c の前提は下書きも `board.json` と一緒に汎用 `POST /changesets` で作る。依頼中の印を付ける入口は `new R` と MCP の `create_record` に限られているため、フローの線に Review があっても 19 行目のレビュー待ち欄には出ず、「依頼文をコピー」を押せない。 [fixture の送信](../plans/P-0001-extract-issueflow.md#L624) · [19 行目](../plans/P-0001-extract-issueflow.md#L647) · [掲載規則](../plans/P-0001-extract-issueflow.md#L368) | fixture で Plan をフローに入れた後、作った Plan の ID と改訂で `new R` を使って 3 行の依頼を登録する。前提の確認は線への掲載に加え、フロー詳細のレビュー待ちにその下書きの ID が出るところまで行う。 |
| [BLOCKER] B3 | 検証 3b の 13 行目、当て方の c1、PR 8 | 3b は切り替え後 1 週間以内に行い、13 行目で両フローの `解決済み` を求める。両方の c1 は PR 8 を実装の行として持ち、PR 8 は切り替えから 14 日後に行うため、その時点では c1 の実装が終端にならない。移植元の導出に F-0001 を渡し、起票の確認、計画の承認、全検証の `済み` と PR 8 以外のマージを揃えても `対応中` だった。 [検証の時期](../plans/P-0001-extract-issueflow.md#L824) · [13 行目](../plans/P-0001-extract-issueflow.md#L843) · [c1 の対応](../plans/P-0001-extract-issueflow.md#L1047) · [PR 8 の時期](../plans/P-0001-extract-issueflow.md#L484) | 初週の 3b では 1〜12 行の結果を記録して両 Plan の `検証 3b` を済みにし、c1 が PR 8 を待つことを確認する。PR 8 の状態を両 Plan に反映した後に、c1〜c4 の根拠と両フローの `解決済み` を確認する。 |
| [NICE-TO-HAVE] N1 | 検証 1c のログインの前提、検証 3a の前提 | 1c の「どちらも読むだけ」が指すプロジェクトが曖昧で、28 行目の GitHub での `trial` への起票と食い違って読める。3a の token は「4・5 行目」とあるが、8 行目の確認用起票を閉じる CLI 操作にも使う。切り替えの 5 ではブラウザ保存が公開前の確認なので、3a の表で 7 行目（旧棚停止）より後にある 8 行目の実施時点も明示すると順番を取り違えにくい。 [検証 1c](../plans/P-0001-extract-issueflow.md#L621) · [GitHub での起票](../plans/P-0001-extract-issueflow.md#L656) · [切り替え 5・6](../plans/P-0001-extract-issueflow.md#L467) · [検証 3a](../plans/P-0001-extract-issueflow.md#L810) | `ai-edu-copy` だけが両 forge で読み取り専用と書く。3a の 8 行目にも担当の token を指定し、8 行目の保存は切り替えの 5、旧棚停止の確認は 6 と対応づける。 |
| [NICE-TO-HAVE] N2 | 検証 2b の 7・8 行目、表 4 の P-0267 | 2b の 7 行目の「4 行目の起票」は、題名「上限の確認」の 6 行目を指す。8 行目の「6 行目の起票」は同じ起票を指しているので、7 行目も同じ ID に揃えると取り違えにくい。P-0267 の対応表の「3b の 5・6 行目で計画レビューを通す」は同一版の別製品の確認を指し、現行改訂の承認を揃えるのは追加した 12 行目の前半。 [検証 2b](../plans/P-0001-extract-issueflow.md#L802) · [P-0267 の対応](../plans/P-0001-extract-issueflow.md#L973) | 2b の直接 URL の起票を 6 行目の ID と明記し、表 4 の P-0267 では 5・6 行目を別製品のレビュー、12 行目を現行版の承認と完了の確認として参照する。 |

## Plan レビュー

| v20 の指摘 | v21 での確認 |
|---|---|
| B1 | git から取り込んだ旧 Review と新しい依頼を印で区別し、1g の 11 行目で並べて確認する対応は入った。issuehub 自身の写しの復元で依頼が消える点が今回の B1。 |
| B2 | 解消。3b の 6 行目で同じ対象版の別製品のレビューを保ち、12 行目の前半で現行改訂の Codex APPROVE と計画行の `承認` を確認してから、同じ起票を検証で閉じる。 |
| B3 | 起票の対応を担当が確認する工程と、3a の取り込み後の確認が入った。「当て方」の実施の対応は行 ID と役割の規則に沿う。両フローを閉じる確認の時期に今回の B3 が残る。 |
| B4 | 解消。切り替えの 3 では担当のみ、6 でほかの利用者に CLI とブラウザの書き込み権限を開く。PR 7 のマージ前は取り込み先を片付けて旧棚を再開し、マージ後の確認失敗は凍結・書き出しを使う戻し方に接続した。 |
| B5 | Plan の `回収` と 1e の ID の引き継ぎでフローの所属は解消。依頼中の印と fixture の作成経路に今回の B2 が残る。 |
| N1 | 解消。P-0302 は stg の実ブラウザ、PR 5 の画面の試験、stg の HTTP 計測の分担を追える。P-0332 は間隔を空けた計測を省く理由と、同じ版での圧縮比較、保存後の board と catalog の確認を追える。 |
| N2 | ログインする手順番号、1b での `$W` への復帰、照会間隔を戻す 1e の 10 行目が揃った。読み取り専用の対象を明確にする点は今回の N1。 |

- I-0001 の最後の決定どおり、DB を正本とし、ai_edu のアプリ側を対象外にしている。起票・Plan・フローに共通の移行の完了条件があり、実装と検証を分けて追える。 [起票](../issues/I-0001-extract-issueflow.md) · [Plan のスコープ](../plans/P-0001-extract-issueflow.md#L76) · [完了条件](../flows/F-0001-extract-issueflow.md#L22)
- DB migration、API と認可、forge との照会、CI、stg 配備、切り替えと戻し方は計画に含まれる。判定の対象は上記の仕様と手順。 [構成](../plans/P-0001-extract-issueflow.md#L124) · [切り替え](../plans/P-0001-extract-issueflow.md#L440)

## 過去事例からの教訓

- P-0345 は判定を読めない旧 Review の混入を防ぎつつ、現役の下書きの依頼文と判定到着を扱った。旧記録と新しい依頼の区別は v21 の印で保てる。写しからの復元にも同じ区別が必要になる。 [P-0345 の判断ログ](../../../ai_edu/outputs/plans/P-0345-board-line-centric.md#L274)
- P-0012 は内部ネットワークで DB につなぐ構成が決まり PgBouncer を撤回した。P-0001 は DB と storage を compose の内側に置き、社内 LAN の入口からサービスを使う。 [P-0012 の撤回理由](../../../ai_edu/outputs/plans/P-0012-pgbouncer-tls-proxy.md#L221) · [P-0001 の構成](../plans/P-0001-extract-issueflow.md#L124)

## 検証

- [x] ローカルのブランチと対象 SHA、Plan 本文、起票・フロー、指定コミット間の `outputs/` の差分、前回 Review の「対応」と判断ログを照合した。同じ対象・対象版・種別の判定付き Codex Review は無かった。
- [x] 表 4 の該当する検証は隣の ai_edu の checkout `f49b00acbe06181d93af32c87173cc646c40d1ec`、P-0440・F-0732 は手元の `origin/develop` の `7395fcbdbde6fcf313b0997cf0ef3f9c1a572bc3` で確認した。当て方の適用後の形は Plan とフロー書式で照合した。洗い出しの `00dad423` と移設元の `fc634aee5` は手元で解決できなかった。
- [x] 移植元の `deriveFlowState` に F-0001 の起票の確認と全検証の `済み` を与え、PR 8 が `未着手` では `対応中`、`マージ済み` では `解決済み` になることをメモリ上で確認した。
- [x] 隣の ai_edu の issueflow で読み取り専用の `check --draft` を実行した。P-0001 の系譜の生成行に差分が出たため、同期は Review の取り込み時に必要。
- [x] 保存先の依頼文、レビュアー、対象版、判定表と末尾の判定を照合した。

実ブラウザ、forge、切り替えは実装後の検証に当たる。

## フォローアップ

- [ ] B1〜B3 を反映した版で計画レビューを取り直す。

NEEDS WORK
