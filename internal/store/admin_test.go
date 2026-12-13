package store

import (
	"strings"
	"testing"
	"time"
)

func TestTokenLifecycle(t *testing.T) {
	s := newStore(t)
	if err := s.CreateProject(ctx, ProjectSpec{ID: "p"}); err != nil {
		t.Fatal(err)
	}
	value, err := s.CreateToken(ctx, "p", "sasaki/cli", "write", 0)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(value, tokenPrefix) || len(value) < 40 {
		t.Fatalf("token の形が違う (長さ %d)", len(value))
	}
	// DB には値を持たない
	var n int
	if err := s.Pool.QueryRow(ctx, "SELECT count(*) FROM api_tokens WHERE hash = $1 OR name = $1", value).Scan(&n); err != nil || n != 0 {
		t.Fatalf("DB に値がある: %d %v", n, err)
	}
	var dump string
	if err := s.Pool.QueryRow(ctx, "SELECT string_agg(t::text, ' ') FROM api_tokens t").Scan(&dump); err != nil || strings.Contains(dump, value) {
		t.Fatalf("DB の行に値がある")
	}
	who, err := s.Authenticate(ctx, value)
	if err != nil || who.Name != "sasaki/cli" || who.Project != "p" || who.Scope != "write" {
		t.Fatalf("認証: %+v %v", who, err)
	}
	list, err := s.ListTokens(ctx, "p")
	if err != nil || len(list) != 1 || list[0].LastUsedAt == nil {
		t.Fatalf("最後に使った時刻が無い: %+v %v", list, err)
	}
	// 同じ名前はプロジェクトの中で 1 つ。別のプロジェクトなら同じ名前でよい
	if _, err := s.CreateToken(ctx, "p", "sasaki/cli", "read", 0); storeError(t, err).Status != 409 {
		t.Fatalf("同じ名前が通った: %v", err)
	}
	if err := s.CreateProject(ctx, ProjectSpec{ID: "q"}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.CreateToken(ctx, "q", "sasaki/cli", "read", 0); err != nil {
		t.Fatal(err)
	}
	if _, err := s.CreateToken(ctx, "p", "名前だけ", "read", 0); storeError(t, err).Status != 422 {
		t.Fatalf("形の違う名前が通った: %v", err)
	}
	if _, err := s.CreateToken(ctx, "p", "a/b", "admin", 0); storeError(t, err).Status != 422 {
		t.Fatalf("語彙の外の権限が通った: %v", err)
	}
	if err := s.RevokeToken(ctx, "p", "sasaki/cli"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Authenticate(ctx, value); storeError(t, err).Status != 401 {
		t.Fatalf("取り消した token が通った: %v", err)
	}
	if err := s.RevokeToken(ctx, "p", "sasaki/cli"); storeError(t, err).Status != 404 {
		t.Fatalf("2 回目の取り消し: %v", err)
	}
	// 取り消した後は同じ名前で作り直せる
	if _, err := s.CreateToken(ctx, "p", "sasaki/cli", "read", 0); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Authenticate(ctx, "ih_nothing"); storeError(t, err).Status != 401 {
		t.Fatalf("知らない token が通った: %v", err)
	}
}

func TestExpiredTokenIs401(t *testing.T) {
	s := newStore(t)
	if err := s.CreateProject(ctx, ProjectSpec{ID: "p"}); err != nil {
		t.Fatal(err)
	}
	value, err := s.CreateToken(ctx, "p", "a/b", "write", 1)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Authenticate(ctx, value); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Pool.Exec(ctx, "UPDATE api_tokens SET expires_at = now() - interval '1 second'"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Authenticate(ctx, value); storeError(t, err).Status != 401 {
		t.Fatalf("期限切れが通った: %v", err)
	}
}

// 期限の日数は 0 (期限なし) か 1〜maxTokenDays。外れたら作らない (期限の計算があふれて、頼んだのと違う期限の token を作らない)。
func TestTokenExpiresDaysRange(t *testing.T) {
	s := newStore(t)
	if err := s.CreateProject(ctx, ProjectSpec{ID: "p"}); err != nil {
		t.Fatal(err)
	}
	for _, days := range []int{-1, maxTokenDays + 1, 106752, 200000, 1 << 31} {
		if _, err := s.CreateToken(ctx, "p", "a/bad", "write", days); storeError(t, err).Status != 422 || !strings.Contains(err.Error(), "0 (期限なし) か 1〜36500") {
			t.Errorf("%d: %v", days, err)
		}
	}
	if list, err := s.ListTokens(ctx, "p"); err != nil || len(list) != 0 {
		t.Fatalf("作った: %+v %v", list, err)
	}
	now := time.Now()
	for name, days := range map[string]int{"a/none": 0, "a/one": 1, "a/max": maxTokenDays} {
		value, err := s.CreateToken(ctx, "p", name, "write", days)
		if err != nil {
			t.Fatalf("%d: %v", days, err)
		}
		if _, err := s.Authenticate(ctx, value); err != nil {
			t.Fatalf("%d: %v", days, err)
		}
	}
	list, err := s.ListTokens(ctx, "p")
	if err != nil {
		t.Fatal(err)
	}
	for _, tk := range list {
		want := map[string]int{"a/none": 0, "a/one": 1, "a/max": maxTokenDays}[tk.Name]
		if want == 0 {
			if tk.ExpiresAt != nil {
				t.Errorf("%s: 期限 %v", tk.Name, tk.ExpiresAt)
			}
			continue
		}
		if tk.ExpiresAt == nil || tk.ExpiresAt.Sub(now.AddDate(0, 0, want)).Abs() > 48*time.Hour {
			t.Errorf("%s: 期限 %v (日数 %d)", tk.Name, tk.ExpiresAt, want)
		}
	}
}

func TestFreezeUnfreeze(t *testing.T) {
	s := newStore(t)
	importSample(t, s)
	v, already, err := s.FreezeProject(ctx, "sample")
	if err != nil || already || v != 1 {
		t.Fatalf("凍結: %d %v %v", v, already, err)
	}
	if _, already, err := s.FreezeProject(ctx, "sample"); err != nil || !already {
		t.Fatalf("2 回目の凍結: %v %v", already, err)
	}
	changed, err := s.UnfreezeProject(ctx, "sample")
	if err != nil || !changed {
		t.Fatalf("凍結を外す: %v %v", changed, err)
	}
	changed, err = s.UnfreezeProject(ctx, "sample")
	if err != nil || changed {
		t.Fatalf("凍結していないプロジェクトへの unfreeze: %v %v", changed, err)
	}
	if _, _, err := s.FreezeProject(ctx, "none"); !IsNotFound(err) {
		t.Fatalf("無いプロジェクト: %v", err)
	}
}

// token の名前の検査は DB の制約 (name ~ '^[^/\s]+/[^/\s]+$') と同じか狭い: 名前の検査が通した名前は DB も通し、
// DB が弾く空白 (全角の空白・\v・U+2028 など) は 500 ではなく 422 の案内になる。
func TestTokenNameCheckIsNoWiderThanDB(t *testing.T) {
	s := newStore(t)
	importSample(t, s)
	for _, c := range []struct {
		name string
		ok   bool
	}{
		{"a/b", true},
		{"佐々木/claude-code", true},
		{"a b/c", false},
		{"a/b\tc", false},
		{"a/b\vc", false},
		{"a/b\fc", false},
		{"a\xe3\x80\x80b/c", false}, // 全角の空白 U+3000
		{"a/b\xe2\x80\xa8c", false}, // U+2028
		{"a/b\xe2\x80\xa9c", false}, // U+2029
		{"a/b\xc2\xa0c", false},     // U+00A0
		{"a/b\xc2\x85c", false},     // U+0085
		{"a/b\xe1\x9a\x80c", false}, // U+1680
		{"a/b\xe2\x80\x8ac", false}, // U+200A
		{"a/b/c", false},
		{"/b", false},
		{"a/", false},
		{"", false},
		{"a/b\x00c", false},
		{"a/b\xffc", false},
	} {
		// プロジェクトの --repo も同じ形の DB の制約を持ち、同じ検査を使う
		if err := (ProjectSpec{ID: "x", Forge: "github", Repo: c.name}).validate(); c.ok != (err == nil) {
			t.Errorf("--repo %q: %v", c.name, err)
		}
		_, err := s.CreateToken(ctx, "sample", c.name, "read", 0)
		if c.ok != (err == nil) {
			t.Errorf("%q: %v", c.name, err)
			continue
		}
		if err != nil {
			if e := storeError(t, err); e.Status != 422 || !strings.Contains(e.Message, "token の名前は") {
				t.Errorf("%q: 422 の案内でない: %v", c.name, err)
			}
			continue
		}
		var dbOK bool
		if err := s.Pool.QueryRow(ctx, `SELECT $1 ~ '^[^/\s]+/[^/\s]+$'`, c.name).Scan(&dbOK); err != nil || !dbOK {
			t.Errorf("%q: 名前の検査は通したが DB の制約が弾く (%v)", c.name, err)
		}
	}
}

func TestDropRemovesEverythingAndGivesNewGeneration(t *testing.T) {
	s := newStore(t)
	in, _ := importSample(t, s)
	value, err := s.CreateToken(ctx, "sample", "a/b", "write", 0)
	if err != nil {
		t.Fatal(err)
	}
	before, err := s.GetProject(ctx, "sample")
	if err != nil {
		t.Fatal(err)
	}
	for _, q := range []string{
		"INSERT INTO op_results (project, op_id, fingerprint, result) VALUES ('sample', gen_random_uuid(), repeat('a', 64), '{}')",
		"INSERT INTO users (forge, user_id, login) VALUES ('github', 3456789, 'someone')",
		"INSERT INTO user_grants (project, forge, user_id, scope) VALUES ('sample', 'github', 3456789, 'write')",
		"INSERT INTO pr_states (project, number, repo, state, merged_at, head_sha, fetched_at) VALUES ('sample', 12, 'o/r', 'merged', now(), 'a', now())",
		"INSERT INTO pr_files (project, number, merged_at, base, path) VALUES ('sample', 12, now(), 'main', 'a.go')",
		"INSERT INTO pr_file_ranges (project, range_start, range_end) VALUES ('sample', now() - interval '1 day', now())",
		"INSERT INTO webhook_deliveries (project, delivery_id) VALUES ('sample', 'd-1')",
	} {
		if _, err := s.Pool.Exec(ctx, q); err != nil {
			t.Fatal(err)
		}
	}
	// 確かめの ID が違えば何も消さない
	if err := s.DropProject(ctx, "sample", "sampel"); storeError(t, err).Status != 422 {
		t.Fatalf("違う ID の drop: %v", err)
	}
	// 凍結中は消さない
	if _, _, err := s.FreezeProject(ctx, "sample"); err != nil {
		t.Fatal(err)
	}
	if err := s.DropProject(ctx, "sample", "sample"); storeError(t, err).Status != 423 {
		t.Fatalf("凍結中の drop: %v", err)
	}
	if _, err := s.GetProject(ctx, "sample"); err != nil {
		t.Fatalf("消えた: %v", err)
	}
	if _, err := s.UnfreezeProject(ctx, "sample"); err != nil {
		t.Fatal(err)
	}
	if err := s.DropProject(ctx, "sample", "sample"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.GetProject(ctx, "sample"); !IsNotFound(err) {
		t.Fatalf("drop の後に読めた: %v", err)
	}
	for _, table := range append([]string{"number_counters", "changesets", "records", "record_revisions", "api_tokens", "op_results", "user_grants", "pr_states", "pr_files", "pr_file_ranges", "webhook_deliveries"}, derivedTables...) {
		var n int
		if err := s.Pool.QueryRow(ctx, "SELECT count(*) FROM "+table+" WHERE project = 'sample'").Scan(&n); err != nil {
			t.Fatal(err)
		}
		if n != 0 {
			t.Errorf("%s に %d 行残る", table, n)
		}
	}
	if _, err := s.Authenticate(ctx, value); storeError(t, err).Status != 401 {
		t.Fatalf("消す前の token が通った: %v", err)
	}
	// 同じ ID へ取り込み直せて、世代が新しくなる
	_, _, sha := sample(t)
	if _, err := s.Import(ctx, ProjectSpec{ID: "sample"}, in, sha); err != nil {
		t.Fatal(err)
	}
	after, err := s.GetProject(ctx, "sample")
	if err != nil {
		t.Fatal(err)
	}
	if after.Generation == before.Generation || after.Version != 1 {
		t.Fatalf("世代 %s → %s・版 %d", before.Generation, after.Generation, after.Version)
	}
}

func TestCursorOfOtherGenerationIs400(t *testing.T) {
	s := newStore(t)
	in, _ := importSample(t, s)
	first, err := s.ListRecords(ctx, "sample", "", Page{Limit: 2})
	if err != nil || first.NextCursor == nil || first.Generation == "" {
		t.Fatalf("1 ページ目: %+v %v", first, err)
	}
	if err := s.DropProject(ctx, "sample", "sample"); err != nil {
		t.Fatal(err)
	}
	_, _, sha := sample(t)
	if _, err := s.Import(ctx, ProjectSpec{ID: "sample"}, in, sha); err != nil {
		t.Fatal(err)
	}
	if _, err := s.ListRecords(ctx, "sample", "", Page{Limit: 2, Cursor: *first.NextCursor}); storeError(t, err).Status != 400 {
		t.Fatalf("前の世代の cursor: %v", err)
	}
	cs, err := s.ListChangesets(ctx, "sample", Page{Limit: 1})
	if err != nil || cs.Generation == first.Generation {
		t.Fatalf("版の一覧の世代: %+v %v", cs, err)
	}
}
