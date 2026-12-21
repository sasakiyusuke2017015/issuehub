package api

import (
	"io"
	"io/fs"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"issuehub/internal/store"
)

// サーバの返す 503 の誤り (store.Refusals) は、fail が書いた応答をそのまま受けると、どれも IsRefusal が断った応答と見分ける。
// ほかの状態・ほかの code・書き換えた応答は見分けない。
func TestIsRefusalAcceptsServerRefusals(t *testing.T) {
	s := &server{log: slog.New(slog.NewTextHandler(io.Discard, nil))}
	get := func(e error, edit func(w http.ResponseWriter)) (*http.Response, []byte) {
		t.Helper()
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
			if edit != nil {
				w = headerEdit{w, edit}
			}
			s.fail(w, req, e)
		}))
		defer srv.Close()
		res, err := http.Get(srv.URL)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		raw, err := io.ReadAll(res.Body)
		if err != nil {
			t.Fatal(err)
		}
		return res, raw
	}
	refusals := store.Refusals()
	if len(refusals) == 0 {
		t.Fatal("store.Refusals が空")
	}
	for _, e := range refusals {
		res, raw := get(e, nil)
		if !IsRefusal(res.StatusCode, res.Header, raw) {
			t.Errorf("%s の 503 を見分けない: %s %q", e.Code, res.Header, raw)
		}
		if res, raw := get(e, func(w http.ResponseWriter) { w.Header().Add("Content-Type", "text/html") }); IsRefusal(res.StatusCode, res.Header, raw) {
			t.Errorf("%s: Content-Type が 2 つの応答を見分けた", e.Code)
		}
		if res, raw := get(e, func(w http.ResponseWriter) { w.Header().Set("Content-Encoding", "identity") }); IsRefusal(res.StatusCode, res.Header, raw) {
			t.Errorf("%s: Content-Encoding のある応答を見分けた", e.Code)
		}
	}
	for _, e := range []*store.Error{
		{Status: 503, Code: "unavailable", Message: "代理"},
		{Status: 409, Code: "base_conflict", Message: "P-0001 は base (1) の後に変わった (読み直す)"},
		{Status: 500, Code: "internal", Message: "サーバの内部の誤り"},
	} {
		if res, raw := get(e, nil); IsRefusal(res.StatusCode, res.Header, raw) {
			t.Errorf("%d %s を断った 503 と見分けた", e.Status, e.Code)
		}
	}
	// 本文の 1 バイトでも違えば見分けない (改行の無い・前後の空白・BOM)
	res, raw := get(refusals[0], nil)
	for _, b := range []string{strings.TrimSuffix(string(raw), "\n"), string(raw) + "\n", " " + string(raw), "\ufeff" + string(raw)} {
		if IsRefusal(res.StatusCode, res.Header, []byte(b)) {
			t.Errorf("書き換えた本文を見分けた: %q", b)
		}
	}
}

// 503 を返すのは store.Refusals の作る誤りだけ: リポジトリの試験でない Go のファイルで 503 を書くのは
// internal/store/refusals.go だけで、その数は Refusals の数と同じ。503 の経路を足して Refusals に並べ忘れると落ちる
// (並べ忘れた 503 はコマンドが入ったか分からない側に倒すので二重には入らないが、確かめる案内が余分に出る)。
func TestServiceUnavailableOnlyFromRefusals(t *testing.T) {
	re := regexp.MustCompile(`Status:\s*503\b|StatusServiceUnavailable|WriteHeader\(\s*503\s*\)`)
	root := filepath.Join("..", "..")
	found := map[string]int{}
	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() && (d.Name() == "node_modules" || d.Name() == ".git" || d.Name() == "outputs") {
			return filepath.SkipDir
		}
		if d.IsDir() || !strings.HasSuffix(p, ".go") || strings.HasSuffix(p, "_test.go") {
			return nil
		}
		src, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		if n := len(re.FindAll(src, -1)); n > 0 {
			rel, _ := filepath.Rel(root, p)
			found[filepath.ToSlash(rel)] = n
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(found) != 1 || found["internal/store/refusals.go"] != len(store.Refusals()) {
		t.Errorf("503 を書く所 = %v (internal/store/refusals.go だけで %d か所のはず)", found, len(store.Refusals()))
	}
}

// headerEdit は fail がヘッダを書いた後、状態を書く直前にヘッダを書き換える。
type headerEdit struct {
	http.ResponseWriter
	edit func(w http.ResponseWriter)
}

func (h headerEdit) WriteHeader(status int) {
	h.edit(h.ResponseWriter)
	h.ResponseWriter.WriteHeader(status)
}
