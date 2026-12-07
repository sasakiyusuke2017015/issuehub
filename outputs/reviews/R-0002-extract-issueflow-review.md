# Review: issuehub の土台を作る Plan（計画レビュー・Codex の再レビュー）

> この記録は ai_edu の記録から写した（2026-12-07）。番号を振り直した対応: ai_edu の P-0440 → P-0001・I-0757 → I-0001・F-0732 → F-0001・R-2347〜R-2354 → R-0001〜R-0008・ai_edu のブランチ docs/issuehub-ideal の Review（v9〜v17）→ R-0009〜R-0017。この対応に無い番号（P-0302・I-0016 など）は ai_edu の記録の番号。コードの中の `I-0001` などは書き方の例。

| 項目 | 値 |
|---|---|
| レビュー ID | extract-issueflow-codex-review-02-7b943f3d |
| 作成日時 | 2026-12-05 16:31 JST |
| レビュアー | Codex |
| レビュー種別 | 計画 |
| ブランチ | `docs/extract-issueflow` |
| 対象版 | 7b943f3d4b0e6d2c1c582cb1e637321c5fa29f92 |
| 関連 PR | TBD |
| 対象行 | 計画 |
| 取得元 / 作業場所 | ローカル worktree `C:/Users/NT-210174/temp2/ai_edu-extract` |
| 対象Plan SHA256 | 1b2f21813567b41bc05c6271103d740d578f5de9be87b5e62ee21cb0143ab7ce |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0001 | v2。進め方を変えて Plan を書き直した後の再レビュー |

## 依頼

計画レビューをしてください。

- 作業ディレクトリはレビュー対象のブランチ docs/extract-issueflow をチェックアウトした worktree です
- 手順と観点は .claude/commands/issue-plan-review.md に従ってください
- 対象: outputs/plans/P-0001-extract-issueflow.md（回収する起票は outputs/issues/I-0001-extract-issueflow.md）
- 前回のレビューは outputs/reviews/R-0001-extract-issueflow-review.md（NEEDS WORK・対象版 d4fa8975eba2bfbf6430dac067572ea06638cce6）です。ただし前回の後、人の判断で進め方を変え、Plan を全面的に書き直しました（下の「前回からの変更」）。前回の指摘への対応は同じファイルの末尾の「対応」の節にあり、指摘は起票 outputs/issues/I-0758-issueflow-move-to-issuehub.md に移しています。この移し方が妥当かも確かめてください
- 保存先: outputs/reviews/R-0002-extract-issueflow-review.md（この依頼文を書いた下書きです。`## 依頼` は残し、判定と指摘を同じファイルに書いてください。仮の名前のまま、番号は振らないでください）
- 対象版: 7b943f3d4b0e6d2c1c582cb1e637321c5fa29f92
- 同じ対象・同じ対象版・同じ種類で、レビュアー欄が Codex の判定付き Review が既にあれば、レビューし直さずに「済み · <既存 Review のパス> · <verdict>」と返し、保存先にも同じ判定を書いてください（判定の表を同じ値で埋め、指摘の欄に「既存 Review <ID> を再利用」、末尾の verdict も同じ値）。レビュアー欄が別の製品（Claude Code など）の Review は、同じ対象版でも済みにせずレビューしてください
- Review はこの保存先のファイルに判定を書いて完了です（「済み」も同じ）。チャットへの返答だけでは完了になりません。最後に保存先に判定があることを確かめてください
- Review のレビュアー欄は Codex と書いてください
- 指摘には下のレビュー方針の [BLOCKER] / [NICE-TO-HAVE] を付け、ファイルの末尾に verdict を 1 行で書いてください
- 書いてよいのは保存先の Review ファイル（下書き）だけです。ほかのファイルは変更・作成・削除しないでください。git の commit もしないでください
- コマンドからのネットワークは使えません。PR の画面や Gitea の API ではなく、手元のブランチを見てください

前回からの変更:
- 前回の Plan は「packages/issueflow を ai_edu から独立リポジトリに切り出し、ai_edu を Registry の package と image に切り替える」計画でした
- 今回の Plan は「複数プロジェクトの課題管理サービス issuehub の土台を新しいリポジトリに作る」計画です。ai_edu のコード・compose・image の配布・stg の棚は変えません。issuehub は Registry に publish 済みの @sdt/issueflow を依存として使い、ai_edu を 1 つ目のプロジェクトとして読み取り専用で登録して、いまの stg の棚と並べて動かします
- ai_edu から消す・切り替える・ui を写す・履歴を移す作業は、この Plan の対象外になり、後の段（別の Plan）に回しました

