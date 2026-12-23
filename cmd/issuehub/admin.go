package main

import (
	"context"
	"flag"
	"fmt"
	"time"

	"issuehub/internal/store"
)

// コンテナの中でだけ動く管理のコマンド (API には出さない): プロジェクトの凍結・削除と token。

func withStore(e env, fn func(st *store.Store) error) error {
	st, err := openStore(e)
	if err != nil {
		return err
	}
	defer st.Close()
	return fn(st)
}

func cmdProjectsFreeze(e env, args []string) error {
	pos, err := parseArgs(flag.NewFlagSet("projects freeze", flag.ContinueOnError), args, 1)
	if err != nil {
		return err
	}
	return withStore(e, func(st *store.Store) error {
		v, already, err := st.FreezeProject(context.Background(), pos[0])
		if err != nil {
			return err
		}
		if already {
			fmt.Fprintf(e.stdout, "プロジェクト %s はもう凍結している (版 %d)\n", pos[0], v)
		} else {
			fmt.Fprintf(e.stdout, "プロジェクト %s を凍結した (版 %d)\n", pos[0], v)
		}
		return nil
	})
}

func cmdProjectsUnfreeze(e env, args []string) error {
	pos, err := parseArgs(flag.NewFlagSet("projects unfreeze", flag.ContinueOnError), args, 1)
	if err != nil {
		return err
	}
	return withStore(e, func(st *store.Store) error {
		changed, err := st.UnfreezeProject(context.Background(), pos[0])
		if err != nil {
			return err
		}
		if changed {
			fmt.Fprintf(e.stdout, "プロジェクト %s の凍結を外した\n", pos[0])
		} else {
			fmt.Fprintf(e.stdout, "プロジェクト %s は凍結していない\n", pos[0])
		}
		return nil
	})
}

func cmdProjectsDrop(e env, args []string) error {
	fs := flag.NewFlagSet("projects drop", flag.ContinueOnError)
	confirm := fs.String("confirm", "", "")
	pos, err := parseArgs(fs, args, 1)
	if err != nil {
		return err
	}
	if *confirm == "" {
		return fmt.Errorf("%w: --confirm <id> が要る", errUsage)
	}
	return withStore(e, func(st *store.Store) error {
		if err := st.DropProject(context.Background(), pos[0], *confirm); err != nil {
			return err
		}
		fmt.Fprintf(e.stdout, "プロジェクト %s を消した\n", pos[0])
		return nil
	})
}

func cmdTokensCreate(e env, args []string) error {
	fs := flag.NewFlagSet("tokens create", flag.ContinueOnError)
	project := fs.String("project", "", "")
	scope := fs.String("scope", "", "")
	name := fs.String("name", "", "")
	expires := fs.Int("expires", 0, "")
	person := fs.String("for", "", "")
	product := fs.String("agent", "", "")
	if _, err := parseArgs(fs, args, 0); err != nil {
		return err
	}
	if *project == "" || *scope == "" || *name == "" {
		return errUsage
	}
	if isSet(fs, "for") != isSet(fs, "agent") {
		return fmt.Errorf("%w: --for と --agent は両方付けるか、両方省く", errUsage)
	}
	var user store.User
	if isSet(fs, "for") {
		var err error
		if user, err = resolveUser(e, *person); err != nil {
			return err
		}
	}
	return withStore(e, func(st *store.Store) error {
		var value, note string
		var err error
		if isSet(fs, "for") {
			value, err = st.CreateAgentToken(context.Background(), *project, *name, *scope, *expires, *product, user)
			note = fmt.Sprintf("・%s for %s", *product, user.Subject())
		} else {
			value, err = st.CreateToken(context.Background(), *project, *name, *scope, *expires)
		}
		if err != nil {
			return err
		}
		// 値は標準出力に 1 回だけ出す (変数に入れて使う)。案内は標準エラーへ
		fmt.Fprintln(e.stdout, value)
		fmt.Fprintf(e.stderr, "token %s (%s・%s%s) を作った。値はこの 1 回しか出ない\n", *name, *project, *scope, note)
		return nil
	})
}

func cmdTokensRevoke(e env, args []string) error {
	fs := flag.NewFlagSet("tokens revoke", flag.ContinueOnError)
	project := fs.String("project", "", "")
	pos, err := parseArgs(fs, args, 1)
	if err != nil {
		return err
	}
	if *project == "" {
		return errUsage
	}
	return withStore(e, func(st *store.Store) error {
		if err := st.RevokeToken(context.Background(), *project, pos[0]); err != nil {
			return err
		}
		fmt.Fprintf(e.stdout, "token %s (%s) を取り消した\n", pos[0], *project)
		return nil
	})
}

func cmdTokensList(e env, args []string) error {
	fs := flag.NewFlagSet("tokens list", flag.ContinueOnError)
	project := fs.String("project", "", "")
	asJSON := fs.Bool("json", false, "")
	if _, err := parseArgs(fs, args, 0); err != nil {
		return err
	}
	if *project == "" {
		return errUsage
	}
	return withStore(e, func(st *store.Store) error {
		list, err := st.ListTokens(context.Background(), *project)
		if err != nil {
			return err
		}
		if *asJSON {
			return printJSON(e, list)
		}
		day := func(t *time.Time) string {
			if t == nil {
				return "—"
			}
			return t.In(store.Tokyo).Format("2006-01-02 15:04")
		}
		for _, t := range list {
			agent := ""
			if t.Agent != "" {
				agent = fmt.Sprintf("  %s for %s", t.Agent, t.OnBehalfOf)
			}
			fmt.Fprintf(e.stdout, "%s  %s  期限 %s  最後に使った %s%s\n", t.Name, t.Scope, day(t.ExpiresAt), day(t.LastUsedAt), agent)
		}
		fmt.Fprintf(e.stdout, "%d 件\n", len(list))
		return nil
	})
}
