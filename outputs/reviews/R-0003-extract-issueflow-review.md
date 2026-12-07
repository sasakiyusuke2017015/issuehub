# Review: issuehub の土台を作る Plan（計画レビュー・Codex の再々レビュー）

> この記録は ai_edu の記録から写した（2026-12-07）。番号を振り直した対応: ai_edu の P-0440 → P-0001・I-0757 → I-0001・F-0732 → F-0001・R-2347〜R-2354 → R-0001〜R-0008・ai_edu のブランチ docs/issuehub-ideal の Review（v9〜v17）→ R-0009〜R-0017。この対応に無い番号（P-0302・I-0016 など）は ai_edu の記録の番号。コードの中の `I-0001` などは書き方の例。

| 項目 | 値 |
|---|---|
| レビュー ID | extract-issueflow-codex-review-03-997ad9ca |
| 作成日時 | 2026-12-05 17:59 JST |
| レビュアー | Codex |
| レビュー種別 | 計画 |
| ブランチ | `docs/extract-issueflow` |
| 対象版 | 997ad9cad9cf30707d3ad94a9ebbe597809fda10 |
| 関連 PR | TBD |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0001 | v3。前回 R-0002（NEEDS WORK・B1〜B3）の反映の再レビュー |

## 依頼

計画レビューをしてください。

- 作業ディレクトリはレビュー対象のブランチ docs/extract-issueflow をチェックアウトした worktree です
- 手順と観点は .claude/commands/issue-plan-review.md に従ってください
- 対象: outputs/plans/P-0001-extract-issueflow.md（回収する起票は outputs/issues/I-0001-extract-issueflow.md）
- 前回のレビューは outputs/reviews/R-0002-extract-issueflow-review.md（NEEDS WORK・対象版 7b943f3d4b0e6d2c1c582cb1e637321c5fa29f92）です。その指摘への対応が十分かも確かめてください。取り込む側の対応は同じファイルの末尾の「対応」の節にあります。前回の対象版からの Plan の差分は git diff 7b943f3d4b0e6d2c1c582cb1e637321c5fa29f92 997ad9cad9cf30707d3ad94a9ebbe597809fda10 -- outputs/plans/P-0001-extract-issueflow.md で見られます
- 保存先: outputs/reviews/R-0003-extract-issueflow-review.md（この依頼文を書いた下書きです。`## 依頼` は残し、判定と指摘を同じファイルに書いてください。仮の名前のまま、番号は振らないでください）
- 対象版: 997ad9cad9cf30707d3ad94a9ebbe597809fda10
- 同じ対象・同じ対象版・同じ種類で、レビュアー欄が Codex の判定付き Review が既にあれば、レビューし直さずに「済み · <既存 Review のパス> · <verdict>」と返し、保存先にも同じ判定を書いてください（判定の表を同じ値で埋め、指摘の欄に「既存 Review <ID> を再利用」、末尾の verdict も同じ値）。レビュアー欄が別の製品（Claude Code など）の Review は、同じ対象版でも済みにせずレビューしてください
- Review はこの保存先のファイルに判定を書いて完了です（「済み」も同じ）。チャットへの返答だけでは完了になりません。最後に保存先に判定があることを確かめてください
- Review のレビュアー欄は Codex と書いてください
- 指摘には下のレビュー方針の [BLOCKER] / [NICE-TO-HAVE] を付け、ファイルの末尾に verdict を 1 行で書いてください
- 書いてよいのは保存先の Review ファイル（下書き）だけです。ほかのファイルは変更・作成・削除しないでください。git の commit もしないでください
- コマンドからのネットワークは使えません。PR の画面や Gitea の API ではなく、手元のブランチを見てください

