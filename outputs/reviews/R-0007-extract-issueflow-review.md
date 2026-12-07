# Review: issuehub の土台を作る Plan（計画レビュー・Codex の 7 回目のレビュー）

> この記録は ai_edu の記録から写した（2026-12-07）。番号を振り直した対応: ai_edu の P-0440 → P-0001・I-0757 → I-0001・F-0732 → F-0001・R-2347〜R-2354 → R-0001〜R-0008・ai_edu のブランチ docs/issuehub-ideal の Review（v9〜v17）→ R-0009〜R-0017。この対応に無い番号（P-0302・I-0016 など）は ai_edu の記録の番号。コードの中の `I-0001` などは書き方の例。

| 項目 | 値 |
|---|---|
| レビュー ID | extract-issueflow-codex-review-07-6ab82286 |
| 作成日時 | 2026-12-06 21:49 JST |
| レビュアー | Codex |
| レビュー種別 | 計画 |
| ブランチ | `docs/extract-issueflow` |
| 対象版 | 6ab82286019a4e370ae703f94f7dd8b458a2cdb9 |
| 関連 PR | TBD |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0001 | v7。前回 R-0006（NEEDS WORK）の B1〜B7・N1・N2 の反映を見る |

## 依頼

計画レビューをしてください。

- 作業ディレクトリはレビュー対象のブランチ docs/extract-issueflow をチェックアウトした worktree です
- 手順と観点は .claude/commands/issue-plan-review.md に従ってください
- 対象: outputs/plans/P-0001-extract-issueflow.md（回収する起票は outputs/issues/I-0001-extract-issueflow.md）
- 前回のレビューは outputs/reviews/R-0006-extract-issueflow-review.md（NEEDS WORK・対象版 06c54737e88973b19482af98bf1ec511b755e341）です。前回の B1〜B7・N1・N2 への対応が十分か、対応で新しい穴ができていないかを確かめてください。取り込む側の対応は同じファイルの末尾の「対応」の節と Plan の判断ログにあります。前回の対象版からの Plan の差分は git diff 06c54737e88973b19482af98bf1ec511b755e341 6ab82286019a4e370ae703f94f7dd8b458a2cdb9 -- outputs/plans/P-0001-extract-issueflow.md で見られます
- 保存先: outputs/reviews/R-0007-extract-issueflow-review.md（この依頼文を書いた下書きです。`## 依頼` は残し、判定と指摘を同じファイルに書いてください。仮の名前のまま、番号は振らないでください）
- 対象版: 6ab82286019a4e370ae703f94f7dd8b458a2cdb9
- 同じ対象・同じ対象版・同じ種類で、レビュアー欄が Codex の判定付き Review が既にあれば、レビューし直さずに「済み · <既存 Review のパス> · <verdict>」と返し、保存先にも同じ判定を書いてください（判定の表を同じ値で埋め、指摘の欄に「既存 Review <ID> を再利用」、末尾の verdict も同じ値）。レビュアー欄が別の製品（Claude Code など）の Review は、同じ対象版でも済みにせずレビューしてください
- Review はこの保存先のファイルに判定を書いて完了です（「済み」も同じ）。チャットへの返答だけでは完了になりません。最後に保存先に判定があることを確かめてください
- Review のレビュアー欄は Codex と書いてください
- 指摘には下のレビュー方針の [BLOCKER] / [NICE-TO-HAVE] を付け、ファイルの末尾に verdict を 1 行で書いてください
- 書いてよいのは保存先の Review ファイル（下書き）だけです。ほかのファイルは変更・作成・削除しないでください。git の commit もしないでください
- コマンドからのネットワークは使えません。PR の画面や Gitea の API ではなく、手元のブランチを見てください