人が決めたこと（レビューで覆さない前提）:
- サービスの土台を先に作り、issueflow の中身は徐々に移す。ai_edu は変えない
- サービスの名前は issuehub とし、issueflow は改名しない
- ui は ai_edu に置いたままにする・owner は個人のまま・記録の正本は各リポジトリの Markdown のままにする
- Plan の「論点」の 3 つ（画面の分け方・読み取りの認証・立てる場所）は、まだ人の決定が入っていません（推奨だけ書いてあります）

とくに見てほしい観点:
- 「現状コンテキスト」の事実が対象版のコードと合っているか（board.mjs の createHandler・gitea-env.mjs の giteaStoreFromEnv の export と引数、棚の API の一覧、画面が絶対パスで読むこと、書き手のロックが volume ごとであること、publish している package の中身と exports が無いこと）
- 1 つのプロセスに複数の store とハンドラを作る設計が成り立つか。board.mjs や lib のモジュール単位の状態（import したときに作る fsStore・HOME・メモ・タイマーなど）で、プロジェクトの間で混ざるものがあれば具体的に挙げてほしい。Plan は「混ざるなら子プロセスに切り替える」としているが、この逃げ道で足りるか
- 読み取り専用の設計: issuehub が POST を 403 で断り、渡す token を読むだけの権限にすることで、いまの stg の棚と同じリポジトリに 2 つ目の書き手を作らないことを保証できるか。棚のハンドラや gitea の store が、GET・起動・定期処理の中で Gitea に書く（ブランチ・commit・PR・回収の手順）経路があれば挙げてほしい。読むだけの token で起動したときに棚が落ちずに表示できるか
- API の接頭辞を外してハンドラに渡す設計（/api/projects/<id>/... → /api/...）と、画面をポートで分ける設計が、棚の実装と合うか
- stg サーバに別の compose として立てる手順（Gitea の Docker network への接続・メモリ・既存の ai_edu の stg への影響）で、Plan に足りない手順や検証があるか。PR 2 の「人の確認」の書き方が git-workflow.md の例外の形に合っているか
- exports を持たない package の中のファイルを import する依存の持ち方（版の固定・使う関数を 1 ファイルにまとめる）が、リスクの対応として足りるか
- 検証 1・検証 2 の手順が plan-review-workflow.md の「検証の手順」「検証の書き方」の書式に合っているか（前提の段落・URL の山括弧・期待の結果が 1 つ・進捗表の検証行と見出しの ID の一致）
- PR の行が別のリポジトリ（issuehub）の PR である点を、進捗表でどう書くのが規約に合うか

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
| 最終判定 | NEEDS WORK | B1〜B3 を Plan に反映し、対象版を更新して再レビューする |
| Plan 判定 | NEEDS WORK | token の読取契約、同居 Gitea の接続設定、認証・分離の検証が不足 |
| 実装判定 | N/A | 計画レビュー。既存コードは計画の前提を照合するために読んだ |
| 記録整理 | FOLLOW-UP | API 一覧・外部リポジトリの PR 参照・未決論点のゲートを補う |

## 指摘事項