前回の指摘をどう直したか:
1. B1: 読むだけの token の scope を read:repository と read:user にし、いまの棚の bot（ai-edu-board-bot）で新しく作ると決めた（設計の「読むだけにする」）。空の volume からの起動・read:user の無い token・未マージの docs PR がある状態での一致を検証 1a・2a・2b に足した
2. B2: プロジェクトの設定に connect を足し、ポートを書かない URL との組にした。image に入れるもの（git 2.37 以上・CA・flock・node ユーザーと /data）、external の network・専用の volume・ai_edu の compose を変えないことを「image と置き場」に書いた。コンテナからの疎通を検証 2a に足した
3. B3: 保存の拒否の URL を直し（入口と各ポートの両方）、再起動の後に Gitea が変わらないこと、同じ ID・検索・一覧・履歴の分離、query の保持を検証 1a に足した。検証を環境と手段で 1a・1b・2a・2b に分け、前提の段落を書いた
4. B3 のうち「実装する Bearer 認証の検証」は、書き込みと token の認証をこの Plan の対象外にすることで外した（スコープの対象外と判断ログ）。この段の issuehub はどのプロジェクトでも保存を受け付けず、GET・HEAD 以外をすべて 403 で断る
5. 前回の「現状と設計の照合」にあった、start() が回収の手順を走らせること・source.writer がロックの結果であることを、「読むだけにする」（start() を呼ばない・source を読むだけの表示に揃える）に反映した
6. N1〜N4: API の一覧を実在する GET に直した・別のリポジトリの PR の参照の書き方を「記録の持ち方」に書いた・論点ごとの関門を書いた・メモリの記録と issuehub だけを止める手順を検証 2a とリスクに足した

人が決めたこと（レビューで覆さない前提）:
- サービスの土台を先に作り、issueflow の中身は徐々に移す。ai_edu は変えない
- サービスの名前は issuehub とし、issueflow は改名しない
- ui は ai_edu に置いたままにする・owner は個人のまま・記録の正本は各リポジトリの Markdown のままにする
- Plan の「論点」の 3 つ（画面の分け方・読み取りの認証・立てる場所）は、まだ人の決定が入っていません（推奨と、いつまでに決めるかの関門を書いてあります）

とくに見てほしい観点:
- 前回の B1〜B3 が Plan で解消しているか。直した結果、新しい食い違いが生じていないか
- 「読むだけにする」の 3 重（token の scope・start() を呼ばない・GET と HEAD 以外の拒否）が、棚の実装と合っているか。start() を呼ばない store で、GET の経路（board.json・doc・search・catalog・history・waiting・lifeline）が空の volume から表示できるか（最初の取得や clone が start() に頼っていないか）。source を読むだけの表示に揃える、という書き方で画面の保存のボタンが実際に消えるか（画面が何を見て保存の可否を決めているか）
- 書き込みと認証を対象外にした判断で、Plan の中に書き込みや認証を前提にした記述が残っていないか
- 検証 1a・1b・2a・2b の手順が plan-review-workflow.md の「検証の手順」「検証の書き方」の書式に合い、手順だけを読んで人が実行できるか。検証 2b の URL が未定である書き方は許されるか（許されないなら、どう書くべきか）
- 検証 1a の 3〜5 行目で、同じ ID の記録の混線・検索や一覧や履歴の混線を検出できるか
- 進捗表（検証行を 4 本に分けた・PR 行の参照）が規約に合っているか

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
| 最終判定 | NEEDS WORK | B1〜B3 の計画と検証を修正し、更新版を再レビューする |
| Plan 判定 | NEEDS WORK | UI 再利用時の合格条件と、分離検証・検証間の状態遷移に不整合が残る |
| 実装判定 | N/A | 計画レビュー。既存コードは設計の前提を確認するために照合した |
| 記録整理 | FOLLOW-UP | 外部 PR の参照の反映時点と、未定 URL の確定条件を明記する |

## 指摘事項

