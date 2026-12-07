# Review: issuehub の土台を作る Plan（計画レビュー・Codex の 6 回目のレビュー）

> この記録は ai_edu の記録から写した（2026-12-07）。番号を振り直した対応: ai_edu の P-0440 → P-0001・I-0757 → I-0001・F-0732 → F-0001・R-2347〜R-2354 → R-0001〜R-0008・ai_edu のブランチ docs/issuehub-ideal の Review（v9〜v17）→ R-0009〜R-0017。この対応に無い番号（P-0302・I-0016 など）は ai_edu の記録の番号。コードの中の `I-0001` などは書き方の例。

| 項目 | 値 |
|---|---|
| レビュー ID | extract-issueflow-codex-review-06-06c54737 |
| 作成日時 | 2026-12-06 18:08 JST |
| レビュアー | Codex |
| レビュー種別 | 計画 |
| ブランチ | `docs/extract-issueflow` |
| 対象版 | 06c54737e88973b19482af98bf1ec511b755e341 |
| 関連 PR | TBD |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0001 | v6。前回 R-0005（NEEDS WORK）の反映と、DB を記録の正本にする設計の変更を見る |

## 依頼

計画レビューをしてください。

- 作業ディレクトリはレビュー対象のブランチ docs/extract-issueflow をチェックアウトした worktree です
- 手順と観点は .claude/commands/issue-plan-review.md に従ってください
- 対象: outputs/plans/P-0001-extract-issueflow.md（回収する起票は outputs/issues/I-0001-extract-issueflow.md）
- 前回のレビューは outputs/reviews/R-0005-extract-issueflow-review.md（NEEDS WORK・対象版 c67825596914386765f44407f065bedd0b7f2f83）です。前回の B1〜B3・N1・N2 への対応が十分かも確かめてください。取り込む側の対応は同じファイルの末尾の「対応」の節と Plan の判断ログにあります。その後に人の判断で設計を大きく変えた（DB を記録の正本にする）ので、設計全体を見直してください。前回の対象版からの Plan の差分は git diff c67825596914386765f44407f065bedd0b7f2f83 06c54737e88973b19482af98bf1ec511b755e341 -- outputs/plans/P-0001-extract-issueflow.md で見られます
- 保存先: outputs/reviews/R-0006-extract-issueflow-review.md（この依頼文を書いた下書きです。`## 依頼` は残し、判定と指摘を同じファイルに書いてください。仮の名前のまま、番号は振らないでください）
- 対象版: 06c54737e88973b19482af98bf1ec511b755e341
- 同じ対象・同じ対象版・同じ種類で、レビュアー欄が Codex の判定付き Review が既にあれば、レビューし直さずに「済み · <既存 Review のパス> · <verdict>」と返し、保存先にも同じ判定を書いてください（判定の表を同じ値で埋め、指摘の欄に「既存 Review <ID> を再利用」、末尾の verdict も同じ値）。レビュアー欄が別の製品（Claude Code など）の Review は、同じ対象版でも済みにせずレビューしてください
- Review はこの保存先のファイルに判定を書いて完了です（「済み」も同じ）。チャットへの返答だけでは完了になりません。最後に保存先に判定があることを確かめてください
- Review のレビュアー欄は Codex と書いてください
- 指摘には下のレビュー方針の [BLOCKER] / [NICE-TO-HAVE] を付け、ファイルの末尾に verdict を 1 行で書いてください
- 書いてよいのは保存先の Review ファイル（下書き）だけです。ほかのファイルは変更・作成・削除しないでください。git の commit もしないでください
- コマンドからのネットワークは使えません。PR の画面や Gitea の API ではなく、手元のブランチを見てください

