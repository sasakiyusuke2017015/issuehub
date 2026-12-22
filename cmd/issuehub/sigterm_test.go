package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	"issuehub/internal/dbtest"
	"issuehub/internal/store"
)

// startedAddrRe は serve の起動のログから、listen した addr を取る。
var startedAddrRe = regexp.MustCompile(`issuehub を起動した"? addr=(\S+)`)

// 子のプロセスで serve を動かす (TestServeSigterm が起こす)。
func TestServeSigtermChild(t *testing.T) {
	if os.Getenv("ISSUEHUB_SIGTERM_CHILD") != "1" {
		t.Skip("TestServeSigterm が子のプロセスとして起こす")
	}
	if os.Getenv("ISSUEHUB_SIGTERM_WARM") == "block" {
		// 温めるのが長くかかる起動: 止める指示 (context が切れる) まで温め続ける
		serveWarm = func(ctx context.Context, _ *store.Store, _ *slog.Logger) error {
			fmt.Fprintln(os.Stderr, "温めている")
			<-ctx.Done()
			return ctx.Err()
		}
	}
	os.Exit(run([]string{"serve"}, env{os.Stdout, os.Stderr, os.Getenv}))
}

// 温めている間に SIGTERM を送ると、受け付けを始めずに (listen せずに) 終了コード 0 で止まる。
func TestServeSigtermWhileWarming(t *testing.T) {
	url := dbtest.URL(t)
	mustRun(t, map[string]string{"ISSUEHUB_DATABASE_URL": url, "ISSUEHUB_BACKUP_DIR": t.TempDir()}, "migrate")
	child := exec.Command(os.Args[0], "-test.run=^TestServeSigtermChild$")
	child.Env = append(os.Environ(), "ISSUEHUB_SIGTERM_CHILD=1", "ISSUEHUB_SIGTERM_WARM=block", "ISSUEHUB_DATABASE_URL="+url, "ISSUEHUB_ADDR=127.0.0.1:0")
	stderr, err := child.StderrPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := child.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { child.Process.Kill() })
	warming := make(chan struct{})
	exited := make(chan error, 1)
	var mu sync.Mutex
	var lines strings.Builder
	go func() {
		sc := bufio.NewScanner(stderr)
		once := false
		for sc.Scan() {
			mu.Lock()
			lines.WriteString(sc.Text() + "\n")
			mu.Unlock()
			if !once && strings.Contains(sc.Text(), "温めている") {
				close(warming)
				once = true
			}
		}
		exited <- child.Wait()
	}()
	logText := func() string {
		mu.Lock()
		defer mu.Unlock()
		return lines.String()
	}
	select {
	case <-warming:
	case err := <-exited:
		t.Fatalf("serve が温め始めない: %v\n%s", err, logText())
	case <-time.After(30 * time.Second):
		t.Fatalf("serve が温め始めない:\n%s", logText())
	}
	if err := child.Process.Signal(syscall.SIGTERM); err != nil {
		t.Fatal(err)
	}
	select {
	case err := <-exited:
		if err != nil {
			t.Fatalf("温めている間の SIGTERM の終わり: %v\n%s", err, logText())
		}
	case <-time.After(10 * time.Second):
		t.Fatalf("温めている間の SIGTERM で止まらない:\n%s", logText())
	}
	if startedAddrRe.MatchString(logText()) {
		t.Fatalf("止める指示の後に受け付けを始めた:\n%s", logText())
	}
}

