# issuehub

> **この README は仮。** 「動かす」の手順は通して確かめていない。

課題の記録（起票・Plan・Review・Audit・フロー・検証台帳）とメモを PostgreSQL に持ち、HTTP の API とコマンドで読み書きするサービス。

- 記録 1 件は Markdown の文書 1 つ。番号（`P-0001`・`I-0001` など）はサーバが振る
- 書き込みのたびにサーバが文書を検査し、系譜・進捗表・フローの表を導出する
- プロジェクトごとに記録を分けて持つ。git のリポジトリにある記録（`outputs/`）は取り込みで入れ、書き出しで Markdown に戻せる
- サーバ・migration・管理の操作・API を引くコマンドは、Go のバイナリ `issuehub` 1 つのサブコマンド

設計の正本は [P-0001](outputs/plans/P-0001-extract-issueflow.md)。開発の今の状態と次にやることは [HANDOVER.md](HANDOVER.md)。

## 要るもの

| もの | 版 | 使う所 |
|---|---|---|
| Go | [go.mod](go.mod) の版 | build・テスト |
| PostgreSQL | 16 | 記録の正本 |
| `pg_dump` | サーバと同じ版 | `issuehub migrate`（適用の前に dump を取る） |
| Node.js と pnpm | — | このリポジトリ自身の記録の検査（`pnpm issueflow`）と、照合の fixture の作り直しだけ。issuehub の実行には要らない |

## 動かす

コマンドは 1 行ずつ流す。環境変数の入れ方は bash の例（PowerShell は `$env:NAME = "値"`）。

### 1. build

```bash
go build ./cmd/issuehub
```

リポジトリの直下に `issuehub` ができる。

### 2. DB を用意して migration を流す

手元で試すときの PostgreSQL の例:

```bash
docker run -d --name issuehub-pg -e POSTGRES_PASSWORD=dev -p 127.0.0.1:5432:5432 postgres:16
```

```bash
export ISSUEHUB_DATABASE_URL=postgres://postgres:dev@127.0.0.1:5432/postgres
export ISSUEHUB_BACKUP_DIR=/path/to/backup
./issuehub migrate
```

`migrate` は未適用の migration（[migrations/](migrations/)）があれば、先に `pg_dump` を `ISSUEHUB_BACKUP_DIR` に取ってから適用する。dump が取れなければ適用しない。
接続の指定に書けるパスワードは URL の userinfo だけ（ほかは `PGPASSWORD` か `.pgpass`）。

### 3. プロジェクトと token を作る

DB に直接繋ぐ管理の操作（`ISSUEHUB_DATABASE_URL` が要る）:

```bash
./issuehub projects create demo --name "デモ"
./issuehub tokens create --project demo --scope write --name alice/claude
```

`tokens create` は token の値を標準出力に 1 回だけ出す。

人の代わりにエージェントが書く token は、その人に権限を付けてから、人と製品を付けて作る（版の「書いた人」に製品と人が残り、権限を外すと書けなくなる）:

```bash
./issuehub users grant github:alice demo
./issuehub tokens create --project demo --scope write --name alice/claude-code --for github:alice --agent claude-code
```

`users grant` と `--for` は、名前を forge の API で今のユーザー ID に引き、権限を ID に結ぶ（引けなければ止まる）。forge の環境変数は下の `serve` と同じ。

既にある記録を取り込むときは、`projects create` の代わりに git の clone と commit を渡す:

```bash
./issuehub projects import demo /path/to/clone <40 桁の sha> --forge github --repo <owner>/<name>
```

### 4. サーバを動かす

```bash
./issuehub serve
```

`ISSUEHUB_ADDR`（既定 `:6020`）で待ち受ける。口は `/api/v1/`（API）・`/mcp`（MCP）・`/hooks/gitea`（Gitea の webhook）の 3 つで、ほかは 404。

forge（Gitea・GitHub）の PR の状態を取るときの環境変数（値はリポジトリに書かない）:

| 環境変数 | 中身 |
|---|---|
| `ISSUEHUB_GITEA_URL` | Gitea の URL。無ければ Gitea のプロジェクトの照会は誤りになる |
| `ISSUEHUB_GITEA_TOKEN` | Gitea を読むだけの token（空でもよい） |
| `ISSUEHUB_GITHUB_TOKEN` | GitHub の pull request を読むだけの fine-grained token（空でもよい） |
| `ISSUEHUB_GITHUB_API_URL` | GitHub の API の URL（既定 `https://api.github.com`） |
| `ISSUEHUB_PR_POLL_MINUTES` | 定期の照会の間隔（分。既定 10。`0` で止める。起動の直後に 1 回流す） |
| `ISSUEHUB_MCP_ORIGINS` | MCP の口がブラウザのページから受ける `Origin`（`https://board.example:6010` の形。空白かカンマで区切る。既定は空で、`Origin` の付いた要求をすべて 403 にする） |
| `ISSUEHUB_WEBHOOK_SECRET_<ID>` | プロジェクトの Gitea の webhook の秘密（`<ID>` はプロジェクトの ID の英字を大文字に、`-` を `_` にしたもの）。無いプロジェクトへの配信は 401 |

