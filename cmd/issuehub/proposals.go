package main

import (
	"flag"
	"fmt"
	"io"
	"net/url"
	"strconv"
	"strings"
	"text/tabwriter"

	"issuehub/core"
	"issuehub/internal/store"
)

// 改訂の候補のコマンド (P-0005)。候補はプロジェクト tools だけにあるので <project> を取らない。作る・直す・付け替えるは API へ
// ISSUEHUB_TOKEN で送り、採る・断るだけが --as (コンテナの中で、人の主体で DB に直接) を受ける。
// 読んだ改訂・版・世代は、省くと今の値で補わずに、何も送らず使い方の誤りにする。

// readFlags は、読んだ番号 (--revision か --version) と、読んだ世代 (--generation) のフラグ。
type readFlags struct {
	fs         *flag.FlagSet
	name       string
	number     *int
	generation *string
}

func newReadFlags(fs *flag.FlagSet, name string) readFlags {
	return readFlags{fs, name, fs.Int(name, 0, ""), fs.String("generation", "", "")}
}

func (r readFlags) check() error {
	switch {
	case !isSet(r.fs, r.name):
		return fmt.Errorf("%w: --%s が要る (読んだ番号を付ける)", errUsage, r.name)
	case *r.number < 1:
		return fmt.Errorf("%w: --%s は 1 以上の番号: %d", errUsage, r.name, *r.number)
	case *r.generation == "":
		return fmt.Errorf("%w: --generation が要る (一緒に読んだ世代を付ける)", errUsage)
	}
	return nil
}

// proposalNumber は候補の ID (1 からの整数の、十進の決まった書き方)。
func proposalNumber(arg string) (int, error) {
	n, err := strconv.ParseInt(arg, 10, 32)
	if err != nil || n < 1 || strconv.FormatInt(n, 10) != arg {
		return 0, fmt.Errorf("%w: 候補の ID は 1 以上の番号: %q", errUsage, arg)
	}
	return int(n), nil
}

func proposalBody(from string) (*string, error) {
	body, err := readFrom(from)
	if err == nil && body == nil {
		err = fmt.Errorf("%w: --from に候補の文書のファイルを付ける", errUsage)
	}
	return body, err
}

// cmdToolsPropose は `tools propose <T-ID> --revision <改訂> --generation <世代> --from <ファイル> [-m <メッセージ>]`。候補の番号を標準出力に出す。
func cmdToolsPropose(e env, args []string) error {
	fs := flag.NewFlagSet("tools propose", flag.ContinueOnError)
	read := newReadFlags(fs, "revision")
	from := fs.String("from", "", "")
	message := fs.String("m", "", "")
	asJSON := fs.Bool("json", false, "")
	pos, err := parseArgs(fs, args, 1)
	if err != nil {
		return err
	}
	if err := read.check(); err != nil {
		return err
	}
	body, err := proposalBody(*from)
	if err != nil {
		return err
	}
	base, err := apiBase(e)
	if err != nil {
		return err
	}
	res, err := postJSON(e, projectPath(base, core.CatalogProject, "proposals"), store.ProposalsInput{BaseGeneration: *read.generation,
		Proposals: []store.ProposalInput{{Tool: pos[0], Revision: read.number, Body: body, Message: *message}}})
	if err != nil {
		return err
	}
	if !*asJSON {
		fmt.Fprintln(e.stdout, res.Proposals[0].Number)
	}
	return printWrite(e, res, *asJSON)
}

// proposalOpCommand は候補 1 つへの操作のコマンド。from は文書を送る操作か、asFlag は --as を受けるか。
func proposalOpCommand(op string, from, asFlag bool) command {
	return func(e env, args []string) error {
		fs := flag.NewFlagSet(op, flag.ContinueOnError)
		read := newReadFlags(fs, "version")
		asJSON := fs.Bool("json", false, "")
		var file, as, person *string
		if from {
			file = fs.String("from", "", "")
		}
		if asFlag {
			person = fs.String("as", "", "")
		}
		pos, err := parseArgs(fs, args, 1)
		if err != nil {
			return err
		}
		number, err := proposalNumber(pos[0])
		if err != nil {
			return err
		}
		if err := read.check(); err != nil {
			return err
		}
		in := store.ProposalOpInput{BaseGeneration: *read.generation, Version: read.number}
		if from {
			if in.Body, err = proposalBody(*file); err != nil {
				return err
			}
		}
		if isSet(fs, "as") {
			as = person
		}
		return withCatalogWriter(e, as, func(w catalogWriter) error {
			res, err := w.proposal(number, op, in)
			if err != nil {
				return err
			}
			return printWrite(e, res, *asJSON)
		})
	}
}

