package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"strconv"
	"strings"
	"text/tabwriter"

	"issuehub/core"
	"issuehub/internal/store"
)

// 道具と構成のコマンド (P-0005): tools・kits。書くものは API へ ISSUEHUB_TOKEN で送る。--as を付けた tools の書き込みだけは、
// コンテナの中で DB に直接、人の主体で書く (人の門に当たる変更を通すのはこの経路とブラウザだけ)。

// catalogArgs は位置の引数の先頭の <project> を補う (省くと tools)。省いた形の引数は min〜max 個。
// 省いたかは、記録の ID で始まるコマンド (byID) は先頭が ID か、ほかは個数で決める。
func catalogArgs(pos []string, byID bool, min, max int) ([]string, error) {
	omitted := len(pos) == min
	if byID {
		omitted = len(pos) > 0 && (core.IsToolID(pos[0]) || core.IsKitID(pos[0]))
	}
	if omitted {
		pos = append([]string{core.CatalogProject}, pos...)
	}
	if len(pos) < min+1 || len(pos) > max+1 {
		return nil, errUsage
	}
	return pos, nil
}

// catalogWriter は書き込みの送り先: API か、--as の人の主体で DB に直接。
type catalogWriter struct {
	op       func(project, id, op string, in store.OpInput) (store.WriteResult, error)
	create   func(project string, in store.RecordInput) (store.WriteResult, error)
	proposal func(number int, op string, in store.ProposalOpInput) (store.WriteResult, error)
}

func apiWriter(e env) (catalogWriter, error) {
	base, err := apiBase(e)
	return catalogWriter{
		op: func(project, id, op string, in store.OpInput) (store.WriteResult, error) {
			return postJSON(e, projectPath(base, project, "records", id, "ops", op), in)
		},
		create: func(project string, in store.RecordInput) (store.WriteResult, error) {
			return postJSON(e, projectPath(base, project, "records"), in)
		},
		proposal: func(number int, op string, in store.ProposalOpInput) (store.WriteResult, error) {
			return postJSON(e, projectPath(base, core.CatalogProject, "proposals", strconv.Itoa(number), "ops", op), in)
		},
	}, err
}

// withCatalogWriter は fn に送り先を渡す。as が nil なら API。
func withCatalogWriter(e env, as *string, fn func(w catalogWriter) error) error {
	if as == nil {
		w, err := apiWriter(e)
		if err != nil {
			return err
		}
		return fn(w)
	}
	return withStore(e, func(st *store.Store) error {
		user, err := resolveUser(e, *as)
		if err != nil {
			return err
		}
		ctx := context.Background()
		meta := func(project string) (store.WriteMeta, error) {
			who, err := st.ManagerPrincipal(ctx, project, user)
			return store.WriteMeta{Who: who, Channel: "api"}, err
		}
		return fn(catalogWriter{
			op: func(project, id, op string, in store.OpInput) (store.WriteResult, error) {
				m, err := meta(project)
				if err != nil {
					return store.WriteResult{}, directError(err)
				}
				res, err := st.Op(ctx, project, id, op, m, in)
				return res, directError(err)
			},
			create: func(project string, in store.RecordInput) (store.WriteResult, error) {
				m, err := meta(project)
				if err != nil {
					return store.WriteResult{}, directError(err)
				}
				res, err := st.CreateRecord(ctx, project, m, in)
				return res, directError(err)
			},
			proposal: func(number int, op string, in store.ProposalOpInput) (store.WriteResult, error) {
				m, err := meta(core.CatalogProject)
				if err != nil {
					return store.WriteResult{}, directError(err)
				}
				res, err := st.ProposalOp(ctx, core.CatalogProject, number, op, m, in)
				return res, directError(err)
			},
		})
	})
}

// directError は DB に直接書いたときと、送る前にコマンドが見つけた断りを、API から受けたときと同じ形の文 (状態と code と詳細) にする。
func directError(err error) error {
	var se *store.Error
	if !errors.As(err, &se) {
		return err
	}
	text := fmt.Sprintf("%s (%d %s)", se.Message, se.Status, se.Code)
	if se.Details != nil {
		d, _ := json.Marshal(se.Details)
		text += " " + string(d)
	}
	return errors.New(text)
}