// 書き込みの途中で serve に SIGTERM を送る: 新しい書き込みは 503 (shutting_down)、ロックで待っていた書き込みは入り、
// 終了コード 0 で止まり、半端な版が残らない (起票とそのフローが同じ 1 つの版で入る)。
func TestServeSigterm(t *testing.T) {
	url := dbtest.URL(t)
	vars := map[string]string{"ISSUEHUB_DATABASE_URL": url, "ISSUEHUB_BACKUP_DIR": t.TempDir()}
	mustRun(t, vars, "migrate")
	repo, sha := gitRepo(t, filepath.Join("..", "..", "internal", "store", "testdata"))
	mustRun(t, vars, "projects", "import", "sample", repo, sha)
	token := strings.TrimSpace(mustRun(t, vars, "tokens", "create", "--project", "sample", "--scope", "write", "--name", "t/sigterm").stdout)

	// 子に空いているポートを選ばせ、起動のログの addr から番号を受け取る (先に取って閉じた番号を渡すと、間にほかが取りうる)
	child := exec.Command(os.Args[0], "-test.run=^TestServeSigtermChild$")
	child.Env = append(os.Environ(), "ISSUEHUB_SIGTERM_CHILD=1", "ISSUEHUB_DATABASE_URL="+url, "ISSUEHUB_ADDR=127.0.0.1:0")
	stderr, err := child.StderrPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := child.Start(); err != nil {
		t.Fatal(err)
	}
	exited := make(chan error, 1)
	stopping := make(chan struct{})
	listening := make(chan string, 1)
	var mu sync.Mutex
	var logs bytes.Buffer
	logText := func() string {
		mu.Lock()
		defer mu.Unlock()
		return logs.String()
	}
	go func() {
		sc := bufio.NewScanner(stderr)
		closed := false
		for sc.Scan() {
			line := sc.Text()
			mu.Lock()
			logs.WriteString(line + "\n")
			mu.Unlock()
			if m := startedAddrRe.FindStringSubmatch(line); m != nil {
				listening <- m[1]
			}
			if !closed && strings.Contains(line, "止める") {
				close(stopping)
				closed = true
			}
		}
		exited <- child.Wait()
	}()
	t.Cleanup(func() { child.Process.Kill() })
	var addr string
	select {
	case addr = <-listening:
	case err := <-exited:
		t.Fatalf("serve が起動しない: %v\n%s", err, logText())
	case <-time.After(30 * time.Second):
		t.Fatalf("serve が起動しない:\n%s", logText())
	}
	base := "http://" + addr + "/api/v1/projects/sample"
	deadline := time.Now().Add(30 * time.Second)
	for {
		if res, err := http.Get(base); err == nil {
			res.Body.Close()
			if res.StatusCode == 200 {
				break
			}
		}
		if time.Now().After(deadline) {
			t.Fatalf("serve が起動しない:\n%s", logText())
		}
		time.Sleep(100 * time.Millisecond)
	}
	versionNow := func() int64 {
		res, err := http.Get(base)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		var p struct{ Version int64 }
		json.NewDecoder(res.Body).Decode(&p)
		return p.Version
	}
	before := versionNow()
	post := func() (int, string) {
		req, _ := http.NewRequest("POST", base+"/issues", strings.NewReader(`{"title":"止まる途中の起票"}`))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+token)
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			return 0, err.Error()
		}
		defer res.Body.Close()
		b, _ := io.ReadAll(res.Body)
		return res.StatusCode, string(b)
	}

	// プロジェクトの行を握り、書き込みをロックで待たせる
	ctx := context.Background()
	conn, err := pgx.Connect(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close(ctx)
	tx, err := conn.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := tx.Exec(ctx, "SELECT 1 FROM projects WHERE id = 'sample' FOR UPDATE"); err != nil {
		t.Fatal(err)
	}
	type answer struct {
		status int
		body   string
	}
	waiting := make(chan answer, 1)
	go func() { s, b := post(); waiting <- answer{s, b} }()
	for {
		var n int
		if err := conn.QueryRow(ctx, "SELECT count(*) FROM pg_stat_activity WHERE datname = current_database() AND wait_event_type = 'Lock'").Scan(&n); err != nil {
			t.Fatal(err)
		}
		if n > 0 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("書き込みがロックで待たない")
		}
		time.Sleep(50 * time.Millisecond)
	}

	if err := child.Process.Signal(syscall.SIGTERM); err != nil {
		t.Fatal(err)
	}
	select {
	case <-stopping:
	case <-time.After(10 * time.Second):
		t.Fatalf("SIGTERM で止まり始めない:\n%s", logText())
	}
	if status, body := post(); status != 503 || !strings.Contains(body, "shutting_down") {
		t.Fatalf("止まる途中の新しい書き込み = %d %s", status, body)
	}
	if err := tx.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	a := <-waiting
	if a.status != 201 {
		t.Fatalf("待っていた書き込み = %d %s", a.status, a.body)
	}
	select {
	case err := <-exited:
		if err != nil {
			t.Fatalf("serve の終わり: %v\n%s", err, logText())
		}
	case <-time.After(30 * time.Second):
		t.Fatalf("serve が止まらない:\n%s", logText())
	}
	var res struct {
		Version int64
		Records []string
	}
	json.Unmarshal([]byte(a.body), &res)
	if res.Version != before+1 || len(res.Records) != 2 || !strings.HasPrefix(res.Records[0], "F-") || !strings.HasPrefix(res.Records[1], "I-") {
		t.Fatalf("待っていた書き込みの結果 = %s (前の版 %d)", a.body, before)
	}
	// 止まった後の DB: 版は 1 つだけ進み、その版の起票とフローが揃っている
	var version int64
	var records []string
	if err := conn.QueryRow(ctx, "SELECT p.version, c.record_ids FROM projects p JOIN changesets c ON c.project = p.id AND c.version = p.version WHERE p.id = 'sample'").Scan(&version, &records); err != nil {
		t.Fatal(err)
	}
	if version != before+1 || strings.Join(records, ",") != strings.Join(res.Records, ",") {
		t.Fatalf("止まった後の版 %d・記録 %v", version, records)
	}
	var revs int
	if err := conn.QueryRow(ctx, "SELECT count(*) FROM record_revisions WHERE project = 'sample' AND version = $1", version).Scan(&revs); err != nil || revs != 2 {
		t.Fatalf("その版の改訂 = %d %v", revs, err)
	}
}