GitHub の webhook は受けない（GitHub のプロジェクトは定期の照会だけで PR を取る）。

### 5. コマンドで読み書きする

```bash
export ISSUEHUB_URL=http://127.0.0.1:6020
export ISSUEHUB_TOKEN=<tokens create が出した値>
./issuehub issues new demo login-timeout --title "ログインがタイムアウトする"
./issuehub records list demo
./issuehub records get demo I-0001
```

## コマンド

引数なしの `issuehub` が全部の使い方を出す。口は 4 種類:

| 口 | 要る環境変数 | 主なコマンド |
|---|---|---|
| バイナリ自身 | `ISSUEHUB_DATABASE_URL` | `serve`・`migrate`・`version` |
| API を引く（読む） | `ISSUEHUB_URL` | `records list / get / line / checkout / status`・`plans / issues / audits / flows / reviews list`・`backlog list`・`turn list`・`audit list`・`changesets list`・`reviews kit`・`tools list / get / history`・`tools proposals list / get`・`kits get` |
| API に書く | `ISSUEHUB_URL`・`ISSUEHUB_TOKEN` | `issues / plans / audits / flows / reviews new`・`records push`・`records row / step / decide / …`（記録への操作）・`notes add / promote / rm`・`tools new / state / scope / delete`・`tools propose / proposal-update / proposal-rebase`・`kits new / add / remove / pin / value` |
| 管理（DB に直接） | `ISSUEHUB_DATABASE_URL` | `projects create / import / export / parity / freeze / unfreeze / drop`・`tokens create / revoke / list`・`users grant / revoke`・`tools new / state / scope / delete --as <人>`・`tools accept / reject --as <人>`・`prs sync`（PR の状態とマージ済みの PR の変更ファイルを forge から読み直す。forge の環境変数は `serve` と同じ） |

記録の本文を編集する流れは、取り出して直して送る:

```bash
./issuehub records checkout demo P-0001 --dir work
./issuehub records status work
./issuehub records push work -m "完了条件を足す"
```

### 道具の棚

エージェントの道具（コマンド・エージェント・スキル・フックなど）と、それを入れる構成（入れ先のリポジトリごとの道具と値の一覧）は、専用のプロジェクト `tools` に記録として持つ。`tools`・`kits` のコマンドは `<project>` を省くと `tools` を使う。

プロジェクトと token を作り（token は書くプロジェクトごと）、道具の文書を 1 つ用意する:

```bash
./issuehub projects create tools --name "道具の棚"
./issuehub users grant github:alice tools
export ISSUEHUB_TOKEN=$(./issuehub tokens create --project tools --scope write --name alice/tools)
cat > code-reviewer.md <<'EOF'
# {{id}}: code-reviewer

| 項目 | 値 |
|---|---|
| 種類 | agent |
| パック | レビュー |
| 状態 | 試用 |
| 範囲 | プロジェクト限定: demo |

## 説明

差分を読んで指摘を返す。

## 変数

| 名前 | 意味 | 例 |
|---|---|---|
| BASE_BRANCH | 差分を取る基準のブランチ | main |

## ファイル

### .claude/agents/code-reviewer.md

~~~
{{var:BASE_BRANCH}} からの差分を読む。
~~~
EOF
```

道具と構成を作り、道具の最新の改訂を固定して入れる。`tools new`・`kits new` は、作った ID を標準出力に出す:

```bash
tool=$(./issuehub tools new code-reviewer --from code-reviewer.md)
kit=$(./issuehub kits new demo)
./issuehub kits value "$kit" BASE_BRANCH main        # 道具の変数の値
./issuehub kits add "$kit" "$tool"
./issuehub tools get "$tool"                         # 本文と、改訂・世代・入れている構成ごとの版の遅れ
```

- 状態・範囲の変更と削除（`tools state / scope / delete`）は、`tools get` で読んだ改訂と世代を `--revision`・`--generation` で渡す。読んだ後に変わっていれば 409 で止まる
- `tools state / scope`・`kits pin / value` に今と同じ値を渡すと、改訂を足さずに、変わらなかったことと今の改訂を出して終わる
- `採用`・`廃止`・`共通` に触る変更は人だけが行える。token（エージェントの token も）では 403 になり、`users grant` した人が、サーバの中で `--as <forge>:<ユーザー名>` を付けて行う