| 重大度 | ファイル / 領域 | 指摘 | 推奨修正 |
|---|---|---|---|
| [BLOCKER] B1 | [Plan](../plans/P-0001-extract-issueflow.md)「読み取り専用と認証」「検証 1・2」 | 「リポジトリの read」だけの token では表示できない。`gitea-store.mjs` の `refresh()` は `who()` → `client.whoami()` を必ず呼び、gitea-client.mjs（ai_edu の `packages/issueflow/lib/gitea-client.mjs`） は `GET /api/v1/user` を使う。`read:user` が無いと取得全体が失敗し、空の volume では API が 503 のままになる。これは P-0289 の判断ログ（ai_edu の `plans/P-0289-plan-board-stg.md`） の 2026-10-17 に実機で起きた既知の制約。また `openBoardPulls()` は token の持ち主を作者として絞るため、別ユーザーの読取 token では旧棚の未マージ docs PR が表示に重ならず、「いまの棚と同じ」にならない。 | 必要な scope を `read:repository` と `read:user` とし、書込 scope を付けないことを明記する。既存 bot の token の使い回しはせず、同じ bot ユーザーの新しい読取 token を使う等、旧棚の PR の作者を同じように選ぶ方法を決める。空の専用 volume で user API・repo API・git fetch が通り、旧棚の未マージ PR がある状態でも一覧・本文・待ちの件数が一致する検証を足す。 |
| [BLOCKER] B2 | [Plan](../plans/P-0001-extract-issueflow.md)「プロジェクトの登録」「配り方と置き場」「実装計画 5・6」 | 同居 Gitea に network をつなぐ記述だけでは既存の接続経路を再現できない。設定例には公開ポート `:8929` があり、`projects.yaml` に `ISSUEFLOW_GITEA_CONNECT` に相当する項目もない。同居用 compose（ai_edu の `infra/docker-compose.stg.gitea-local.yml`） は external network に参加し、TLS の公開名を保ったまま TCP 接続先を `gitea_nginx` に固定する。内部入口は公開ポートとは異なるため、例の URL のままでは同じ経路にならない。gitea-env.mjs（ai_edu の `packages/issueflow/lib/gitea-env.mjs`） は pin 使用時の git の版も検査する。Node と npm package の導入だけでは git・CA も揃わない。 | プロジェクト設定または共通設定から CONNECT を各 store に渡す方法と、同居時の API URL（内部 TLS ポートに対応する URL）を明記する。README の成果物に external network の実名・接続先名・TLS 検証・対応する git の版と CA の導入・非 root で書ける専用 data volume を含める。既存の ai_edu の compose/env/network は変更せず、新コンテナから API と git の両方で疎通を確かめる手順を加える。 |
| [BLOCKER] B3 | [Plan](../plans/P-0001-extract-issueflow.md)「検証 1・2」・リスクの検証への対応 | 分離と認可の合格条件が不足。POST の例 `/api/projects/ai-edu/api/check` は設計どおり接頭辞を外すと `/api/api/check` になるため、実在する保存口の拒否を試せない。プロジェクト別ポートの `/api/check` の拒否、起動・再起動時の書込試行、実装する Bearer 認証の欠落・誤り・成功の検証もない。`board.json` の別 repo 比較だけでは、同じ ID を持つ文書・検索・履歴の混線や、query を落とす振り分けを検出できない。現行の検証 1 は起動操作・API・ブラウザが混在し、開く URL とアカウントの前提もない。 | API は `/api/projects/ai-edu/check` → `/api/check` とし、共通入口と全プロジェクト別ポートの両方で拒否を確かめる。読取 token で新規起動・再起動・GET を行い、既存の棚ブランチがある場合も Gitea の変更が生じないことを確認する。`readOnly:false` を実装するなら書いてよい検証用 repo と有効な保存要求を使い、token 無し・誤りを拒否し、正しい token のみ通ることを検証する（ai_edu は使わない）。同じ ID・異なる本文の 2 repo で doc/search/catalog/history と query 保持を試す。環境と手段ごとに `検証 1a` 等へ分け、同じ ID の進捗行、山括弧付きの実 URL、アカウント・状態、再現可能な操作と期待結果を書く。 |
| [NICE-TO-HAVE] N1 | [Plan](../plans/P-0001-extract-issueflow.md)「現状コンテキスト」API 一覧 | `/api/lines` の GET 分岐は対象版の `createHandler` に無い。一方 `/api/doc`・`/api/search`・`/api/catalog`・`/api/op/<id>` が抜けている。 | 実在する GET の一覧へ直し、書込口も `WRITE_URLS` / `GITEA_WRITE_URLS` の範囲を区別する。未知の API を静的 assets に流す挙動も振り分け実装時に考慮する。 |
| [NICE-TO-HAVE] N2 | [Plan](../plans/P-0001-extract-issueflow.md)「進捗」PR 1・PR 2 | 内容欄に issuehub の PR と書くのは適切。ただし後で参照に裸の `#番号` や URL の `#番号` を置くと、ai_edu の `forge` に対して照合される。prNumbersOf（ai_edu の `packages/issueflow/lib/plan-progress.mjs`） は repo 名を解釈しない。 | 参照を `PR なし（ai_edu 内の PR は作らない。成果物は issuehub の PR）` とし、外部 PR の URL・対象 SHA・Review の場所を本文に残す運用を先に書く。PR 2 の `人の確認: …` は同じ参照セルに残す。規約の「PR 番号を書けないものを照合対象外にする」形であり、issuehub に PR が無いという意味ではないことを説明する。 |
| [NICE-TO-HAVE] N3 | [Plan](../plans/P-0001-extract-issueflow.md)「論点」・実装計画 | 3 論点の決定欄は空で、本文はすべて推奨 a を採る形で書かれている。人の決定がまだ無いことは依頼から明確だが、どこまで進めてよいかが Plan にない。 | 本文を推奨構成と明記し、論点 1・2 は待受・認証の実装前、論点 3 は配備先の準備・起動前に人が決めるゲートを置く。別案なら Plan と検証を更新する。今回のレビューで a を決定済みにしない。 |
| [NICE-TO-HAVE] N4 | [Plan](../plans/P-0001-extract-issueflow.md)「リスク」「検証 2」 | 使用量確認・メモリ上限・新コンテナだけを停止できる構成は妥当。ただし停止後だけの確認では、起動中のメモリ不足や旧棚・web の応答低下を検出できない。 | 起動前後の空きメモリ、コンテナの RSS/OOM・再起動回数、旧棚と web の応答を同じ条件で記録し、失敗時は issuehub の compose だけ停止する手順を足す。新 image の取得失敗でも既存 compose に操作を行わないことを明記する。 |