前回（v6・NEEDS WORK）からの変更（v6 の指摘をすべて反映した。見送りなし）:
1. B1: hub の書き込みで、issueflow assign の後に sync と check（--draft なし）を別々のプロセスで必ず流す。仮の名前が無い変更でも検査を飛ばさない
2. B2: projects に tree_version（木に反映済みの版）を持つ。advisory lock は木の commit・bare への push・fetch・tree_version の更新まで放さない。木の作り直し（新しいディレクトリで init → commit → 新しい bare に push → fetch → 入れ替え）と、検査が落ちたときに木を元に戻す手順（子プロセスの終了を待って reset --hard と clean -fdx。戻せなければ tree_version を空にする）を決めた。DB に入った後の git の失敗は 201 を返し、次の書き込みが作り直す
3. B3: outputsDir を outputs、baseBranch を登録の base に固定。書けるパスは正規化した相対パスで outputs/・notes/・issueflow.config.json だけ。設定を含む変更は速い道に入れない
4. B4: メモの ID をファイル名（notes/N-<番号>-<slug>.md）に持たせ、番号の最大を projects.note_seq に持つ（下げない・使い回さない・サーバだけが振る。クライアントが振った N- は 422）
5. B5: バックアップの置き場をホストのディレクトリ（ISSUEHUB_BACKUP_DIR を /backup に bind mount）にし、down -v で消えないようにした
6. B6: 復元を、サーバを起動しない 1 回だけのコマンド（docker compose run --rm issuehub issuehub restore）にした。manifest と照らし、DB とバケットが空のときだけ戻す。戻した後に全 hub のプロジェクトを rebuild し、失敗の印があるとサーバは起動しない
7. B7: 検証 1c・1d を書き直した（件数は同じ commit の木と比べる・token は変数に入れて切り替える・POST は本文と状態コードの両方を見る・down -v からの restore・取り消した token が復元後も 401）
8. N1: 版の ID は、決まった順の JSON（project・parent・changes・author・time・message）の SHA-1 にした。存在しない版の指定は 404
9. N2: 表と token の説明の適用範囲を書き分けた
10. Codex の指摘とは別に、検証の手順の行で操作の中に「→」があり期待との区切りに読まれていた行を直した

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
- 書き込みの手順（1〜10）が issueflow 0.13.0 の実装（packages/issueflow/lib/outputs-assign.mjs・record-numbers.mjs・root.mjs・config.mjs・outputs-sync.mjs）で成り立つか。とくに tree_version の判定（先頭と同じで git status --porcelain --ignored が空ならそのまま使う）・木の作り直しで origin/<base> がそろうこと・元に戻す手順の後に木が先頭の版と一致すること・DB に入った後に git が失敗したときの回復
- 速い道（notes/ だけ）と通常の手順の分け方に、検査の要る記録・設定が速い道を通る経路が残っていないか。正規化（..・大文字小文字・区切り文字・symlink）とメモの番号（note_seq）に穴がないか
- バックアップと復元の手順（置き場・pg_dump と blob の整合・manifest を最後に置くこと・空の確かめ・rebuild・失敗の印）で、hub の記録を失う経路や、復元の途中でサーバが書き込む経路が残っていないか
- 版の ID の作り方で、同じ内容の 2 つの版が同じ ID になる・ID が衝突する経路がないか
- 検証 1a → 1b → 1c → 1d → 2a → 2b を上から順に実行して、途中で状態が食い違わないか。直した検証 1c・1d の手順が plan-review-workflow.md の「検証の手順」「検証の書き方」の書式に合い、手順だけを読んで人が実行できるか。期待の結果が 1 つに決まっているか。token の値を記録に残さない手順になっているか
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
| 最終判定 | NEEDS WORK | B1〜B4 の書き込み・採番・取り込みの手順を揃えてから実装へ進む |
| Plan 判定 | NEEDS WORK | 計画の実現可能性と正本の整合性に未解消点がある |
| 実装判定 | N/A | issuehub の実装の品質は今回の対象外 |
| 記録整理 | FOLLOW-UP | N1〜N3。生成行の同期は取り込み担当が行う |

## 指摘事項

