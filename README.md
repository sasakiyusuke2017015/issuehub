# issuehub

> **この README は仮。** 書き込みの口（token・`issues new`・`records push`・メモなど）は作業ブランチ `feature/extract-issueflow-pr3` の内容で、`main` にはまだ無い。「動かす」の手順は通して確かめていない。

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

既にある記録を取り込むときは、`projects create` の代わりに git の clone と commit を渡す:

```bash
./issuehub projects import demo /path/to/clone <40 桁の sha> --forge github --repo <owner>/<name>
```

### 4. サーバを動かす

```bash
./issuehub serve
```

`ISSUEHUB_ADDR`（既定 `:6020`）で待ち受ける。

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
| API を引く（読む） | `ISSUEHUB_URL` | `records list / get / line / checkout / status`・`plans / issues / audits / flows / reviews list`・`backlog list`・`turn list`・`audit list`・`changesets list`・`reviews kit` |
| API に書く | `ISSUEHUB_URL`・`ISSUEHUB_TOKEN` | `issues / plans / audits / flows / reviews new`・`records push`・`records row / step / decide / …`（記録への操作）・`notes add / promote / rm` |
| 管理（DB に直接） | `ISSUEHUB_DATABASE_URL` | `projects create / import / export / parity / freeze / unfreeze / drop`・`tokens create / revoke / list` |

記録の本文を編集する流れは、取り出して直して送る:

```bash
./issuehub records checkout demo P-0001 --dir work
./issuehub records status work
./issuehub records push work -m "完了条件を足す"
```

`dev parity`・`dev readmodel` は DB を使わない開発用（clone の 1 つの commit の記録を中核で導く）。

## API

`/api/v1/` の下。定義は [internal/api/openapi.json](internal/api/openapi.json) で、動いているサーバの `/api/v1/openapi.json` からも引ける。

- 読む口（GET）は認証なし
- 書く口（POST）は `Authorization: Bearer <token>`。token はプロジェクトごとで、範囲は `read` か `write`。token ごとに 1 分 600 回まで
- 一覧は `limit`（既定 50・上限 100）と `cursor` でページ分けする
- 誤りはどの状態の番号でも同じ形（`Error`）で返す

## ディレクトリ

| パス | 役割 |
|---|---|
| [cmd/issuehub/](cmd/issuehub/) | コマンドの入口（サブコマンドの解釈・API を引く側） |
| [core/](core/) | 記録の中核。Markdown の文書を読み、検査し、表と生成物を導く（DB を使わない） |
| [internal/api/](internal/api/) | HTTP の API と OpenAPI の定義 |
| [internal/store/](internal/store/) | DB への読み書き・取り込みと書き出し・番号・token |
| [internal/db/](internal/db/) | migration の適用と、適用の前の dump |
| [internal/readmodel/](internal/readmodel/)・[internal/parity/](internal/parity/) | 読み取りモデルの導出と、commit 済みの生成物との照合 |
| [migrations/](migrations/) | 連番の SQL（バイナリに埋め込む） |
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
docker run -d --name issuehub-test-pg -e POSTGRES_PASSWORD=test -p 127.0.0.1:55432:5432 postgres:16
export ISSUEHUB_TEST_DATABASE_URL=postgres://postgres:test@127.0.0.1:55432/postgres
go test ./...
```

このリポジトリ自身の記録（`outputs/`）の検査:

```bash
pnpm issueflow sync
pnpm issueflow check
```

`pnpm issueflow` は隣に置いた ai_edu の clone（`../ai_edu/packages/issueflow`）を読む（[package.json](package.json)）。

## 開発の決まり

エージェントと進めるときの決まり（Plan とレビューの流れ・git・書き方）は [CLAUDE.md](CLAUDE.md) と [.claude/rules/](.claude/rules/)。