前回（v5・NEEDS WORK）からの変更:
1. v5 の B1〜B3・N1・N2 を反映した（取り込みの入力を基準ブランチの 1 つの commit の木にし、成功したときだけ sha を進める・埋め込みの拾い方と失敗した行の後回し・検証 1c の前提と合格の条件・PR 2 の人の確認・stg の中止の条件）。この反映を含む版（c6782559 の後の 6a497b03・c408b491）は未レビュー
2. 人の判断（2026-12-06 笹木さん）で、issuehub は最初から DB を記録の正本にする（論点 4 = b）。書き込み（記録の出し入れ）もこの Plan に入れる（論点 6）。これに合わせて設計を組み直した:
   - プロジェクトの持ち方を 2 つに分けた。hub = issuehub の DB が正本（書き込みの API で受け付ける）、gitea = リポジトリを読むだけで取り込む（v5 で決めた取り込みのまま）。ai_edu は gitea で登録する
   - hub の書き込みは、DB の記録を検査用の木（git の作業ツリーと、同じ volume の bare リポジトリを origin にしたもの）に書き出して issueflow assign（sync と check を含む）を当て、通ったものだけを 1 つの版（changesets）として 1 つのトランザクションで入れる。版の ID は issuehub が作る 40 桁の 16 進
   - 表を足した（changesets・files・file_revisions・api_tokens）。token は issuehub が発行し、DB にはハッシュだけ。書き込みは Bearer、base の不一致は 409、検査落ちは 422
   - コマンド（pull・status・push・issue create・log・show・token・import・rebuild・backup・restore）、Gitea のプロジェクトからの取り込み（ai-edu → ai-edu-trial）、作り直し、バックアップと復元を足した
   - 検証 1d（開発 PC の書き込み一式）を足し、検証 2a に書き込みとバックアップの 3 行を足した。PR 行を 5 本にした
3. 人の判断（同日）で、Evernote や Notion のように何でも放り込めるメモとしても使えるサービスを目指す。この Plan には最小の形として、木の notes/ の下に書式を問わない Markdown と添付を置き、検査を飛ばす速い道で入れ、記録と同じ検索に載せる設計を入れた（論点 10 = a で決定）
4. 論点 1・2・3・5・7・8・9・10 を推奨どおり（どれも a）に決めた（笹木さん）。論点の決定の欄・関門・それに合わせた文言だけを直した

人が決めたこと（レビューで覆さない前提）:
- サービスの土台を先に作り、issueflow の中身は徐々に移す。ai_edu のコードは変えない
- サービスの名前は issuehub とし、issueflow は改名しない
- ui は ai_edu に置いたままにする・owner は個人のまま
- issuehub は最初から DB と storage を持ち、ベクトルでの検索まで入れる。API とコマンドで出し入れできるようにする
- issuehub は最初から DB を記録の正本にする（論点 4 = b）。記録の出し入れをこの Plan に入れる（論点 6）
- プロジェクトごとに記録だけのリポジトリを人が作る案は採らない
- 何でも放り込めるメモとしても使えるサービスを目指す
- 論点 1・2・3・5・7・8・9・10 は推奨どおり（どれも a）に決まりました（笹木さん）。論点の表の決定の欄と判断ログにあります