// cmdToolsProposals は `tools proposals list` と `tools proposals get`。
func cmdToolsProposals(e env, args []string) error {
	if len(args) > 0 {
		switch args[0] {
		case "list":
			return cmdProposalsList(e, args[1:])
		case "get":
			return cmdProposalsGet(e, args[1:])
		}
	}
	return errUsage
}

func cmdProposalsList(e env, args []string) error {
	fs := flag.NewFlagSet("tools proposals list", flag.ContinueOnError)
	filters := map[string]*string{"tool": fs.String("tool", "", ""), "state": fs.String("state", "", "")}
	asJSON := fs.Bool("json", false, "")
	if _, err := parseArgs(fs, args, 0); err != nil {
		return err
	}
	base, err := apiBase(e)
	if err != nil {
		return err
	}
	q := url.Values{}
	for name, v := range filters {
		if isSet(fs, name) {
			q.Set(name, *v)
		}
	}
	items, err := allPages[store.ProposalMeta](projectPath(base, core.CatalogProject, "proposals"), q)
	if err != nil {
		return err
	}
	if *asJSON {
		return printJSON(e, items)
	}
	w := tabwriter.NewWriter(e.stdout, 0, 4, 2, ' ', 0)
	for _, p := range items {
		state := p.State
		if p.Unresolved {
			state += " (直していない印)"
		}
		message, _, _ := strings.Cut(p.Message, "\n")
		fmt.Fprintf(w, "%d\t%s\t版 %d\t元の改訂 %d\t最新 %s\t%s\t%s\t%s\t%s\n", p.Number, p.Tool, p.Version, p.BaseRevision, latestRevision(p), state,
			p.CreatedAt.In(store.Tokyo).Format("2006-01-02 15:04"), p.CreatedBy, message)
	}
	return w.Flush()
}

func latestRevision(p store.ProposalMeta) string {
	if p.LatestRevision == nil {
		return "無し (道具は消えている)"
	}
	return strconv.Itoa(*p.LatestRevision)
}

// cmdProposalsGet は候補の文書を標準出力に、採る前に読むもの (版・世代・検査の結果・触れた部分・付け替えの両方の側の変更) を標準エラーに出す。
func cmdProposalsGet(e env, args []string) error {
	fs := flag.NewFlagSet("tools proposals get", flag.ContinueOnError)
	asJSON := fs.Bool("json", false, "")
	pos, err := parseArgs(fs, args, 1)
	if err != nil {
		return err
	}
	number, err := proposalNumber(pos[0])
	if err != nil {
		return err
	}
	base, err := apiBase(e)
	if err != nil {
		return err
	}
	var doc store.ProposalDoc
	if err := getJSON(projectPath(base, core.CatalogProject, "proposals", strconv.Itoa(number)), &doc); err != nil {
		return err
	}
	if *asJSON {
		return printJSON(e, doc)
	}
	fmt.Fprint(e.stdout, doc.Body)
	printProposal(e.stderr, doc)
	return nil
}

