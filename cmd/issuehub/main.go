// issuehub のコマンド。サブコマンドは「名詞 動詞」の形で並べる (例外はバイナリ自身の serve・migrate・version と、開発用の dev)。
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
)

const usage = `使い方:
  バイナリ自身:
    issuehub serve                     サーバを動かす (ISSUEHUB_DATABASE_URL・ISSUEHUB_ADDR (既定 :6020))
    issuehub migrate                   未適用の migration を流す (ISSUEHUB_DATABASE_URL・ISSUEHUB_BACKUP_DIR)
    issuehub version                   自分の版と、ISSUEHUB_URL があればサーバの版を出す

  API を引く (ISSUEHUB_URL):
    issuehub records list <project> [--kind <種類>] [--json]
    issuehub <plans|reviews|issues|audits|flows> list <project> [--json]
    issuehub records get <project> <ID> [--at <改訂>] [--json]
    issuehub changesets list <project> [--json]

  コンテナの中でだけ (ISSUEHUB_DATABASE_URL):
    issuehub projects create <id> [--name <名前>] [--forge gitea|github --repo <owner>/<name>] [--base-branch <名前>]
    issuehub projects import <project> <git のディレクトリ> <sha> [--forge gitea|github --repo <owner>/<name>]
    issuehub projects export <project> <ディレクトリ> [--legacy]
    issuehub projects parity <project> <clone> <sha>
    issuehub projects freeze <id>      書き込みを止める (コミットした時点の版を出す)
    issuehub projects unfreeze <id>
    issuehub projects drop <id> --confirm <id>
                                       プロジェクトの全部を消す (凍結中は消さない)
    issuehub tokens create --project <id> --scope read|write --name <人>/<エージェント> [--expires <日数>]
                                       値を標準出力に 1 回だけ出す
    issuehub tokens revoke --project <id> <名前>
    issuehub tokens list --project <id> [--json]

  開発用 (DB を使わない):
    issuehub dev parity <clone> <sha>  リポジトリの clone の 1 つの commit の記録を中核で導き、commit 済みの生成物との違いを出す
    issuehub dev readmodel <clone> <sha> [<pulls.json>]
                                       その commit の記録から線・棚・ライフラインの読み取りモデルを JSON で出す
                                       (pulls.json は PR 番号 → {"merged": bool, "mergedAt": ISO} の PR の状態)
`

// errUsage は使い方の誤り (終了コード 2 で使い方を出す)。
var errUsage = errors.New("使い方が違う")

// exitError は終了コードだけを返す誤り (出力は済んでいる)。違いを見つけた検査は 1、動かせなかったときは 2。
type exitError int

func (e exitError) Error() string { return fmt.Sprintf("終了コード %d", int(e)) }

type env struct {
	stdout, stderr io.Writer
	getenv         func(string) string
}

type command func(e env, args []string) error

var commands = map[string]command{
	"serve":             cmdServe,
	"migrate":           cmdMigrate,
	"version":           cmdVersion,
	"records list":      cmdRecordsList(""),
	"plans list":        cmdRecordsList("plan"),
	"reviews list":      cmdRecordsList("review"),
	"issues list":       cmdRecordsList("issue"),
	"audits list":       cmdRecordsList("audit"),
	"flows list":        cmdRecordsList("flow"),
	"records get":       cmdRecordsGet,
	"changesets list":   cmdChangesetsList,
	"projects create":   cmdProjectsCreate,
	"projects import":   cmdProjectsImport,
	"projects export":   cmdProjectsExport,
	"projects parity":   cmdProjectsParity,
	"projects freeze":   cmdProjectsFreeze,
	"projects unfreeze": cmdProjectsUnfreeze,
	"projects drop":     cmdProjectsDrop,
	"tokens create":     cmdTokensCreate,
	"tokens revoke":     cmdTokensRevoke,
	"tokens list":       cmdTokensList,
	"dev parity":        cmdDevParity,
	"dev readmodel":     cmdDevReadmodel,
}

func main() {
	os.Exit(run(os.Args[1:], env{os.Stdout, os.Stderr, os.Getenv}))
}

func run(args []string, e env) int {
	var cmd command
	var rest []string
	if len(args) >= 2 {
		cmd, rest = commands[args[0]+" "+args[1]], args[2:]
	}
	if cmd == nil && len(args) >= 1 {
		cmd, rest = commands[args[0]], args[1:]
	}
	if cmd == nil {
		fmt.Fprint(e.stderr, usage)
		return 2
	}
	err := cmd(e, rest)
	var code exitError
	switch {
	case err == nil:
		return 0
	case errors.As(err, &code):
		return int(code)
	case errors.Is(err, errUsage), errors.Is(err, flag.ErrHelp):
		fmt.Fprint(e.stderr, usage)
		return 2
	}
	fmt.Fprintf(e.stderr, "issuehub %s: %v\n", commandName(args), err)
	return 2
}

func commandName(args []string) string {
	if len(args) >= 2 && commands[args[0]+" "+args[1]] != nil {
		return args[0] + " " + args[1]
	}
	return args[0]
}

// parseArgs は flag と位置の引数を、並びによらずに分ける (`import <p> <dir> <sha> --forge gitea` の形を許す)。
func parseArgs(fs *flag.FlagSet, args []string, positional int) ([]string, error) {
	fs.SetOutput(io.Discard)
	pos := []string{}
	for {
		if err := fs.Parse(args); err != nil {
			return nil, fmt.Errorf("%w: %v", errUsage, err)
		}
		args = fs.Args()
		if len(args) == 0 {
			break
		}
		pos = append(pos, args[0])
		args = args[1:]
	}
	if positional >= 0 && len(pos) != positional {
		return nil, errUsage
	}
	return pos, nil
}

func required(e env, name string) (string, error) {
	v := strings.TrimSpace(e.getenv(name))
	if v == "" {
		return "", fmt.Errorf("%s が無い", name)
	}
	return v, nil
}
