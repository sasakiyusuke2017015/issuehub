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
    issuehub serve                     サーバを動かす (ISSUEHUB_DATABASE_URL・ISSUEHUB_ADDR (既定 :6020))。API (/api/v1/)・MCP (/mcp)・
                                       Gitea の webhook (/hooks/gitea。秘密は ISSUEHUB_WEBHOOK_SECRET_<プロジェクトの ID>) を配り、
                                       ISSUEHUB_PR_POLL_MINUTES (既定 10。0 で止める) ごとに PR の状態を照会する
                                       (ISSUEHUB_GITEA_URL・ISSUEHUB_GITEA_TOKEN・ISSUEHUB_GITHUB_TOKEN)。MCP がブラウザのページから
                                       受ける Origin は ISSUEHUB_MCP_ORIGINS (既定は空で、Origin の付いた要求を断る)
    issuehub migrate                   未適用の migration を流す (ISSUEHUB_DATABASE_URL・ISSUEHUB_BACKUP_DIR)
    issuehub version                   自分の版と、ISSUEHUB_URL があればサーバの版を出す

  API を引く (ISSUEHUB_URL):
    issuehub records list <project> [--kind <種類>] [--json]
    issuehub <plans|issues|audits|flows> list <project> [--json]
    issuehub reviews list <project> [--target <ID>] [--target-sha <40 桁>] [--no-verdict] [--json]
    issuehub records line <project> <ID> [--json]   記録の ID からフローを引く
    issuehub backlog list <project> [--by flow] [--summary] [--json]
                                       承認済みで残りのある Plan (--by flow は実装の持ち主のフローごと)
    issuehub turn list <project> [--json]   人の番 (残っている検証・未決の論点・確認待ち・レビュー待ち)
    issuehub audit list <project> [--json]  棚卸しの報告 (期限超過・保留のトリガー・PR の状態との食い違い・済んでいる疑い。何も書かない)
    issuehub records get <project> <ID> [--at <改訂>] [--json]
    issuehub changesets list <project> [--json]
    issuehub records checkout <project> <ID>... [--dir <dir>]
                                       記録を <dir>/<置き場>/<ID>-<slug>.md に取り出す (控えは <dir>/.issuehub/state.json。一式の置き場には書かない。
                                       別のプロジェクトか別の世代 (作り直した後) の控えがある置き場には書かないので、別の <dir> に取り出す。
                                       控えと違うファイルがあれば何も書かずに止まる。slug が変わった記録の前のファイルは消さずに残す)
    issuehub records status [<dir>]    取り出した本文の SHA-256 と比べて変わったファイルを出す
    issuehub reviews kit <project> <Review の ID> --dir <dir>
                                       ネットワークの無いレビュアーに渡す一式を、空か無い <dir> に取り出す (控えは <dir>/kit.json)

  API に書く (ISSUEHUB_URL・ISSUEHUB_TOKEN。--json で結果を JSON で出す。操作は --base <版> --base-generation <世代> か --base-generation <世代> だけを付けられる):
    issuehub issues new <project> <slug> [--title <題名>] [--from <ファイル>]
    issuehub <plans|audits|flows> new <project> <slug> [--title <題名>] [--from <ファイル>]
                                       本文を省くと題名だけの形、題名を省くと slug を題名にする (本文の ID は {{id}})。
                                       Plan は ## 系譜 に「回収 | <起票の ID>」を書いた本文を --from で渡す (題名だけの Plan は
                                       どのフローにも入らないので 422)
    issuehub reviews new <project> (--target <ID>@<改訂> | --target-sha <40 桁> --base-sha <40 桁> [--pr <番号>] [--plan <Plan の ID>])
                         [--kind review|code-review] [--slug <slug>] [--from <ファイル>]   依頼中の下書きを作る
    issuehub records push [<dir>] -m <メッセージ> [--draft <Review の ID>] [--dry-run]
                                       取り出したファイルの変更を 1 つの変更のまとまりで送る (一式からは下書きの Review だけで、
                                       その ID を --draft で渡す (kit.json の下書きと違えば送らない)。
                                       計画レビューの判定は、対象版が Plan の今の改訂のときだけ計画行に写す)。
                                       --dry-run は検査まで行って入れない (予行も write の token が要る。read の token は 403)
    issuehub notes add <project> (<本文> | --from <ファイル>)
    issuehub notes promote <project> <N-ID>   メモの題名で起票を作る (メモは残す)
    issuehub notes rm <project> <N-ID>
    issuehub records row <project> <Plan の ID か V> <行 ID> --state <状態> [--ref <参照>]
    issuehub records step <project> <Plan の ID か V> <検証の ID> <番号> --ok [<備考>] | --ng <備考> | --clear
    issuehub records step <project> <Plan の ID か V> <検証の ID> --all-ok
    issuehub records confirm <project> <フローの ID> <#PR> [<備考>]
    issuehub records decide <project> <Plan の ID> <論点の ID> <選択肢> --reason <理由>
    issuehub records log-decision <project> <Plan の ID> <判断> <理由>
    issuehub records withdraw <project> <Plan の ID> [--undo]
    issuehub records wontdo <project> <起票の ID> (<理由> | --undo)
    issuehub records priority <project> <Plan か起票の ID> <優先度>
    issuehub records issue-update <project> <起票の ID> [--title <題名>] [--body-file <ファイル>]
    issuehub records ng-issue <project> <Plan の ID か V> <検証の ID> <番号> --title <題名>
    issuehub records skip <project> <Plan の ID か V> <検証の ID> <理由>
    issuehub records due <project> <Plan の ID か V> <検証の ID> <YYYY-MM-DD>

  道具の棚 (P-0005。<project> は省くと tools。読むものは ISSUEHUB_URL、書くものは ISSUEHUB_URL・ISSUEHUB_TOKEN。--json で JSON):
    issuehub tools new [<project>] <slug> --from <ファイル> [--as <人>]
    issuehub tools list [<project>]
    issuehub tools get [<project>] <T-ID> [--revision <改訂>]
                                       本文を標準出力に、改訂・版・世代と、入れている構成ごとの版の遅れを標準エラーに出す
    issuehub tools history [<project>] <T-ID か K-ID>   改訂ごとの日時・書いた人
    issuehub tools state [<project>] <T-ID> <候補|試用|採用|廃止> --revision <読んだ改訂> --generation <読んだ世代> [--as <人>]
    issuehub tools scope [<project>] <T-ID> <範囲> --revision <読んだ改訂> --generation <読んだ世代> [--as <人>]
                                       範囲は 共通 か 'プロジェクト限定: <プロジェクト名>'
    issuehub tools delete [<project>] <T-ID> --revision <読んだ改訂> --generation <読んだ世代> [--as <人>]
                                       --as <forge>:<ユーザー名> は、コンテナの中で (ISSUEHUB_DATABASE_URL・serve と同じ forge の設定) その人として
                                       DB に直接書く (users grant した人だけ)。採用・廃止・共通に触る変更は token では 403 で、--as なら通る
    issuehub tools propose <T-ID> --revision <元にした改訂> --generation <読んだ世代> --from <ファイル> [-m <メッセージ>]
                                       道具の本文への変更案 (改訂の候補) を作り、候補の ID を標準出力に出す。道具は人が採るまで変わらない。
                                       メッセージは後から直せないので、秘密らしい文字列 (token か鍵の形) があれば 422
    issuehub tools proposals list [--tool <T-ID>] [--state <open|accepted|rejected|all>]   省くと開いた候補だけ
    issuehub tools proposals get <候補の ID>
                                       文書を標準出力に、候補の版・世代・元の改訂・検査の結果 (採ると出る断り・知らせ)・触れた部分・
                                       付け替えで食い違った部分の両方の変更を標準エラーに出す
    issuehub tools proposal-update <候補の ID> --version <読んだ版> --generation <読んだ世代> --from <ファイル>   文書を直す
    issuehub tools proposal-rebase <候補の ID> --version <読んだ版> --generation <読んだ世代>
                                       元の改訂を道具の最新の改訂に付け替える。両方が変えた部分は両方の行を並べ、直すまで採れない
    issuehub tools accept <候補の ID> --version <読んだ版> --generation <読んだ世代> --as <人>   採って道具の新しい改訂にする
    issuehub tools reject <候補の ID> --version <読んだ版> --generation <読んだ世代> --as <人>   断る
                                       採る・断るは人だけ (token は 403)。候補のコマンドは <project> を取らない
    issuehub kits new [<project>] <入れ先の名前> [--slug <slug>]   slug を省くと入れ先の名前
    issuehub kits get [<project>] <K-ID>   本文を標準出力に、改訂・版・世代と、道具ごとの版の遅れを標準エラーに出す
    issuehub kits add [<project>] <K-ID> <T-ID> [<改訂>] [--generation <読んだ世代>]   改訂を省くと最新を入れる。改訂を付けるなら世代も要る
    issuehub kits remove [<project>] <K-ID> <T-ID> [--generation <読んだ世代>]
    issuehub kits pin [<project>] <K-ID> <T-ID> <改訂> --generation <読んだ世代>
    issuehub kits value [<project>] <K-ID> <名前> <値> [--generation <読んだ世代>]   ハイフンで始まる値は、値の前に -- を置く
                                       tools state・tools scope・kits pin・kits value は、値が今と同じなら改訂を足さずに今の改訂を出す

  コンテナの中でだけ (ISSUEHUB_DATABASE_URL):
    issuehub projects create <id> [--name <名前>] [--forge gitea|github --repo <owner>/<name>] [--base-branch <名前>]
    issuehub projects import <project> <git のディレクトリ> <sha> [--forge gitea|github --repo <owner>/<name>]
    issuehub projects export <project> <ディレクトリ> [--legacy]
    issuehub projects parity <project> <clone> <sha>
    issuehub projects check <project>  今の改訂を書き込みと同じ入力で検査し、誤りを出す (何も書かない。誤りがあれば終了コード 1)
    issuehub projects freeze <id>      書き込みを止める (コミットした時点の版を出す)
    issuehub projects unfreeze <id>
    issuehub projects drop <id> --confirm <id>
                                       プロジェクトの全部を消す (凍結中は消さない)
    issuehub users grant <forge>:<ユーザー名> <project>
                                       人にプロジェクトへ書く権限を付ける (<forge> は gitea か github。名前は forge の API でユーザー ID に引き、
                                       権限は ID に結ぶ。引けなければ止まる。forge の設定は serve と同じ)
    issuehub users revoke (<forge>:<ユーザー名> | <forge>#<ユーザー ID>) <project>
    issuehub tokens create --project <id> --scope read|write --name <人>/<エージェント> [--expires <日数>]
                         [--for <forge>:<ユーザー名> --agent claude-code|codex|other]
                                       値を標準出力に 1 回だけ出す (--expires は 1〜36500。省くか 0 なら期限なし)。
                                       --for と --agent は、権限のある人の代わりにその製品が書く token にする (両方付けるか両方省く。
                                       その人の権限を外すと書けなくなる)
    issuehub tokens revoke --project <id> <名前>
    issuehub tokens list --project <id> [--json]
    issuehub prs sync <project> [--json]
                                       確認待ち・レビュー待ち・終端でないコード行が指す PR を、最後に取った状態によらず forge から読み直す
                                       (forge の設定は serve と同じ)

  開発用 (DB を使わない):
    issuehub dev parity <clone> <sha>  リポジトリの clone の 1 つの commit の記録を中核で導き、commit 済みの生成物との違いを出す
    issuehub dev readmodel <clone> <sha> [<pulls.json>]
                                       その commit の記録から線・棚・ライフラインの読み取りモデルを JSON で出す
                                       (pulls.json は PR 番号 → {"merged": bool, "mergedAt": ISO} の PR の状態)
    issuehub dev sign-webhook --project <id> <本文のファイル>
                                       Gitea の webhook の署名を出す (秘密は ./.env の ISSUEHUB_WEBHOOK_SECRET_<ID>。秘密は出さない)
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
	"reviews list":      cmdReviewsList,
	"records line":      cmdRecordsLine,
	"backlog list":      cmdBacklogList,
	"records checkout":  cmdRecordsCheckout,
	"records status":    cmdRecordsStatus,
	"records push":      cmdRecordsPush,
	"reviews kit":       cmdReviewsKit,
	"turn list":         cmdTurnList,
	"audit list":        cmdAuditList,
	"issues list":       cmdRecordsList("issue"),
	"audits list":       cmdRecordsList("audit"),
	"flows list":        cmdRecordsList("flow"),
	"records get":       cmdRecordsGet,
	"changesets list":   cmdChangesetsList,
	"projects create":   cmdProjectsCreate,
	"projects import":   cmdProjectsImport,
	"projects export":   cmdProjectsExport,
	"projects parity":   cmdProjectsParity,
	"projects check":    cmdProjectsCheck,
	"projects freeze":   cmdProjectsFreeze,
	"projects unfreeze": cmdProjectsUnfreeze,
	"projects drop":     cmdProjectsDrop,
	"tokens create":     cmdTokensCreate,
	"tokens revoke":     cmdTokensRevoke,
	"tokens list":       cmdTokensList,
	"users grant":       cmdUsersGrant,
	"users revoke":      cmdUsersRevoke,
	"dev parity":        cmdDevParity,
	"dev readmodel":     cmdDevReadmodel,
	"prs sync":          cmdPrsSync,
	"dev sign-webhook":  cmdDevSignWebhook,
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
		// errUsage を包んだ誤りは何が違うかを持つので、使い方の後ろ (端末で最後に見える行) に出す
		if err != errUsage && !errors.Is(err, flag.ErrHelp) {
			fmt.Fprintf(e.stderr, "issuehub %s: %v\n", commandName(args), err)
		}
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
			if errors.Is(err, flag.ErrHelp) {
				return nil, err
			}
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