// catalogOpCommand は操作の口のコマンド。省いた形の位置の引数は min〜max 個 (先頭が記録の ID)。--revision・--generation は
// 省いても今の値で補わずに送り、要る操作はサーバが断る。asFlag は --as を受けるか。
func catalogOpCommand(op string, min, max int, asFlag, revision bool, build func(pos []string, in *store.OpInput) error) command {
	return func(e env, args []string) error {
		fs := flag.NewFlagSet(op, flag.ContinueOnError)
		asJSON := fs.Bool("json", false, "")
		generation := fs.String("generation", "", "")
		var as, person *string
		var rev *int
		if asFlag {
			person = fs.String("as", "", "")
		}
		if revision {
			rev = fs.Int("revision", 0, "")
		}
		pos, err := parseArgs(fs, args, -1)
		if err != nil {
			return err
		}
		if pos, err = catalogArgs(pos, true, min, max); err != nil {
			return err
		}
		if isSet(fs, "generation") && *generation == "" {
			return fmt.Errorf("%w: --generation が空", errUsage)
		}
		in := store.OpInput{BaseGeneration: *generation}
		if isSet(fs, "revision") {
			in.Revision = rev
		}
		if isSet(fs, "as") {
			as = person
		}
		if err := build(pos[2:], &in); err != nil {
			return err
		}
		return withCatalogWriter(e, as, func(w catalogWriter) error {
			res, err := w.op(pos[0], pos[1], op, in)
			if err != nil {
				return err
			}
			return printWrite(e, res, *asJSON)
		})
	}
}

// kitToolArgs は `<T-ID> [<改訂>]` を読む。
func kitToolArgs(pos []string, in *store.OpInput) error {
	in.Tool = pos[0]
	if len(pos) == 2 {
		n, err := strconv.Atoi(pos[1])
		if err != nil || n < 1 {
			return fmt.Errorf("%w: 改訂は 1 以上の番号: %q", errUsage, pos[1])
		}
		in.Revision = &n
	}
	return nil
}

// cmdToolsNew は `tools new [<project>] <slug> --from <ファイル> [--as <forge>:<ユーザー名>]`。
func cmdToolsNew(e env, args []string) error {
	fs := flag.NewFlagSet("tools new", flag.ContinueOnError)
	from := fs.String("from", "", "")
	person := fs.String("as", "", "")
	asJSON := fs.Bool("json", false, "")
	pos, err := parseArgs(fs, args, -1)
	if err != nil {
		return err
	}
	if pos, err = catalogArgs(pos, false, 1, 1); err != nil {
		return err
	}
	body, err := readFrom(*from)
	if err != nil {
		return err
	}
	if body == nil {
		return fmt.Errorf("%w: --from に道具の文書のファイルを付ける", errUsage)
	}
	var as *string
	if isSet(fs, "as") {
		as = person
	}
	return withCatalogWriter(e, as, func(w catalogWriter) error {
		res, err := w.create(pos[0], store.RecordInput{Kind: "tool", Slug: pos[1], Body: *body})
		if err != nil {
			return err
		}
		return printWrite(e, res, *asJSON)
	})
}

// cmdKitsNew は `kits new [<project>] <入れ先の名前> [--slug <slug>]`。入れ先の名前から構成の本文を組む。slug を省くと入れ先の名前。
func cmdKitsNew(e env, args []string) error {
	fs := flag.NewFlagSet("kits new", flag.ContinueOnError)
	slug := fs.String("slug", "", "")
	asJSON := fs.Bool("json", false, "")
	pos, err := parseArgs(fs, args, -1)
	if err != nil {
		return err
	}
	if pos, err = catalogArgs(pos, false, 1, 1); err != nil {
		return err
	}
	body, err := core.NewKitText("{{id}}", pos[1])
	if err != nil {
		return err
	}
	in := store.RecordInput{Kind: "kit", Slug: pos[1], Body: body}
	if isSet(fs, "slug") {
		in.Slug = *slug
	}
	return withCatalogWriter(e, nil, func(w catalogWriter) error {
		res, err := w.create(pos[0], in)
		if err != nil {
			if !isSet(fs, "slug") && strings.Contains(err.Error(), "invalid_slug") {
				return fmt.Errorf("%w (入れ先の名前を slug に使えないので --slug <slug> を付ける)", err)
			}
			return err
		}
		return printWrite(e, res, *asJSON)
	})
}

