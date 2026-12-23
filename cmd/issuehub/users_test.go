package main

import (
	"maps"
	"strings"
	"testing"

	"issuehub/core"
	"issuehub/internal/dbtest"
	"issuehub/internal/forgetest"
)

// forgeVars は偽の Gitea と GitHub を立て、someone (42) と stranger (43) を置いて、引く先を vars に足す。
func forgeVars(t *testing.T, vars map[string]string) (map[string]string, *forgetest.Server, *forgetest.Server) {
	t.Helper()
	gitea, github := forgetest.New(t, "gitea"), forgetest.New(t, "github")
	for _, s := range []*forgetest.Server{gitea, github} {
		s.PutUser("Someone", 42)
		s.PutUser("stranger", 43)
	}
	out := maps.Clone(vars)
	out["ISSUEHUB_GITEA_URL"], out["ISSUEHUB_GITHUB_API_URL"] = gitea.URL, github.URL
	return out, gitea, github
}

func refused(t *testing.T, vars map[string]string, want string, args ...string) {
	t.Helper()
	r := runWith(vars, args...)
	if r.code != 2 || r.stdout != "" || !strings.Contains(r.stderr, want) {
		t.Errorf("%v = %+v, want %q で止まる", args, r, want)
	}
}

// users grant は名前を forge で今の ID に引いて権限を付け、引けなければ何も付けない。
// 代理の token は grant されている人の分だけ、--for と --agent を両方付けたときだけ作れる。
func TestUsersAndAgentTokens(t *testing.T) {
	base := map[string]string{"ISSUEHUB_DATABASE_URL": dbtest.URL(t), "ISSUEHUB_BACKUP_DIR": t.TempDir()}
	mustRun(t, base, "migrate")
	mustRun(t, base, "projects", "create", core.CatalogProject)
	vars, gitea, github := forgeVars(t, base)
	token := func(args ...string) []string {
		return append([]string{"tokens", "create", "--project", core.CatalogProject, "--scope", "write", "--name", "someone/codex"}, args...)
	}
	refused(t, vars, "権限を持たない", token("--for", "github:someone", "--agent", "codex")...)
	refused(t, vars, "両方", token("--for", "github:someone")...)
	refused(t, vars, "両方", token("--agent", "codex")...)
	refused(t, vars, "claude-code・codex・other", token("--for", "github:someone", "--agent", "gemini")...)

	refused(t, vars, "利用者が無い", "users", "grant", "github:nobody", core.CatalogProject)
	refused(t, vars, "gitea:<ユーザー名>", "users", "grant", "someone", core.CatalogProject)
	refused(t, vars, "gitea:<ユーザー名>", "users", "grant", "gitlab:someone", core.CatalogProject)
	refused(t, vars, "gitea:<ユーザー名>", "users", "grant", "github#42", core.CatalogProject)
	refused(t, base, "ISSUEHUB_GITEA_URL", "users", "grant", "gitea:someone", core.CatalogProject)
	refused(t, vars, "プロジェクトが無い", "users", "grant", "github:someone", "nothing")
	github.FailNext("/users/", 1)
	refused(t, vars, "500", "users", "grant", "github:someone", core.CatalogProject)
	refused(t, vars, "権限を持たない", token("--for", "github:someone", "--agent", "codex")...)

	if r := mustRun(t, vars, "users", "grant", "github:someone", core.CatalogProject); !strings.Contains(r.stdout, "github#42") || !strings.Contains(r.stdout, "Someone") {
		t.Errorf("grant = %+v", r)
	}
	// 権限は forge と ID の組: 同じ名前・同じ ID の別の forge の人には付かない
	refused(t, vars, "権限を持たない", token("--for", "gitea:someone", "--agent", "codex")...)
	if r := mustRun(t, vars, token("--for", "github:someone", "--agent", "codex")...); !strings.HasPrefix(r.stdout, "ih_") || !strings.Contains(r.stderr, "github#42") {
		t.Errorf("代理の token の案内 = %q", r.stderr)
	}
	if r := mustRun(t, vars, "tokens", "list", "--project", core.CatalogProject); !strings.Contains(r.stdout, "codex for github#42") {
		t.Errorf("tokens list = %q", r.stdout)
	}
	mustRun(t, vars, "users", "grant", "gitea:someone", core.CatalogProject)
	mustRun(t, vars, "users", "revoke", "github:someone", core.CatalogProject)
	refused(t, vars, "付いていない", "users", "revoke", "github:someone", core.CatalogProject)
	// forge から消えた人・forge に繋がらないときも、ID で外せる
	gitea.DropUser("someone")
	refused(t, vars, "gitea#<ユーザー ID>", "users", "revoke", "gitea:someone", core.CatalogProject)
	mustRun(t, base, "users", "revoke", "gitea#42", core.CatalogProject)
}
