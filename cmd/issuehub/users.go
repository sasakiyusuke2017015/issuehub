package main

import (
	"context"
	"flag"
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"issuehub/internal/forge"
	"issuehub/internal/store"
)

var subjectRe = regexp.MustCompile(`^(gitea|github)#([1-9][0-9]{0,17})$`)

// resolveUser は <forge>:<ユーザー名> を forge の API で今の ID に引く。引けなければ止まる (名前のまま権限を結ばない)。
func resolveUser(e env, arg string) (store.User, error) {
	kind, name, ok := strings.Cut(arg, ":")
	if !ok || name == "" || (kind != "gitea" && kind != "github") {
		return store.User{}, fmt.Errorf("%w: 人は gitea:<ユーザー名> か github:<ユーザー名>: %q", errUsage, arg)
	}
	client, ok := forgesFromEnv(e.getenv)[kind].(forge.UserReader)
	if !ok {
		return store.User{}, fmt.Errorf("%s の利用者を引くには ISSUEHUB_GITEA_URL が要る", kind)
	}
	u, err := client.User(context.Background(), name)
	if err != nil {
		return store.User{}, fmt.Errorf("%s を引けない: %w", arg, err)
	}
	return store.User{Forge: kind, ID: u.ID, Login: u.Login}, nil
}

func cmdUsersGrant(e env, args []string) error {
	pos, err := parseArgs(flag.NewFlagSet("users grant", flag.ContinueOnError), args, 2)
	if err != nil {
		return err
	}
	u, err := resolveUser(e, pos[0])
	if err != nil {
		return err
	}
	return withStore(e, func(st *store.Store) error {
		if err := st.GrantUser(context.Background(), pos[1], u); err != nil {
			return err
		}
		fmt.Fprintf(e.stdout, "%s (%s) にプロジェクト %s へ書く権限を付けた\n", u.Subject(), u.Login, pos[1])
		return nil
	})
}

// cmdUsersRevoke は権限を外す。改名・退会した人と forge に繋がらないときのために、ID (<forge>#<ID>) でも受ける。
func cmdUsersRevoke(e env, args []string) error {
	pos, err := parseArgs(flag.NewFlagSet("users revoke", flag.ContinueOnError), args, 2)
	if err != nil {
		return err
	}
	var u store.User
	if m := subjectRe.FindStringSubmatch(pos[0]); m != nil {
		u.Forge = m[1]
		u.ID, _ = strconv.ParseInt(m[2], 10, 64)
	} else if u, err = resolveUser(e, pos[0]); err != nil {
		return fmt.Errorf("%w (名前で引けないときは gitea#<ユーザー ID> か github#<ユーザー ID> で外せる)", err)
	}
	return withStore(e, func(st *store.Store) error {
		if err := st.RevokeUser(context.Background(), pos[1], u); err != nil {
			return err
		}
		fmt.Fprintf(e.stdout, "%s のプロジェクト %s の権限を外した\n", u.Subject(), pos[1])
		return nil
	})
}