func printProposal(w io.Writer, doc store.ProposalDoc) {
	fmt.Fprintf(w, "候補 %d (%s) 版 %d・%s・世代 %s\n", doc.Number, doc.Tool, doc.Version, doc.State, doc.Generation)
	fmt.Fprintf(w, "元の改訂 %d・道具の最新の改訂 %s・検査したときの最新の改訂 %d\n", doc.BaseRevision, latestRevision(doc.ProposalMeta), doc.CheckedRevision)
	if doc.LatestRevision != nil && *doc.LatestRevision != doc.CheckedRevision && doc.State == "open" {
		fmt.Fprintln(w, "検査の後に道具が変わったので、下の検査の結果は古い (採るときに検査し直す)")
	}
	when := func(what, who string, at string) { fmt.Fprintf(w, "%s: %s %s\n", what, at, who) }
	when("作った", doc.CreatedBy, doc.CreatedAt.In(store.Tokyo).Format("2006-01-02 15:04"))
	if doc.UpdatedBy != nil && doc.UpdatedAt != nil {
		when("最後に変えた", *doc.UpdatedBy, doc.UpdatedAt.In(store.Tokyo).Format("2006-01-02 15:04"))
	}
	if doc.ClosedBy != nil && doc.ClosedAt != nil {
		when("閉じた", *doc.ClosedBy, doc.ClosedAt.In(store.Tokyo).Format("2006-01-02 15:04"))
	}
	if doc.AcceptedRevision != nil {
		fmt.Fprintf(w, "採った改訂: %d\n", *doc.AcceptedRevision)
	}
	if doc.Message != "" {
		fmt.Fprintf(w, "メッセージ: %s\n", doc.Message)
	}
	if doc.Unresolved {
		fmt.Fprintln(w, "直していない印: 付け替えで食い違った所を tools proposal-update で直すまで採れない")
	}
	if len(doc.Check.Refusals) == 0 {
		fmt.Fprintln(w, "採ると出る断り: 無し")
	} else {
		fmt.Fprintf(w, "採ると出る断り: %d 件\n", len(doc.Check.Refusals))
		for _, r := range doc.Check.Refusals {
			fmt.Fprintf(w, "  %s\n", r)
		}
	}
	for _, n := range doc.Check.Notices {
		fmt.Fprintf(w, "知らせ: %s\n", n)
	}
	if c := doc.Check.Contents; c == nil {
		fmt.Fprintln(w, "文書を読み取れないので、触れた部分と読み取った数は出ない")
	} else {
		fmt.Fprintln(w, "候補が元の改訂から変えた部分:")
		if len(doc.Check.Touched) == 0 {
			fmt.Fprintln(w, "  無し")
		}
		for _, p := range doc.Check.Touched {
			fmt.Fprintf(w, "  %s %s\n", changeWord[p.Change], p)
		}
		fmt.Fprintf(w, "読み取った数: 変数 %d・依存 %d・登録 %d・ファイル %d (%s)\n", c.Vars, c.Deps, c.Registrations, len(c.Files), strings.Join(c.Files, "・"))
	}
	for _, r := range doc.Check.Rebased {
		fmt.Fprintf(w, "改訂 %d から %d への付け替えで食い違った部分:\n", r.Base, r.Latest)
		for _, p := range r.Parts {
			fmt.Fprintf(w, "  %s\n", p)
			if p.Values != nil {
				fmt.Fprintf(w, "    元 %q・最新 %q・候補 %q\n", p.Values.Base, p.Values.Latest, p.Values.Proposal)
				continue
			}
			printSide(w, "最新", p.Latest)
			printSide(w, "候補", p.Proposal)
		}
	}
}

var changeWord = map[string]string{core.ChangeAdded: "足した", core.ChangeChanged: "変えた", core.ChangeRemoved: "消した"}

func printSide(w io.Writer, who string, c core.SideChange) {
	newline := ""
	if c.FinalNewline != nil {
		newline = " (末尾の改行なし)"
		if *c.FinalNewline {
			newline = " (末尾の改行あり)"
		}
	}
	fmt.Fprintf(w, "    %s: %s%s\n", who, changeWord[c.Change], newline)
	for _, l := range c.Lines {
		fmt.Fprintf(w, "      %s\n", l)
	}
}

func init() {
	commands["tools propose"] = cmdToolsPropose
	commands["tools proposals"] = cmdToolsProposals
	commands["tools proposal-update"] = proposalOpCommand("proposal-update", true, false)
	commands["tools proposal-rebase"] = proposalOpCommand("proposal-rebase", false, false)
	commands["tools accept"] = proposalOpCommand("proposal-accept", false, true)
	commands["tools reject"] = proposalOpCommand("proposal-reject", false, true)
}