## Plan レビュー

- サービスの土台を先に作る、人が決めた issuehub / issueflow の名前、個人 owner、ui を ai_edu に残すこと、Markdown を正本にすることを維持した。既存スタックの変更や既存コードの改善は求めない。
- 前回 [R-0001](R-0001-extract-issueflow-review.md) の B1〜B5・N1・N2 は、すべて 移管先の起票（ai_edu の `issues/I-0758-issueflow-move-to-issuehub.md`） に対応する項目がある。旧 Review の判定・指摘を残し、末尾の対応と Plan の判断ログに移管理由と ID を書く形は妥当。前回 B5 のうち、今回にも関係する共有 stg の人の確認は PR 2 に残っている。旧指摘を実施済みとして閉じた扱いにはしない。
- PR 2 の参照の `人の確認: stg サーバ（共有環境）に新しい compose を立てる` は [git-workflow.md](../../.claude/rules/git-workflow.md) の例外の記載形式に合う。マージ直前にも競合 Plan・占有検証を再点検する要件は残る。P-0289 / P-0330 の既存棚の検証を今回済みにはしない。
- 検証見出し `検証 1`・`検証 2` と進捗表の ID は一致し、担当と期限もある。検証 2 の既存棚 URL は山括弧で囲まれている。期待結果に「A でも B でもよい」の曖昧さは無い。ただし複数の手段の混在と新しい画面の URL・API の実操作不足は B3 のとおり。複数の観測結果はチェック項目を分けると記録しやすい。

## 現状と設計の照合

### 複数 store とモジュールの状態

- board.mjs（ai_edu の `packages/issueflow/board.mjs`） は `createHandler(store)` を export、gitea-env.mjs（ai_edu の `packages/issueflow/lib/gitea-env.mjs`） は `giteaStoreFromEnv(env = process.env, { gitVersion = gitVersionText } = {})` を export しており、Plan の呼び出し方は成立する。
- import 時の `located`・`HOME`、`fsStore`、既定の `handleRequest` は共有。モジュールの書込 `queue` は fs の保存を直列化する。`fsPullStates` は `HOME.config.forge` と tea token を読む共有キャッシュなので、異なる workspace の fs store に既定値のまま使えば PR の照合先が混ざる。今回の Gitea store を明示して `createHandler` を作る経路では使われない。既定 `handleRequest`・`collect()`・fs store へのフォールバックを使わないこと。
- Gitea store の bot・表示・取得世代・inflight・操作のキュー・PR 状態のキャッシュ・停止状態は `createGiteaStore` 内。mirror の設定・token・保存先、pin の状態も生成した instance ごと。`boardCaches` は共有 WeakMap だがキーは store object。gzip のメモと `documentStore` の本文・catalog・検索索引・キューは handler ごとで、同じ record ID だけを鍵にした全プロジェクト共通の本文キャッシュではない。
- outputs-sync.mjs（ai_edu の `packages/issueflow/lib/outputs-sync.mjs`） にも import 時の repoRoot/config/OUTPUTS がある。今回の経路は `loadAll(view.ws.outputs)` → `build(input)` と明示的な記録を渡すため、既定 OUTPUTS を読む混線は見つからない。`provisionalFiles` 等の診断で使う `relOf` は起動場所を基準とするので、診断の相対パスが clone 基準にならない点は残る。
- 調べた実行経路では異なるプロジェクトのデータが混ざる事実は見つからず、同一プロセス案は成立する見込み。子プロセス案はモジュール状態の隔離策として有効だが、B1 の token/作者や B2 の接続先を解決しない。採用するなら cwd/env/data/内部ポートを分け、終了待ち・再起動・POST と認証の入口を親に閉じ、子の生ポートを公開しないこと。先に同じ ID の文書を用いた B3 の検証を行う。