| 重大度 | ファイル / 領域 | 指摘 | 推奨修正 |
|---|---|---|---|
| [BLOCKER] B1 | [Plan:118](../plans/P-0001-extract-issueflow.md#L118)「読むだけにする」・検証 1b の 4 行目 | `source` の調整だけでは「保存のボタンを出さない」を実現できない。VerifyList.tsx:77（ai_edu の `packages/issueflow/src/VerifyList.tsx#L77`） は `!source.writer` または `source.stale` を読んで保存を禁止するが、同:222（ai_edu の `packages/issueflow/src/VerifyList.tsx#L222`） のボタンは常に描画し、`disabled` にする。配布済み UI をそのまま使う計画と、非表示という合格条件が矛盾する。 | `source.writer=false`・理由を明示し、「ボタンは無効で押せず、読むだけの案内が出る」を設計・検証の合格条件にする。非表示を必須にするなら、issuehub 側の具体的な実現方法と対象範囲を Plan に追加する。ai_edu の変更を前提にしない。 |
| [BLOCKER] B2 | [Plan:101](../plans/P-0001-extract-issueflow.md#L101) の変換例・[検証 1a:184](../plans/P-0001-extract-issueflow.md#L184) の 3〜5 行目 | doc は `id` ではなく `key` を受け取るため、記載例は 404 になる。history は `id` が必須で、省略した手順は 400 になる。検索は相手の語が 0 件という負の確認だけで、両プロジェクトの検索が常に空でも通る。「自分の記録だけ」も同じ ID・同じ相対パスだけでは履歴の取り違えを判別できない。前回 B3 の分離・query 保持の検証は未解消。 | doc を `?key=I-0001`、history を `?id=I-0001` に統一する。両 repo の固定の題名・本文の固有語と、対象記録の既知の commit SHA を前提に記す。doc 本文の一致、各自の語の検索成功と相手の語の 0 件、catalog の固有題名、history の期待 SHA を検証する。具体例は下記。 |
| [BLOCKER] B3 | [検証 1a:190](../plans/P-0001-extract-issueflow.md#L190)〜1b・[検証 2a:214](../plans/P-0001-extract-issueflow.md#L214)〜2b | 1a は誤 token → scope 不足 → id 重複のまま終わるのに、1b は「1a の起動のまま」正常表示を求める。2a は `down` でコンテナを消した後、2b は「2a で起動した」画面を開く。手順どおりでは後続の検証ができない。さらに PC 向け接続設定と、コンテナ内 API 呼出し・OOM/再起動の確認方法が具体化されていない。 | 異常系を別の設定で試すか、各試験後に正常設定へ戻して再作成し、正常 GET を確認する手順を足す。2b 前に同じ image/設定で再起動するか、停止試験をブラウザ検証後に置くことを明記する。PC 用 API URL と connect/network の有無、作業場所・compose/設定の選択、コンテナ内の照合用コマンド、`docker inspect` 等で確認する値を記す。 |
| [NICE-TO-HAVE] N1 | [検証 1a:187](../plans/P-0001-extract-issueflow.md#L187)〜189 の拒否・非更新の検証 | POST 例には `x-issueflow` が無いため、issuehub の拒否が抜けても既存ハンドラの CSRF ガードが同じ 403 を返す（board.mjs:786（ai_edu の `packages/issueflow/board.mjs#L786`））。また、再起動後だけのブランチ/PR 一覧では初回起動による更新や既存ブランチ head の変化を拾いにくい。 | 正しいガードヘッダ付きの要求でも拒否し、未登録パス・PUT/DELETE も入口と各ポートで拒否する確認を足す。初回起動前に branch head SHA・PR head/body 等を記録し、初回 GET 後と再起動後に比較する。旧棚による正当な更新と区別する観測区間も決める。 |
| [NICE-TO-HAVE] N2 | [Plan:158](../plans/P-0001-extract-issueflow.md#L158)「記録の持ち方」・進捗 PR 1/2 | 外部 PR の `PR なし（理由）` と本文に URL/SHA/Review を置く方針は規約に合う。ただし進捗の実セルは PR 1 が `—`、PR 2 が人の確認だけで、説明した形にはまだ揃っていない。未着手なので、現時点で PR 照合の誤動作は起きていない。 | 両行の参照へ `PR なし（ai_edu の PR は作らない。成果物は issuehub の PR）` を反映する時点を明記するか、今から記載する。PR 2 の `人の確認: …` は同じセルに残す。 |
| [NICE-TO-HAVE] N3 | [検証 2b:218](../plans/P-0001-extract-issueflow.md#L218) の前提 | 論点 3 が未決なので URL を捏造せず後で記入する判断は妥当。ただし現状の 2b は実行可能な手順にはなっていない。規約の機械検査は URL 自体の不在を必ずしも落とさず、検査通過を「人が実行できる」の根拠にはできない。 | 「論点 3・TLS 決定後、検証 2b を始める前に入口と ai-edu の実 URL を山括弧で記入する。未記入では実施しない」と関門を補う。別案で認証を採る場合は前提のアカウント・操作も更新する。未定 URL のまま実施済みにしない。 |

## Plan レビュー

- 人が決めたサービスの土台先行、issuehub / issueflow の名前、個人 owner、ui を ai_edu に残すこと、Markdown 正本を維持する。既存スタックや既存コードの改善は要求しない。
- 前回 [R-0002](R-0002-extract-issueflow-review.md) の末尾「対応」と、指定された `7b943f3d…` → `997ad9ca…` の Plan 差分を照合した。前回 B1 の設計上の不足（scope と同じ作者）は解消。前回 B2 の設計上の不足（CONNECT・URL・image・network・volume）は解消。実機での成功を確認したという意味ではない。
- 前回 B3 は部分解消。保存 URL の二重 `/api` は直り、全プロジェクトで書き込みを閉じるスコープになったので、書き込み用 Bearer 認証の成功/失敗試験は今回不要。分離の検証は本 Review B2、実行順と復旧は B3 の修正が必要。
- 前回 N1 は GET 一覧を実装に合わせて修正済み。N2 は外部 PR の記録方針を追加済み（実セルの扱いは本 Review N2）。N3 は推奨案と人の決定を区別し、論点 1・2 の実装前と論点 3 の配備前に関門を追加済み。N4 はメモリ上限・前後の観測と issuehub だけを止める手順を追加済み（観測コマンドと後続への復旧は本 Review B3）。
- `検証 1a/1b/2a/2b` と進捗表の ID は一致し、列 0 の未実施チェック・前提の段落・担当と期限がある。1a/2a は各環境のターミナル、1b/2b は開発 PC のブラウザとして分かれており、構造は規約に合う。構造が正しいことと、実際に手順を通せることは区別する（B2・B3）。
- PR 2 の `人の確認: stg サーバ（共有環境）に新しい compose を立てる` は既存の例外形式に合う。未決論点の推奨 a をこのレビューで人の決定に置き換えない。別案なら設計・検証を更新する関門を維持する。

### 読み取り経路と UI の照合

- gitea-env.mjs:71（ai_edu の `packages/issueflow/lib/gitea-env.mjs#L71`） は mirror/client/store と専用 volume のロックを組み、`start()` を呼ばない。gitea-store.mjs:1264（ai_edu の `packages/issueflow/lib/gitea-store.mjs#L1264`） の `view()` → `syncBriefly()` → `sync()` → `refresh()` → `mirror.fetch()` が初回の取得を行う。board-mirror.mjs:245（ai_edu の `packages/issueflow/lib/board-mirror.mjs#L245`） の `ensure()` は clone が無ければ bare repo を作り、同:340（ai_edu の `packages/issueflow/lib/board-mirror.mjs#L340`） の `fetch()` が base と棚ブランチを取得する。初期化は `start()` の回収処理に依存しない。
- board.mjs:756（ai_edu の `packages/issueflow/board.mjs#L756`） の `boardPayload(store)` は `store.view()` を呼ぶ。board.json・waiting・lifeline はここを通り、doc/search/catalog は documents.mjs:54（ai_edu の `packages/issueflow/lib/documents.mjs#L54`） の snapshot から `store.view()` を呼ぶ。history は boardPayload と documents の取得後に `store.history(files)` を呼ぶ。したがって空の volume からも、正しい query と有効な token/接続があれば表示の取得経路が成立する。初回 fetch が待機上限内に終わらなければ、理由付き 503 の後に再読込が要るため、検証には成功までの待ち方・打切りを記すとよい。
- `refresh()` は同じ bot の未マージの棚 PR を読み、snapshot に重ねる。gitea-client.mjs:113（ai_edu の `packages/issueflow/lib/gitea-client.mjs#L113`） の `whoami()` には `read:user` が要り、PR の作者を合わせるため既存 bot の新規読取 token を使う方針は合う。なお本人確認は store 内の `bot` にキャッシュされるので、Plan の「表示のたびに user API」は厳密には初回成功後も毎回 HTTP 要求するという意味ではない。
- 読取 GET からリモートの更新処理を呼ぶ経路は今回の静的照合では見つからない。`start()` を呼ばず、読取 scope の token を渡し、全ポートで GET/HEAD 以外をハンドラに渡さない設計は整合している。HEAD は既存ハンドラでは 405 になる（GET のみ処理）。現在の Plan は HEAD の成功を要件にしていないので矛盾にはしない。成功を求めるなら adapter の扱いを別途定義する。
- 保存可否を UI に伝える具体的な値は `source.writer=false`。`readOnlyReason` だけを変えたり `source` を消したりしても禁止にならない。共通 API とプロジェクト別 API の両方で同じ契約にする。VerifyList.tsx（ai_edu の `packages/issueflow/src/VerifyList.tsx`）・MemoBox.tsx（ai_edu の `packages/issueflow/src/MemoBox.tsx`）・DecidePage.tsx（ai_edu の `packages/issueflow/src/DecidePage.tsx`） はこの値で操作を無効にするが、ボタンを非表示にはしない（B1）。
- 本段の書き込みや書き込み用認証を暗黙に要求する記述は見つからない。検証 2a/2b の保存は旧棚から行うもの、token は Gitea 読取用、後続段の認証は明示的な対象外である。論点 2 の GET 認証は未決であり、書き込み認証とは別の論点として残っている。

### B2・B3 の修正を具体化するための補足

- documents.mjs:178（ai_edu の `packages/issueflow/lib/documents.mjs#L178`） は `records.get(params.get('key'))` を使う。`/api/projects/<id>/doc?key=I-0001` を両 repo で交互に読み、既知の題名と本文の固有語がそれぞれ一致することを確かめる。正の検証に加えて相手の語が含まれないことも見る。キャッシュを作った後にもう一度 A → B → A と読むと取り違えを拾いやすい。
- search は固有語の自己検索で `total >= 1` と期待する `results[].key/title`、相手語の検索で `total=0` を見る。catalog は `records[]` に自分の固定題名があり、相手の固定題名が無いことを見る。語は実際の値と URL エンコードを前提に用意する。`<相手の…語>` という未置換の文字列をそのままコマンドにしない。
- board.mjs:858（ai_edu の `packages/issueflow/board.mjs#L858`） の history は `?id=I-0001` を必須とする。返却 `files[]` は ID なので、両 repo に同じ ID があればこれだけでは分離を証明しない。両 repo の base に記録を commit しておき、`commits[]` の期待 SHA/件名等で帰属を判別する。履歴は base の履歴で、未マージ PR の commit は含まない。
- PC には stg の `gitea_default`/`gitea_nginx` があるとは限らない。検証 1a の設定例では PC から届く公開 API URL（この環境なら `:8929` 付き）と `connect` を省く構成等を明示し、stg 同居用設定と区別する。共通の store 構築と API の形は維持する。
- 2a の `/api/v1/user` は token と Host/TLS を保つ接続で確認する必要がある。curl を image に入れる設計にはなっていないため、Node と既存の pinned fetch を使う等、実際の image にある道具のコマンドを書く。`docker stats` だけでは OOM と再起動回数は分からないので、`docker inspect` の `State.OOMKilled`・`RestartCount`・health の確認も書く。

## 過去事例からの教訓

- P-0289（ai_edu の `plans/P-0289-plan-board-stg.md`） の 2026-10-17 の `read:user` 不足と、同居 Gitea への公開名/TLS と TCP 接続先の分離が反映されている。infra の同居 compose（ai_edu の `infra/docker-compose.stg.gitea-local.yml`）・Dockerfile（ai_edu の `infra/issueflow/Dockerfile`）・env 例（ai_edu の `.env.stg.example`） と今回の設計は一致する。
- P-0330（ai_edu の `plans/P-0330-issueflow.md`） の 0.13.0 publish 記録はあるが、このレビューでは Registry の tarball を取得していない。固定版だけを入れた image の import/dist/GET 試験を実装時に行う必要がある。ローカルソースとの静的照合でその試験を代替しない。
- 撤回された P-0337（ai_edu の `plans/P-0337-issueflow-decisions.md`） の「記録の正を git の外に置かない」と矛盾しない。置換・移管時の旧指摘は 移管先起票（ai_edu の `issues/I-0758-issueflow-move-to-issuehub.md`） にあり、今回の対象外という整理は維持されている。

## 実装レビュー

N/A。issuehub の実装は対象外。既存コードの変更要求ではなく、Plan が再利用する既存 API・UI・起動ライフサイクルの契約を照合した。

## 検証

- [x] HEAD が対象版 `997ad9cad9cf30707d3ad94a9ebbe597809fda10` であること、開始時の未追跡ファイルが指定 Review だけであることを確認。
- [x] 同じ対象版を持つローカル Review を検索し、指定の下書き以外に再利用可能な判定付き Codex Review が無いことを確認。
- [x] Plan 全文・回収する起票・前回 Review と末尾の対応・移管先起票・指定 diff を読んだ。
- [x] CLAUDE.md・指定手順・製品ごとの読み替え・git/review/plan-workflow/orchestration と文書記述ルール・Review テンプレートを読んだ。
- [x] Gitea store/env/client/mirror、board handler、documents/search、UI の保存可否、Docker/接続設定、関連 Plan と撤回理由を静的に照合。
- [x] メモリ上だけの文書 fixture で実際の `documentRequest()` を呼び、`/api/doc?id=I-0001` が 404、`/api/doc?key=I-0001` が期待する題名を返すことを確認。最初の `node -e` は PowerShell の引数引用で構文エラーとなったため、here-string を標準入力に渡して再実行し成功した。ファイルは作っていない。
- [x] 対象版から Plan と `packages/issueflow` にローカル差分が無いことを `git diff --quiet` で確認。
- Registry/Gitea への通信、Docker/stg の起動、実ブラウザ・メモリ・token 権限の実機試験は未実施。これらは Plan の検証として残る。ネットワークは使っていない。

## フォローアップ

- [ ] 取り込み側で B1〜B3 を修正し、新しい対象版で再レビューする。
- [ ] N1〜N3 の採否を記録する。見送る場合は取り込み側が規約どおり起票し、対応と判断ログに ID を残す。
- [ ] 人の未決の論点 1〜3 は既存の関門で決定し、別案の場合は Plan と検証を更新する。

NEEDS WORK

## 対応

2026-12-05 Claude Code（取り込み側）。指摘はすべて Plan に反映した（見送りなし）。

| 指摘 | 対応 |
|---|---|
| B1（`source` の調整ではボタンは消えず、無効になる） | 設計を「`board.json` の `source.writer` を `false`、`readOnlyReason` を置き換えて返す（入口の API と各ポートの両方）。ボタンは消さない」に直し、検証 1b の 4 行目を「保存のボタンが無効で押せない」にした |
| B2（`doc` は `key`・`history` は `id` が必須・分離の正の確認が無い） | 例と検証を `?key=I-0001`・`?id=I-0001` に直した。両方のリポジトリの固定の題名と固有の語（`hubonly7391`）を前提に書き、自分の記録が返ること・相手の語が 0 件・A → B → A の読み直し・一覧・履歴の sha を検証 1a の 3〜9 行目にした |
| B3（検証の間の状態の食い違い） | 検証 1a は、設定を変える行ごとに正しい設定へ戻して 200 を確かめる形にし、検証 1b はその状態から始めると書いた。検証 2a は停止の確認の後に起動し直して終え、検証 2b に続ける。開発 PC 用の設定（ポート付きの URL・`connect` なし）と stg 用の設定を分けて書いた。コンテナの中からの確認は、`/api/projects` が返す状態と bot の名前で見る形にし（設計に足した）、OOM・再起動・health は `docker inspect` の値で見る |
| N1（ガードのヘッダ付きの拒否・Gitea の変化の観測） | ヘッダ付きの POST・PUT・DELETE の拒否と、起動の前・最初の GET の後・再起動の後の `git ls-remote` の比較を検証 1a に足した。検証の間はいまの棚で保存しないと前提に書いた |
| N2（進捗表の参照の実セル） | PR 1・PR 2 の参照に `PR なし（…）` を今から書いた |
| N3（検証 2b の URL の関門） | 「書くまでこの検証は始めない」を前提に書いた |

「読み取り経路と UI の照合」の補足のうち、最初の取得が `start()` に頼らないこと・待ちの上限で 503 になること・本人確認は最初の取得で行うことを「現状コンテキスト」に反映し、
`HEAD` は棚が 405 を返すので、通すのは `GET` だけに直した。