道具の本文への変更案は、道具を変えずに**改訂の候補**として送り、人が採ると道具の新しい改訂になる。`採用` のままの道具の中身は、この道でだけ変えられる:

```bash
./issuehub tools get "$tool" > proposal.md 2> read.txt                # 本文は標準出力、改訂と世代は標準エラーに出る
revision=$(sed -n '1s/.* 改訂 \([0-9]*\) .*/\1/p' read.txt)
gen=$(sed -n '1s/.*世代 //p' read.txt)
"${EDITOR:-vi}" proposal.md                                           # 変える所を直す
n=$(./issuehub tools propose "$tool" --revision "$revision" --generation "$gen" --from proposal.md -m "観点を足す")   # 候補の番号を出す
```

候補を読んでから採る。`--version` には、直前に読んだ候補の版を渡す:

```bash
./issuehub tools proposals get "$n" > proposal.md 2> read.txt         # 文書と、候補の版・世代・検査の結果・触れた部分
cat proposal.md read.txt
version=$(sed -n '1s/.* 版 \([0-9]*\)・.*/\1/p' read.txt)
./issuehub tools proposal-rebase "$n" --version "$version" --generation "$gen"   # 最新の改訂に付け替える (元の改訂が最新なら何も変えない)
./issuehub tools proposals get "$n" > proposal.md 2> read.txt         # 付け替えた文書と、今の版
cat proposal.md read.txt
version=$(sed -n '1s/.* 版 \([0-9]*\)・.*/\1/p' read.txt)
./issuehub tools accept "$n" --version "$version" --generation "$gen" --as github:alice   # サーバの中で、人だけ
```

構成が固定した改訂は、採っても変わらない。新しい改訂に替えるときは、道具を読んでから固定し直す:

```bash
./issuehub tools get "$tool" > code-reviewer.md 2> read.txt
revision=$(sed -n '1s/.* 改訂 \([0-9]*\) .*/\1/p' read.txt)
./issuehub kits pin "$kit" "$tool" "$revision" --generation "$gen"
```

- 候補を作る・直す（`tools proposal-update`）・付け替えるは token でもできる。採る・断る（`tools accept / reject`）は人だけで、サーバの中で `--as` を付けて行う
- 元の改訂の後に道具が変わっていても、候補と道具が違う部分（名前・`パック`・節・ファイル 1 つずつ）を変えていれば、そのまま採れる。両方が同じ部分を変えていれば 409 で止まるので、`tools proposal-rebase` で最新の改訂に付け替え、両方の行が並んだ所を `tools proposal-update` で直してから採る
- 開いた候補がある道具は消せない（先に採るか断る）

版と候補のメッセージは、認証の無い読む口に出て、後から直せない。プロジェクト `tools` では、メッセージ（`records push -m`・`tools propose -m`）と、版のメッセージに写る起票とメモの題名（1 行に直す前の、送られた行のまま見る。メモは題名を取った行だけ）に、issuehub の token の形か、`-----BEGIN` で始まる行・見出し・表のセル（`# <名前>: <値>` の見出しは、値も見る）があると、道具と構成の本文と同じに 422 で断る。

`dev parity`・`dev readmodel` は DB を使わない開発用（clone の 1 つの commit の記録を中核で導く）。`dev sign-webhook --project <id> <file>` は、今のディレクトリの `./.env` の `ISSUEHUB_WEBHOOK_SECRET_<ID>` で webhook の本文の署名（`X-Gitea-Signature` の値）だけを出す。

## API

`/api/v1/` の下。定義は [internal/api/openapi.json](internal/api/openapi.json) で、動いているサーバの `/api/v1/openapi.json` からも引ける。

- 読む口（GET）は認証なし（API だけ。MCP は読む道具も token が要る）
- 書く口（POST）は `Authorization: Bearer <token>`。token はプロジェクトごとで、範囲は `read` か `write`。人を代理する token は、その人の権限が外されていれば書けない。token ごとに 1 分 600 回まで
- 一覧は `limit`（既定 50・上限 100）と `cursor` でページ分けする
- 誤りはどの状態の番号でも同じ形（`Error`）で返す
- 道具の改訂の候補（`/api/v1/projects/tools/proposals`）を読み書きする口は API だけで、MCP には無い