### 読み取りと起動時の書き込み

- writer-lock.mjs（ai_edu の `packages/issueflow/lib/writer-lock.mjs`） のロックは dataDir のファイルを開いた記述に付く。別 volume の issuehub のロックは旧棚の書き手を排他しないという Plan の理解は正しい。
- `giteaStoreFromEnv` はロックを取得して store を作るが `start()` は呼ばない。通常の `board.mjs` の `serve()` は待受後に `start()` を非同期で呼ぶ。issuehub が store を組む際は、このライフサイクルを自分で選ぶ必要がある。
- gitea-store.mjs（ai_edu の `packages/issueflow/lib/gitea-store.mjs`） の `start()` → `context()` → `recover()` は書き手ロックが取れれば走る。空の専用 volume でもリモートの棚ブランチの trailer から操作を復元して `drive` に渡し、状況に応じブランチ作成・付け替え・削除、commit、PR 作成・追従更新・本文編集を試みる。既存 PR の本文を整える `editPull` もある。POST を拒否しても、この起動時経路は止まらない。
- GET の `view` / `boardPayload` / doc・search・catalog / history / op の経路に Gitea を更新する呼び出しは見つからない。取得と snapshot・ローカル操作記録の観測はあり、定期 fetch の常駐タイマーはなく、GET に応じた 30 秒の取得抑制と `syncBriefly` の待ち時間のタイマーがある。
- 書込権限を実際に持たない token なら、回収を試しても Gitea 側の更新は拒否され、旧棚と競合する 2 つ目の書き手にはならない。通信・認可エラーは起動時には通知へ、表示取得時には理由付き 503 または既存表示の stale へ変わるため、通常の認可拒否で HTTP 待受を終了する構造ではない。ただし B1 の scope 不足は「落ちないが表示できない」状態になる。
- issuehub の読取 adapter は `start()` の書込回収を呼ばない方針を明記するとよい。`source.writer` は token の権限でなく flock の取得結果なので、読み取り専用の新 volume でも true になり得る。画面の保存操作は各ポートの wrapper で必ず 403 にし、必要なら source の表示も読取専用に揃える。子プロセスで既存 CLI をそのまま起動すると `start()` は実行される点にも注意する。

### URL と配布物

- 共通 API の `/api/projects/<id>/board.json` を `/api/board.json` に直して同じ handler に渡す形は合う。`/api/projects/<id>/` を `/api/` に置換し、query を保持する。doc/search/history 等が query に依存する。`/api/lines` の独自追加はこの Plan の既存 handler 再利用では実現しない（N1）。
- 画面は origin ごとの `/api/...`、favicon、Vite の assets を読むため、ポートごとの配信は合う。各ポートは静的配信だけでなく、そのプロジェクトの同じ `/api/...` も扱う必要がある。共通 API と同じ readOnly/認証の wrapper を通す。GET 認証を採る場合は、棚の fetch が Bearer を送らないため、論点 2 の決定に合わせてブラウザの認証方法まで決める。
- package.json（ai_edu の `packages/issueflow/package.json`） の版 0.13.0、files の bin/lib/board.mjs/dist/assets（ほか docs/README/CHANGELOG）、実行時依存 yaml のみ、exports が無い点は一致する。dist を使うため、issuehub の実行時に ui を写す必要はない。publish 済みという記録は P-0330 の 2026-10-26 の判断ログで確認した。
- 版固定と内部 import を 1 adapter に閉じる対応は当面のリスク対策として妥当。ただしこのレビューで見たのは対象版のローカルソースであり、Registry の 0.13.0 の実体との同一性は未確認。issuehub の最初の実装では Registry の固定版だけを入れた環境で関数 import・dist・起動を確かめ、lockfile と image にその版を固定する。exports が無いことは内部 API の将来互換性を保証しない。