とくに見てほしい観点:
- hub の書き込みの手順（ロック → base の確認 → 木を先頭の版にそろえる → 変更を当てる → issueflow assign → 変わったファイルを集める → 1 つのトランザクション → 木の commit と bare への push）が、issueflow 0.13.0 の実装（packages/issueflow/lib/outputs-assign.mjs・record-numbers.mjs・root.mjs・config.mjs・outputs-sync.mjs）で成り立つか。とくに、assign が origin/<baseBranch> と origin の全ブランチを照合する前提を、同じ volume の bare リポジトリで満たせるか。fetch の扱い・作業ツリーの汚れ・失敗したときに木を元に戻す方法・同時の書き込みで番号が重ならないこと・手順 7 の後に 8 が失敗したときの回復に穴がないか
- 「DB が正本」と言える設計になっているか。DB に入るものと検査用の木・導出した表の関係（どれが正本でどれが作り直せるか）が、設計・リスク・検証で揃っているか。版の ID の作り方と、Review の対象版の検査（40 桁の形だけ）の関係に問題がないか
- メモの速い道（notes/ だけの変更は検査を飛ばす）が、検査の要る記録を通してしまう経路を持たないか。notes/ と outputs/ の両方を含む変更・パスの正規化・番号（N- の連番）の振り方に穴がないか。メモを記録と同じ records に入れる設計が、issueflow の記録の数え方（catalog・件数の比較）と食い違わないか
- token の認証（発行・ハッシュ・取り消し・read と write・gitea のプロジェクトへの 403）と、Gitea には書かないこと（3 重に止める）が食い違っていないか。GET 以外の拒否の例外が書き込みの口だけに絞れているか
- バックアップと復元（同じサーバの中・14 日分・manifest・空の DB へ戻す・rebuild）で、hub の記録を失わない設計になっているか。compose の down -v で消えることへの手当てが足りているか
- 前の版で「DB は写し」「書き込みは対象外」「正本は各リポジトリの Markdown」を前提にしていた記述が、Plan（目的・スコープ・設計・リスク・論点・この後の段・判断ログ・進捗）に残っていないか
- 検証 1a → 1b → 1c → 1d → 2a → 2b を上から順に実行して、途中で状態が食い違わないか（とくに検証 1c の DB の volume を消す行と、hub のプロジェクトの状態）。検証 1d と検証 2a に足した行の手順が、plan-review-workflow.md の「検証の手順」「検証の書き方」の書式に合い、手順だけを読んで人が実行できるか。期待の結果が 1 つに決まっているか。token の値を記録に残さない手順になっているか
- 進捗表（PR 行 5 本・検証行 6 本・参照・人の確認）が規約に合っているか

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
| 最終判定 | NEEDS WORK | B1〜B7 を計画に反映してから再レビューする |
| Plan 判定 | NEEDS WORK | DB 正本化の方針は成立するが、検査・復旧・メモの識別・検証に不足がある |
| 実装判定 | N/A | issuehub の実装レビューではない |
| 記録整理 | FOLLOW-UP | N1・N2。履歴として残す旧判断は現行の方針と区別する |

## 指摘事項