| 重大度 | ファイル / 領域 | 指摘 | 推奨修正 |
|---|---|---|---|
| [BLOCKER] B1 | [Plan:300](../plans/P-0001-extract-issueflow.md#L300)、[Plan:305](../plans/P-0001-extract-issueflow.md#L305)、[Plan:347](../plans/P-0001-extract-issueflow.md#L347) メモの速い道 | 手順 4 は木に変更を当てずに 7 へ飛ぶが、7 は「木の変わったファイル」を収集する手順で、9 は共通で commit・push・fetch と `tree_version` の更新を行う。一方、メモの節は木に触らず `tree_version` を進めないとしている。手順 1〜10 のままではメモの変更を木の差分から取得できず、9 を通せば未反映の木を最新扱いする経路ができる。次の通常書き込みが古い木を再利用し、メモの導出や内容を失う原因になる。 | 速い道の 7 は、DB の先頭の `files` に正規化・採番後の変更を当てた結果から履歴と導出を作ると定義する。速い道は 9 を飛ばし、8 の確定後にロックを放して 10 へ進み、`tree_version` を更新しないことを共通手順に明記する。メモだけを連続追加した後、通常の起票・失敗・再試行・rebuild を行って、メモと履歴が残る自動テストを追加する。 |
| [BLOCKER] B2 | [Plan:300](../plans/P-0001-extract-issueflow.md#L300)、[Plan:344](../plans/P-0001-extract-issueflow.md#L344) N-ID の入口 | クライアントの番号付き新規ファイルを拒否する条件が「番号が `note_seq` 以下で、過去のどの版にも無いときだけ」で、任意の未来の番号、削除済み番号の再追加、既存番号を別 slug で追加する場合を拒否しない。「サーバだけが振る」「使い回さない」および実装計画 5 の一律 422 と矛盾する。また手順 4 では採番が notes だけの分岐内にあり、記録と新しい無番号メモの混在変更で採番する段が無い。issueflow の assign は N-ID を振らない。 | 新しいメモへの番号付きパスの持ち込みを原則すべて拒否する。既存メモの更新・削除と、同一 ID を保つ rename を、現在のパスと同一変更内の削除・追加の組から区別し、1 ID = 1 メモを保証する。メモの採番・検証は速い道への分岐前に共通で行う。未来番号・削除番号・同番号別 slug・混在追加・複数追加をテストする。 |
| [BLOCKER] B3 | [Plan:302](../plans/P-0001-extract-issueflow.md#L302)、[Plan:339](../plans/P-0001-extract-issueflow.md#L339) 自由なメモと issueflow assign | 「outputs の外だから issueflow の検査対象でない」は assign には成立しない。outputs-assign.mjs:317（ai_edu の `packages/issueflow/lib/outputs-assign.mjs#L317`） は textFiles（ai_edu の `packages/issueflow/lib/outputs-renumber.mjs#L113`） で木の追跡済み・未追跡のテキストを集め、159 行目以降（ai_edu の `packages/issueflow/lib/outputs-assign.mjs#L159`） は outputs 外の `.md` にも未解決の仮 ID を検査する。例えばメモ本文にコードで囲まない `I-new-unresolved` を保存すると、次の通常の起票で木にそのメモが現れ、assign が 422 で止まる。自由なメモの内容が課題の追加を妨げる。 | ai_edu と固定版 issueflow を変えずに、検査・採番へ渡す木またはファイル集合から自由なメモを隔離する方法を adapter の設計に定める。検査用の木の完全性・DB へ集める変更・参照の置換範囲もその方法に揃える。任意の仮 ID を本文に含むメモと `.md` 添付の後に、起票と既存記録の更新が通り、メモの本文が保存されることを検証する。 |
| [BLOCKER] B4 | [Plan:327](../plans/P-0001-extract-issueflow.md#L327)、[Plan:332](../plans/P-0001-extract-issueflow.md#L332)、[Plan:644](../plans/P-0001-extract-issueflow.md#L644) import の件数上限 | import は通常の 2〜10 と同じ手順で、配布物だけの状態へ全記録を「1 つの版」として入れるが、変更は 1 回 200 ファイル・本文 5MB までとされ、import の例外や別の上限が無い。約 4,000 本の ai_edu を取り込む検証 1d は、少なくともファイル数で上限を超え、仕様どおりなら成功しない。 | API の要求上限と、コンテナ内で行う import の上限を区別し、import の件数・総量・時間の許容値を定義する。同じロック・検査・単一版の原子性は維持する。200 本を超える実サイズ相当の import が成功し、失敗時は配布物の版のままである自動テストを追加する。 |
| [NICE-TO-HAVE] N1 | [Plan:311](../plans/P-0001-extract-issueflow.md#L311) 作り直した木の origin | 新しい bare に origin を向けた後で work と bare を移すため、origin の URL に一時ディレクトリの絶対パスを使うと入れ替え後に fetch が失敗する。入れ替え後の URL・refspec の不変条件がまだ明示されていない。 | 入れ替え後も解決できる相対 URL、または URL の更新を定め、最終配置で fetch と `origin/<base>` の一致を確かめる。実装計画 5 の関門と復旧テストは一時配置だけでなく入れ替え後まで行う。 |
| [NICE-TO-HAVE] N2 | [Plan:517](../plans/P-0001-extract-issueflow.md#L517)、[Plan:559](../plans/P-0001-extract-issueflow.md#L559)、[Plan:650](../plans/P-0001-extract-issueflow.md#L650) 検証の前提と復元の比較 | 1a は登録 2 件、1c は「登録は 1a と同じ」のまま hub 2 件を設定済みとして 4 件を期待する。追加の時点を明記すると上から実行しやすい。また復元後の比較は trial の 3 応答と添付だけで、同じ backup の `ai-edu-trial` の版・本文・`note_seq` は直接比較しない。 | 1c の開始時に hub 2 件を追加して再起動する操作と、`trial.base=main`・`ai-edu-trial.base=develop` を書く。復元前後で全 hub の先頭・版履歴・件数を比較し、復元した書き込み token と次のメモの番号も確認する。2a のホストで `ISSUEHUB_BACKUP_DIR` を使う際も、compose の .env の値をシェルに読み込む操作を書く。 |
| [NICE-TO-HAVE] N3 | [Plan:255](../plans/P-0001-extract-issueflow.md#L255)、[Plan:418](../plans/P-0001-extract-issueflow.md#L418) 種類表と添付 API | 前回 N2 の主要な適用範囲は修正されたが、records の種類の列挙に `note` が無く、添付の API はまだ「画像 1 枚」となっている。メモの任意添付の読み取りと表記が揃わない。 | 種類に `note` を足し、添付 API の説明を画像と任意添付に揃える。 |

## Plan レビュー

- 人が決めたサービス先行・DB 正本・検索とメモ・名前と owner・ui の置き場・ai_edu を変えない方針は維持する。別のライブラリや全面的な作り直しは求めない。
- 同じ対象・版・種類の判定付き Codex Review は無かった。対象版の検索結果は指定の下書きだけだったため、今回レビューした。

### 前回 v6 の対応確認

| 指摘 | 確認結果 |
|---|---|
| B1 | 解消。手順 6 が assign の後に sync・check を独立したプロセスで必ず実行する。仮 ID が無い場合の assign の早期終了を補えている。 |
| B2 | 通常の書き込みについて主要部分を反映。接続を保持するロック・tree_version・新しい木と bare の構築・fetch・失敗後の reset/clean・DB 確定後の 201 がある。メモの分岐との統合は今回 B1、入れ替え後の origin は N1。 |
| B3 | 元の検査迂回は解消。outputsDir と baseBranch を固定し、初期化・import・設定変更に適用し、設定混在を速い道から外している。メモ本文が後の assign を妨げる別の問題は今回 B3。 |
| B4 | 正本の置き場は改善。ファイル名の N-ID と projects.note_seq は rebuild と backup で再現できる。拒否条件と混在変更の採番は今回 B2。 |
| B5 | 解消。ホストの bind mount に移し、権限・保持・削除の範囲・down -v 後の存続を記述した。 |
| B6 | 設計上の修正は十分。サーバを起動しない restore、未適用 DB と空バケットの確認、manifest の照合、全 hub の rebuild、失敗時の起動拒否を定めた。比較範囲の補強は N2。 |
| B7 | 元の件数・token 切替・POST 出力・初期版の import 受入・復元順は修正済み。全体の実行には今回 B4 の import 上限の整合が必要。設定の増加を明示する補足は N2。 |
| N1 | 解消。project・parent・正規化した変更と op・author・time・message の固定順 JSON と削除表現、版不在の 404 を定めた。 |
| N2 | 主要部分は解消。issueflow の導出と note の導出、件数の範囲、Gitea 用と書き込み用 token を区別した。表の残る表現は今回 N3。 |

取り込み側の [前回 Review の対応節](R-0006-extract-issueflow-review.md#対応) と [Plan の判断ログ](../plans/P-0001-extract-issueflow.md#判断ログ) は確認した。前回の verdict は変更していない。

### 整合性・復旧・検証の評価

- 通常経路では、tree_version が DB の先頭と一致し、作業ツリー・index・ignored を含む汚れが無い場合だけ再利用する判断は成立する。検査前に HEAD をそろえ、検査中に commit しないので、子プロセスを終了させてからその HEAD へ reset と clean を行う復旧も整合する。CLI を別プロセスにするため、root と設定を import 時に保持する outputs-sync の制約にも合う。
- DB 確定後、commit・push・fetch の途中で失敗した場合は、先頭だけが新しくなり tree_version が古いままになる。次の通常書き込みで rebuild する方針は妥当。速い道で同じ不変条件を壊さないことが B1 の条件。
- backup は全 hub のロック、単一 snapshot の dump、その dump の現在・履歴ファイルが参照する不変 blob、最後に置く manifest を定めている。DB・storage だけを起動して restore する順序も正しい。失敗の印は、強制終了でも起動を拒否できるよう復元開始前から永続化し、全 rebuild 完了時だけ解除する実装で満たす必要がある。コードレビューでは異常終了も確認する。
- 版のハッシュに project と parent が含まれるため、プロジェクト間や連続する同内容の版で入力が同じになる問題は避けられる。秒までの time でも、ロック内で先頭が進めば parent が変わる。SHA-1 の数学的な無衝突は保証できないので、DB の ID 一意制約と既存 ID に別内容を上書きしないことは実装時に確認する。今回、通常操作で必然的に衝突する経路は見つからなかった。
- パスは大文字小文字を勝手に同一視せず、固定の小文字プレフィックスを照合する必要がある。サーバは Linux コンテナで普通のファイルだけを書き、別区切り・ドライブ・dot segment・symlink を許さない方針なので、Windows の別表記を速い道として受理する設計にはなっていない。
- PR 5 行・検証 6 行で ID の重複なし。担当と期限、外部リポジトリの PR を ai_edu の同番号に照合させない参照、PR 2・4・5 の人の確認は規約に合う。stg の TLS とメモリの値は実施前に判断ログへ書く関門がある。
- 検証手順の解析は 6 節・98 手順、書式エラー 0 件。修正された 1c の件数比較は棚の未マージ PR を含まず、同じ sha の木を数える。1d は `$W` の取り消し後、`$B` を作って CLI の環境変数も切り替えている。token を表示せず変数へ取り込む指示は 1d と 2a の両方にある。これらは書式・静的な状態追跡の確認で、実機検証済みという意味ではない。

### 過去事例からの教訓

- P-0289（ai_edu の `plans/P-0289-plan-board-stg.md`） の read:user 不足・同居 Gitea への接続の制約は、読むだけの token と PC/stg 別の前提へ反映されている。
- P-0330（ai_edu の `plans/P-0330-issueflow.md`） の publish 記録は参照した。Registry の 0.13.0 の実体は取得せず、実装計画 5 の関門を実施済みとはしない。
- 撤回された P-0337（ai_edu の `plans/P-0337-issueflow-decisions.md`） の Git 正本という判断は、今回の人の DB 正本の決定で改められた前提。これを理由に方針を覆さず、正本の再現・履歴・復旧で評価した。

## 実装レビュー

N/A。既存の issueflow は計画の実現可能性の根拠として読んだ。変更されていない既存コードの bad practice は指摘していない。

## 検証

- [x] HEAD と対象版 `6ab82286019a4e370ae703f94f7dd8b458a2cdb9`、ブランチ `docs/extract-issueflow` を確認。同版の判定付き Codex Review が無いことを確認。
- [x] Plan 全文・回収する起票・前回 Review の判定/指摘/対応・指定の 06c54737 → 6ab82286 の Plan 差分を照合。
- [x] CLAUDE.md、git-workflow、review-roles、plan-review-workflow、agent-orchestration、docs-style、evergreen、指定スキル/コマンド、製品ごとの読み替え、Review テンプレートを参照。
- [x] outputs-assign・record-numbers・root・config・outputs-sync・outputs-renumber と関連 Plan の該当箇所を静的に照合。
- [x] parsePlan・parseStepSections・validatePlanSteps を読み取り専用で実行。検証 1a/1b/1c/1d/2a/2b は各 17/4/20/37/16/4 手順、検査エラー 0 件。
- [x] 対象 Plan と packages/issueflow に対象版からの未 commit 差分が無いことを git diff --quiet で確認。
- ネットワーク・Registry・Docker・DB・ブラウザ・stg の検証は未実施。復旧・採番・restore の実行成功を確認したものではない。
- 指定 Review 以外への変更を避けるため sync・assign・commit は実行しない。生成行の同期は取り込み時に行う。

## フォローアップ

- [ ] B1〜B4 を共通の書き込み手順・メモ・import の設計とテストに反映し、判断ログを更新した版を再レビューする。
- [ ] N1〜N3 の採否を取り込み担当が対応節と判断ログに残す。見送る場合の起票も取り込み担当が行う。

NEEDS WORK

## 対応

取り込み: Claude Code（2026-12-06）。B1〜B4・N1〜N3 はすべて Plan に反映した（見送りなし。起票なし）。中身は Plan の判断ログの 2026-12-06「計画レビュー v7（Codex・NEEDS WORK）の B1〜B4・N1〜N3 を反映する」の行。
B3 を「メモを検査用の木に書き出さず、DB の files にだけ入れる」で解き、B1（速い道の 7 と 9・tree_version）と B2（番号を手順 4 で共通に振る）をその上に組み直した。