MCP（`/mcp`）は Streamable HTTP でセッションを持たない（POST だけ。まとめた要求（配列）は受けない）。受ける版は `2025-06-18` と `2025-11-25` で、`MCP-Protocol-Version` は付けなくてよく、付けたら値が 1 つでこの 2 つのどちらかのときだけ受ける（ほかと空・複数の値は 400）。`Origin` の付いた要求は、`ISSUEHUB_MCP_ORIGINS` に並べた `Origin` からだけ受ける（要求の `Host` とは照らさない。一覧に無ければ 403、一覧が空なら `Origin` の付いた要求はすべて 403）。`Origin` を送らない要求（curl・コマンド・MCP のクライアント）は受ける。JSON-RPC の `id` は文字列か整数で、`id` の無い要求は `notifications/` の知らせだけを 202 で受ける（ほかは 400）。認証は API と同じ token で、読む道具は `read`、書く道具は `write` の範囲が要り、回数の上限は API と合わせて数える。道具の入力の形は openapi.json の定義から作り、保存のときの検査と誤りの `code` は API と同じ。入口の検査は次が API と違う:

- MCP は引数のどこかに `null` があれば 400 にする（既定にするなら欄を省く）。API の本文の `null` は、欄を省いたのと同じに扱う。道具と構成の操作（`tool-*`・`kit-*`）・改訂の候補の操作（`proposal-*`）と、道具と構成の作成の `title` は、API でも `null` を 400 にする
- 記録を作るときに `id` を入れると、MCP は 422（`id_assigned_by_server`）、API は 400 を返す

Gitea の webhook（`/hooks/gitea`）は署名（`X-Gitea-Signature`）を確かめ、pull request の出来事（`X-Gitea-Event` が `pull_request` か `pull_request_sync`。ヘッダが無ければ本文に `pull_request.number` があるもの）を受けたら PR を forge から読み直して表を直す。同じ配信の ID（`X-Gitea-Delivery`）は 2 回目に何もしない。確認待ち・`audit list` の「済んでいる疑い」とずれは、PR の状態の写しと取った時刻（`fetchedAt`）を返す（forge が止まっていても最後に取った値で返す）。

## ディレクトリ

| パス | 役割 |
|---|---|
| [cmd/issuehub/](cmd/issuehub/) | コマンドの入口（サブコマンドの解釈・API を引く側） |
| [core/](core/) | 記録の中核。Markdown の文書を読み、検査し、表と生成物を導く（DB を使わない） |
| [internal/api/](internal/api/) | HTTP の API と OpenAPI の定義 |
| [internal/store/](internal/store/) | DB への読み書き・取り込みと書き出し・番号・token・PR の状態の写し |
| [internal/forge/](internal/forge/) | Gitea と GitHub の PR と利用者を読む口と、webhook の署名 |
| [internal/prsync/](internal/prsync/) | PR の照会（定期の照会・`prs sync`・webhook を受けた読み直し） |
| [internal/forgetest/](internal/forgetest/) | 試験の偽の Gitea と偽の GitHub |
| [internal/db/](internal/db/) | migration の適用と、適用の前の dump |
| [internal/readmodel/](internal/readmodel/)・[internal/parity/](internal/parity/) | 読み取りモデルの導出と、commit 済みの生成物との照合 |
| [migrations/](migrations/) | 連番の SQL（バイナリに埋め込む） |
| [fixtures/](fixtures/) | Plan の検証の手順で送る本文（書き込み・MCP・webhook） |
| [tools/](tools/) | 照合の fixture を作るスクリプト（Node） |
| [outputs/](outputs/README.md) | このリポジトリ自身の課題の記録（Plan・Review・起票・フロー） |

## 検査

```bash
gofmt -l .
go build ./...
go vet ./...
go test ./...
```

CI（[.github/workflows/go.yml](.github/workflows/go.yml)）も同じものを流す。

DB を使うテストは `ISSUEHUB_TEST_DATABASE_URL`（DB を作れる利用者の接続先）が無ければ飛ばす。手元で流すとき:

```bash
docker run -d --name issuehub-test-pg -e POSTGRES_PASSWORD=test --tmpfs /var/lib/postgresql/data:rw,size=1g -p 127.0.0.1:55432:5432 postgres:16 -c fsync=off -c synchronous_commit=off -c full_page_writes=off -c max_wal_size=256MB
export ISSUEHUB_TEST_DATABASE_URL=postgres://postgres:test@127.0.0.1:55432/postgres
go test ./...
```

この PostgreSQL は試験専用。データをメモリに置き、ディスクへの同期を切っているので速く、コンテナを止めると中身は消える。

このリポジトリ自身の記録（`outputs/`）の検査:

```bash
pnpm issueflow sync
pnpm issueflow check
```

`pnpm issueflow` は隣に置いた ai_edu の clone（`../ai_edu/packages/issueflow`）を読む（[package.json](package.json)）。

## 開発の決まり

エージェントと進めるときの決まり（Plan とレビューの流れ・git・書き方）は [CLAUDE.md](CLAUDE.md) と [.claude/rules/](.claude/rules/)。