| 重大度 | ファイル / 領域 | 指摘 | 推奨修正 |
|---|---|---|---|
| [BLOCKER] B1 | [Plan:299](../plans/P-0001-extract-issueflow.md#L299) 書き込み 5・実装計画 5 | `assign` の成功だけでは検査済みにならない。0.13.0 の outputs-assign.mjs:323（ai_edu の `packages/issueflow/lib/outputs-assign.mjs#L323`） は、採番もフローの準備も無ければ `sync`・`check` を呼ばず 0 を返す。既存 Plan の進捗変更、既存 Review の対象版の破損、番号付きファイルの追加などがこの経路を通る。導出表を作る lib の呼び出しを、既定の `check` と同じ検査を実施する保証としては扱えない。 | 通常の書き込み・import・dryRun で、`assign` の後に明示的に `sync` と厳格な `check` を必ず実行する。採番不要の既存記録の更新について、生成行の更新と不正入力の 422・DB 不変を検証する。既存の issueflow の変更は必要ない。 |
| [BLOCKER] B2 | [Plan:290](../plans/P-0001-extract-issueflow.md#L290)、[Plan:298](../plans/P-0001-extract-issueflow.md#L298) 検査用 Git の構築と復旧 | 4 はファイルの中身だけを比較するが、7 の DB commit 後に 8 の Git commit/push が失敗しても、作業ファイルの中身は DB と一致する。その場合は次の 4 が再構築を選ばず、失敗した Git の状態が残る。bare や tracking ref が壊れた・失われた場合は `assign` の fetch が失敗し続ける。初期化・rebuild 時に bare の基準ブランチと `origin/<baseBranch>` をどう作るか、失敗後の未追跡ファイル・index をどう除くかも未定義。 | ロックを DB 反映後の Git 処理まで保持し、DB の先頭と「Git への反映完了版」を別に照合する。新しい木を DB から構築し、設定の base と一致するブランチを commit → bare に push → fetch して tracking ref を作り、完了してから置き換える手順を定義する。失敗・dryRun・timeout 後は子プロセスの終了を待って index と未追跡ファイルも復旧する。DB commit 後は成功を取り消さず、Git commit 失敗と push 失敗の両方で次の採番が通る検証を足す。 |
| [BLOCKER] B3 | [Plan:309](../plans/P-0001-extract-issueflow.md#L309)、[Plan:324](../plans/P-0001-extract-issueflow.md#L324) `notes/` の速い道と設定変更 | `issueflow.config.json` を書き換えられる一方、`outputsDir` と `notes/` の非重複を保証していない。config.mjs:39（ai_edu の `packages/issueflow/lib/config.mjs#L39`） は `outputsDir: notes` や `notes/records` を許す。この設定が入れば、記録の変更もすべて `notes/` の下となり、以後は検査を飛ばせる。`outputsDir` を空の別ディレクトリへ変更して既存記録を検査・導出対象から外す経路もある。パスの正規化だけでは防げない。 | hub の `outputsDir` を固定するか、変更を専用の検査付き操作に限定する。初期化・import・設定変更のすべてで、正規化後の記録置き場と `notes/` が互いを含まないこと、base が登録設定と一致することを確認する。速い道は正規化後の許可済みパスにだけ適用し、混在変更・設定変更・symlink・別表記のパスは通常検査または拒否にする自動テストを足す。 |
| [BLOCKER] B4 | [Plan:181](../plans/P-0001-extract-issueflow.md#L181)、[Plan:318](../plans/P-0001-extract-issueflow.md#L318)、[Plan:325](../plans/P-0001-extract-issueflow.md#L325) メモ ID と再構築 | メモのファイル名・本文には N-ID が無く、番号を持つ場所として挙がるのは作り直せる `records` だけ。N-1 の削除後の rebuild や、changesets から直接追加した Markdown の番号について、同じ ID・参照を再現する規則が無い。現存行の最大値で採番すると削除した番号を再利用し、走査順で振り直すと他のメモの ID が変わる。`files` だけから同じ導出表を作る要件を満たせない。 | N-ID とパスの対応・採番済みの最大値を正本に保持する形を決める（例: 名前に不変 ID を含める、または履歴付きの正本の対応表を持つ）。追加・更新・削除・rename と直接 push の扱いを決め、ロック内で採番する。N-1/N-2 作成 → N-1 削除 → 木と導出表を破棄 → rebuild → 新規追加、でも N-2 と参照が変わらず番号を再利用しないことを検証する。 |
| [BLOCKER] B5 | [Plan:338](../plans/P-0001-extract-issueflow.md#L338)、[Plan:343](../plans/P-0001-extract-issueflow.md#L343)、[Plan:432](../plans/P-0001-extract-issueflow.md#L432) バックアップの保存先 | バックアップも同じ compose の専用 named volume として並んでいる。通常の compose 管理 volume のままなら `down -v` は `issuehub-pg`・`issuehub-storage` とバックアップを一緒に消す。「先にバックアップを取る」という README の手当てだけでは、復元元が残らない。 | バックアップを `down -v` の削除対象から外す（external volume または compose 外のホストディレクトリなど。同じサーバのままでよい）。作成・権限・保持・削除の扱いと、停止・作り直しで残る範囲を明記する。使い捨ての環境で正本 volume を破棄しても manifest・dump・添付が残り、戻せることを確認する。 |
| [BLOCKER] B6 | [Plan:232](../plans/P-0001-extract-issueflow.md#L232)、[Plan:341](../plans/P-0001-extract-issueflow.md#L341)、[Plan:598](../plans/P-0001-extract-issueflow.md#L598) 復元の起動順 | restore は空の DB・バケットにだけ戻せるが、検証では両 volume を消して通常起動した後に restore する。通常起動は hub の初期版を DB に作り、gitea の取り込みで storage も埋めるため、restore の前提を自分で崩す。また復元後の rebuild は `trial` だけで、同じ backup に入る `ai-edu-trial` の扱いが手順と一致しない。 | 通常の初期化・取り込み・書き込みを動かさず、DB と storage だけを準備して one-shot の restore を行う復元モードとコマンドを定義する。「空」が schema/migration を許すかも明記する。復元した全 hub を rebuild してから通常起動し、版履歴・本文・画像・メモ ID/添付・token の取り消し状態を比較する。backup の manifest と dump・参照 blob の整合を検査し、失敗した復元先を通常起動しない手順にする。 |
| [BLOCKER] B7 | [Plan:532](../plans/P-0001-extract-issueflow.md#L532) 検証 1c、[Plan:561](../plans/P-0001-extract-issueflow.md#L561) 検証 1d | 手順を順に実行したときの状態と期待値が一致しない。1c は hub 2 件も設定済みなのに `/api/v1/projects` に「2 件とも最後の sha」を求める。1d は `verify-w` を取り消した後、`verify-big` を発行するだけで `ISSUEHUB_TOKEN` を切り替えず起票し、401 になる。`import` は「空でなければ止まる」のに、取り込み先には初期版がある。「同じ POST」は最初の `-o NUL` を残すため broken のエラー本文も観測できない。DB 件数を比較する ai-edu の catalog は未マージ PR を重ねるので、基準だけの DB と常に等しいとは限らない。 | 1c の登録件数と持ち方ごとの期待値を修正し、DB 件数は同じ固定 sha の入力と比較する。import の「配布物だけの初期状態は受入可」という条件を設計と検証で一致させる。1d の各 POST の本文・base 更新・ヘッダ・本文を残す出力方法を具体化し、`verify-big` を変数に捕捉して CLI の token を切り替える。token は標準出力を変数へ捕捉し、記録・チャットへ貼らない旨を 2a にも明記する。B6 の復元を含め、1a → 1b → 1c → 1d → 2a → 2b の前提を通して見直す。 |
| [NICE-TO-HAVE] N1 | [Plan:305](../plans/P-0001-extract-issueflow.md#L305) 版の ID | 40 桁の形は issueflow の対象版検査を通るが、対象の存在や内容を証明する検査ではない。hash の入力の直列化と削除の表現も未定義で、プロジェクトを識別する項目が無い。 | プロジェクト・親・追加/更新/削除・正規化パス・ハッシュ・時刻等の直列化を決める。hub の対象版は changeset、gitea は commit として区別し、存在しない版の show は 404 とする。形の検査の通過を対象版の実在確認と混同しない。 |
| [NICE-TO-HAVE] N2 | [Plan:262](../plans/P-0001-extract-issueflow.md#L262)、[Plan:653](../plans/P-0001-extract-issueflow.md#L653)、[Plan:690](../plans/P-0001-extract-issueflow.md#L690) 記述の適用範囲 | 「records から attachments までどちらも issueflow lib の結果」は note・言及・任意添付には当てはまらない。「token の scope は読むだけ」は Gitea 用に限定されておらず、論点 2 の説明に「書き込みを開けるときに認証を入れる」が残る。判断ログには、後続行で変更済みの論点 7・10 をまだ人が決めるという表現もある。 | note の導出は issuehub の処理と明記し、種類表と添付 API の「画像」をメモの任意添付まで揃える。件数は note を含む全件と issueflow catalog の対象を区別する。token のリスクは Gitea 用と hub 用を明記し、現行の説明を確定した論点に揃える。旧判断そのものは履歴として残す。 |

## Plan レビュー

- 人が決めた DB 正本化・書き込み・メモ・論点の選択、issuehub の名前、ui/owner、ai_edu を変えずに段階移行する方針を前提にレビューした。方針の撤回やスタックの変更は求めない。
- `hub` の `changesets`・`files`・`file_revisions` と storage を正本、検査用 Git と導出表を作り直せるものとする分離は妥当。DB transaction で親版・履歴・現在ファイル・導出表・先頭をまとめる方針も合う。ただし再構築で失ってはいけない N-ID の置き場と、Git/復元の復旧手順は B2・B4・B6。
- 同じ volume の bare origin は静的には利用可能。record-numbers.mjs:100（ai_edu の `packages/issueflow/lib/record-numbers.mjs#L100`） はホストや URL scheme を制限せず、fetch 後に `refs/remotes/origin/<baseBranch>` と origin 全ブランチの tree を読む。初期 commit/push と fetch refspec を正しく用意すれば前提を満たせる。別の Gitea リポジトリを人が作る必要はない。実機での Registry 版確認は実装計画 5 の関門に残す。
- root.mjs（ai_edu の `packages/issueflow/lib/root.mjs`） は最も近い Git 境界内で根を探す。CLI を各 work の cwd で別プロセスとして実行すれば適用できる。outputs-sync.mjs:81（ai_edu の `packages/issueflow/lib/outputs-sync.mjs#L81`） は import 時に根と設定を保持するので、同一プロセスで cwd だけを切り替えて `main` を再利用しない。書き換えた設定は新しいプロセスで読む。
- 通常の番号はプロジェクト全体の書き込みを同じ advisory lock で直列化し、先頭の木と origin を準備してから assign すれば重複を避けられる。import・rebuild・メモ経路も同じロックに参加し、DB の transaction だけでロックを解放しない。番号付き既存記録の検査は B1。
- 書き込みの認証と Gitea の読み取り専用化は概念上矛盾しない。401（未認証・取り消し）と 403（権限/プロジェクト不一致）、ハッシュだけの保存、コンテナ内だけの発行/取り消し、3 本の POST の明示的な例外、棚への GET 以外の拒否がある。read token は公開 GET の認証に必須ではなく、write を持たない token として扱える。生成値の強度・ログのマスク・権限照合の実装品質はコードレビューで確認する。
- blob は履歴からも参照するため、DB commit 前に保存を完了し、既存キーを上書きせず、失敗した書き込みの未参照 blob と正本の履歴 blob を区別する必要がある。backup の manifest の版・件数は dump と同じ状態から取り、書き込み中の backup でも参照 blob が全部あることを確認する。別サーバへの backup は人の決定どおり次の段の前提とする。

### 前回 v5 の対応確認

| 指摘 | 確認結果 |
|---|---|
| B1 | 設計上の修正は十分。基準の commit S へ入力を固定し、HTTP の棚の応答を使わず、失敗時は内容と成功 sha を残し、成功 transaction 内でだけ sha を進める。未マージ PR の非取り込み・基準の更新・取得失敗・同じ入力での再構築が追加された。棚 catalog と DB の件数比較の期待値は今回 B7 で補正が必要 |
| B2 | 解消。公平な巡回・失敗行の後回し・30 秒の上限・1 件ずつの再試行・ハッシュ/モデル一致時だけの確定・要対応と reindex の解除があり、偽のサービスを使う自動テストも計画された |
| B3 | 元の指摘は反映済み。URL・モデル・次元、fixture の本文、push 後の sha 待ちが明記され、実モデルの特定順位を合格条件から外し、再開はベクトル検索の 200 で確認する。hub 追加後の件数と前提の整合は B7 |
| N1 | 解消。取り込みの設計を決定済みにし、PR 2 の参照に migration の人の確認を追加。今回の PR 4 の migration/認証と PR 5 の共有環境の確認もある |
| N2 | 解消。起動前の上限・残す空きの記録、一覧/再起動回数の控え、起動後の中止条件と issuehub だけを停止する手順がある |

取り込み側の [R-0005 の対応](R-0005-extract-issueflow-review.md#対応) と Plan の判断ログは上記に対応している。v5 の verdict を変更したものではなく、今回の対象版の設計を判定した。

### 検証と進捗

- PR 5 行・検証 6 行、行 ID の重複なし。検証はすべて担当と期限がある。外部リポジトリの PR を ai_edu の同番号へ誤照合しない参照形式と、PR URL・sha・コード Review を判断ログへ残す方針がある。PR 2・4・5 の人の確認も規約に合う。
- `parsePlan`・`parseStepSections`・`validatePlanSteps` を読み取り専用で実行し、手順の書式エラーは 0 件。列 0 のチェックボックス・期待結果の区切り・進捗行と見出しの対応は通る。ただしパーサは token の現在値や復元順の矛盾を検査しないため、実行可能性の合格にはならない。
- 1c で hub のユーザー記録をまだ入れない方針は、DB volume 破棄前の安全な順序として妥当。自動初期化した hub の版は消えるので、1d は再作成済みの初期状態から始めることを明記する。2a は別サーバの初期 trial を使うため、PC の trial の連番を引き継がない。
- 1c の「ai-edu に待ちが残る間に issuehub が完了する」は観測時点によって正常でも ai-edu が完了しうる。公平性は既知の遅延を入れた自動テストで固定し、手動検証は issuehub の処理完了を合格条件にすると安定する。1d の同時採番は自動テストの範囲で、手動の二つの checkout は base 衝突の検証である。
- 旧「DB は写し」「書き込みは対象外」は、現行の目的・スコープでは hub/gitea を分けて改められている。判断ログの旧決定は後続の変更行があるので削除不要。現行の曖昧な適用範囲だけ N2 とした。

### 過去事例からの教訓

- P-0289（ai_edu の `plans/P-0289-plan-board-stg.md`） の `read:user` 不足と同居 Gitea への接続の制約は、token の scope・connect・network・PC/stg 別の前提に反映されている。
- P-0330（ai_edu の `plans/P-0330-issueflow.md`） の publish 記録を参照。今回 Registry の実体は取得していないため、0.13.0 の一致を確認済みとはしない。
- 撤回された P-0337（ai_edu の `plans/P-0337-issueflow-decisions.md`） の「記録の正を git の外に置かない」は今回の人の決定で変更された前提。DB 正本化を覆す根拠には使わず、代わりに版の再現・バックアップ・復元で正本を守れるかを確認した。

## 実装レビュー

N/A。既存 issueflow は計画の実現可能性を照合するために読んだ。既存コードの bad practice や issuehub の未実装部分の品質を判定したものではない。

## 検証

- [x] `docs/extract-issueflow`・HEAD `06c54737e88973b19482af98bf1ec511b755e341` を確認。同対象版の検索結果は指定の下書きだけで、再利用できる判定付き Codex Review は無い。
- [x] 対象 Plan 全文・起票・前回 Review の指摘と対応・指定の c6782559 → 06c54737 の変更を照合。
- [x] CLAUDE.md、git-workflow、review-roles、plan-review-workflow、agent-orchestration、docs-style、evergreen、指定スキル/コマンドと製品ごとの読み替え、Review テンプレートを参照。
- [x] outputs-assign・record-numbers・root・config・outputs-sync・outputs-renumber と過去 Plan の関連箇所を静的に照合。
- [x] Plan の手順パーサと検査を読み取り専用で実行。PR 5 行・検証 6 行・書式エラー 0 件。
- [x] `git diff --quiet 06c54737e88973b19482af98bf1ec511b755e341 -- outputs/plans/P-0001-extract-issueflow.md packages/issueflow` で対象 Plan/照合コードに未 commit の差分が無いことを確認。
- ネットワーク・Registry 取得・Docker・DB・埋め込み・stg/ブラウザ検証は未実施。Git の復旧や restore の成功を実行で確認したものではない。
- 指定 Review 以外は変更せず、sync・assign・commit は実行しない。生成行の同期は取り込み担当が行う。

## フォローアップ

- [ ] B1〜B7 の検査・正本・復旧・検証を揃えて Plan の判断ログへ反映し、変更後の版で計画レビューを取り直す。
- [ ] N1・N2 の採否を対応節と判断ログに残す。見送る場合の起票は取り込み担当が行う。

NEEDS WORK

## 対応

取り込み: Claude Code（2026-12-06）。B1〜B7・N1・N2 はすべて Plan に反映した（見送りなし。起票なし）。中身は Plan の判断ログの 2026-12-06「計画レビュー v6（Codex・NEEDS WORK）の B1〜B7・N1・N2 を反映する」の行。
あわせて、検証 1a の「上の 2 行を…順でもう一度引く」の行で、操作の中の ` → ` が期待の区切りとして読まれていたのを直した。