## 過去事例からの教訓

- P-0289（ai_edu の `plans/P-0289-plan-board-stg.md`） の `read:user` 不足、同居 network と内部 TLS の接続確認は今回も同じ store を使うため直接適用する（B1・B2）。既存棚を置き換えないことだけでは、これらの制約は消えない。
- P-0330（ai_edu の `plans/P-0330-issueflow.md`） の改名・volume の引き継ぎは今回の変更対象外。移管先の起票に残す扱いが適切。
- 撤回された P-0337（ai_edu の `plans/P-0337-issueflow-decisions.md`） の判断は「記録の正を git の外に置かない」。今回の各 repo の Markdown を正本にする設計はこの判断と矛盾しない。

## 実装レビュー

N/A。新サービスの実装はまだなく、対象版の既存コードとの静的な成立性だけを照合した。

## 検証

- [x] ブランチ `docs/extract-issueflow`、HEAD `7b943f3d4b0e6d2c1c582cb1e637321c5fa29f92` を確認。開始時の変更は指定 Review の未追跡ファイルだけ。
- [x] 同じ対象・対象版のローカル Review を検索。指定の下書きだけで、再利用可能な判定付き Codex Review は無い。
- [x] Plan 全文、回収する起票、前回 Review と対応、移管先起票、テンプレート、指定手順と関連規約を読んだ。
- [x] board・Gitea store/client/env・mirror・writer lock・documents・outputs-sync・設定と関連 lib の状態、UI の API、Dockerfile・同居 compose・network 文書を照合した。
- [x] 対象版と読み取った Plan・package・infra に差分が無いこと、Plan の SHA256 を確認した。
- [x] P-0289・P-0330 の運用記録と進捗、P-0337 の撤回理由を確認した。
- Registry の実体取得、Gitea API/PR の実機照合、サービス起動、Docker/stg・メモリ・認証試験は未実施。ネットワークを使わず、指定 Review 以外を変更せずに静的レビューした。

## フォローアップ

- [ ] B1〜B3 を Plan に反映し、新しい対象版で再レビューを依頼する。
- [ ] N1〜N4 を採否判断する。見送る場合は取り込み担当が規約に従って起票し、対応と判断ログに記録する。
- [ ] 未決の論点 1〜3 は人が決める。今回のレビューは推奨案への決裁を代行しない。

NEEDS WORK

## 対応

2026-12-05 Claude Code（取り込み側）。指摘はすべて Plan に反映した（見送りなし）。

| 指摘 | 対応 |
|---|---|
| B1（読むだけの token に `read:user` が要る・token の持ち主で docs PR の表示が変わる） | scope を `read:repository` と `read:user` にし、いまの棚の bot（`ai-edu-board-bot`）で新しく作ると決めた（「読むだけにする」）。空の volume からの起動・`read:user` の無い token・未マージの docs PR がある状態での一致を検証 1a・2a・2b に足した |
| B2（同じサーバの Gitea への接続の再現） | 設定に `connect` を足し、ポートを書かない URL との組にした。image に入れるもの（git 2.37 以上・CA・flock・node ユーザーと `/data`）、external の network・専用の volume・ai_edu の compose を変えないことを「image と置き場」に書いた。コンテナからの疎通を検証 2a に足した |
| B3（分離と認可の合格条件） | 保存の拒否の URL を直し（入口と各ポートの両方）、再起動の後に Gitea が変わらないこと、同じ ID・検索・一覧・履歴の分離、query の保持を検証 1a に足した。検証を環境と手段で 1a・1b・2a・2b に分け、前提の段落を書いた。書き込みと token の認証は、この Plan の対象外にした（作らないので、認証の検証と検証用のリポジトリは要らない。判断ログ） |
| N1（API の一覧） | 実在する GET の一覧に直し、保存の口の置き場を書いた |
| N2（別のリポジトリの PR の参照） | 「記録の持ち方」に、参照の書き方と、URL・sha・レビューの置き場を書いた |
| N3（未決の論点の関門） | 設計が推奨の形であることと、論点ごとの関門を書いた |
| N4（メモリの確認） | 起動の前後の記録と、issuehub の compose だけを止める手順を検証 2a とリスクに足した |

「現状と設計の照合」の指摘（`start()` が回収の手順を走らせる・`source.writer` はロックの結果）は、「読むだけにする」の 2 行目と末尾に反映した。