// cmdCatalogGet は `tools get`・`kits get`。本文を標準出力に、改訂・版・世代と版の遅れを標準エラーに出す (/pins を 1 回だけ引く)。
func cmdCatalogGet(revisionFlag bool) command {
	return func(e env, args []string) error {
		fs := flag.NewFlagSet("get", flag.ContinueOnError)
		asJSON := fs.Bool("json", false, "")
		var rev *int
		if revisionFlag {
			rev = fs.Int("revision", 0, "")
		}
		pos, err := parseArgs(fs, args, -1)
		if err != nil {
			return err
		}
		if pos, err = catalogArgs(pos, true, 1, 1); err != nil {
			return err
		}
		base, err := apiBase(e)
		if err != nil {
			return err
		}
		u := projectPath(base, pos[0], "records", pos[1], "pins")
		if isSet(fs, "revision") {
			u += "?at=" + strconv.Itoa(*rev)
		}
		var doc store.RecordPins
		if err := getJSON(u, &doc); err != nil {
			return err
		}
		if *asJSON {
			return printJSON(e, doc)
		}
		fmt.Fprint(e.stdout, doc.Body)
		fmt.Fprintf(e.stderr, "%s 改訂 %d (最新 %d)・版 %d・世代 %s\n", doc.ID, doc.At, doc.Revision, doc.Version, doc.Generation)
		for _, p := range doc.Pins {
			fmt.Fprintf(e.stderr, "  %s 固定 %d・最新 %d・遅れ %d\n", p.Kit+p.Tool, p.Revision, p.Latest, p.Lag)
		}
		return nil
	}
}

// cmdToolsHistory は道具の改訂の一覧 (新しい順。改訂ごとの日時・書いた人・口・版)。
func cmdToolsHistory(e env, args []string) error {
	fs := flag.NewFlagSet("tools history", flag.ContinueOnError)
	asJSON := fs.Bool("json", false, "")
	pos, err := parseArgs(fs, args, -1)
	if err != nil {
		return err
	}
	if pos, err = catalogArgs(pos, true, 1, 1); err != nil {
		return err
	}
	base, err := apiBase(e)
	if err != nil {
		return err
	}
	items, err := allPages[store.Revision](projectPath(base, pos[0], "records", pos[1], "revisions"), nil)
	if err != nil {
		return err
	}
	if *asJSON {
		return printJSON(e, items)
	}
	w := tabwriter.NewWriter(e.stdout, 0, 4, 2, ' ', 0)
	for _, r := range items {
		fmt.Fprintf(w, "%d\t%s\t%s\t%s\t版 %d\n", r.Revision, r.CreatedAt.In(store.Tokyo).Format("2006-01-02 15:04"), r.Author, r.Channel, r.Version)
	}
	return w.Flush()
}

func init() {
	commands["tools new"] = cmdToolsNew
	commands["tools list"] = func(e env, args []string) error {
		fs := flag.NewFlagSet("tools list", flag.ContinueOnError)
		fs.Bool("json", false, "")
		if pos, err := parseArgs(fs, args, -1); err == nil && len(pos) == 0 {
			args = append([]string{core.CatalogProject}, args...)
		}
		return cmdRecordsList("tool")(e, args)
	}
	commands["tools get"] = cmdCatalogGet(true)
	commands["tools history"] = cmdToolsHistory
	commands["tools state"] = catalogOpCommand("tool-state", 2, 2, true, true, func(pos []string, in *store.OpInput) error { in.State = pos[0]; return nil })
	commands["tools scope"] = catalogOpCommand("tool-scope", 2, 2, true, true, func(pos []string, in *store.OpInput) error { in.Scope = pos[0]; return nil })
	commands["tools delete"] = catalogOpCommand("tool-delete", 1, 1, true, true, func([]string, *store.OpInput) error { return nil })
	commands["kits new"] = cmdKitsNew
	commands["kits get"] = cmdCatalogGet(false)
	commands["kits add"] = catalogOpCommand("kit-add", 2, 3, false, false, kitToolArgs)
	commands["kits remove"] = catalogOpCommand("kit-remove", 2, 2, false, false, kitToolArgs)
	commands["kits pin"] = catalogOpCommand("kit-pin", 3, 3, false, false, kitToolArgs)
	commands["kits value"] = catalogOpCommand("kit-value", 3, 3, false, false, func(pos []string, in *store.OpInput) error {
		in.Name, in.Value = pos[0], &pos[1]
		return nil
	})
}
