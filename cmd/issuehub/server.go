package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"

	"issuehub/internal/api"
	"issuehub/internal/db"
	"issuehub/internal/forge"
	"issuehub/internal/prsync"
	"issuehub/internal/store"
	"issuehub/internal/version"
)

// shutdownWait は止まるときに、走っている要求の終わりを待つ上限。
const shutdownWait = 30 * time.Second

// serveWarm は試験の継ぎ目: serve が受け付ける前にメモリのモデルを温め、検査の誤りのあるプロジェクトをログに出す。
var serveWarm = func(ctx context.Context, st *store.Store, log *slog.Logger) error {
	return st.Warm(ctx, func(project string, errors int) {
		if errors > 0 {
			log.Warn("記録の検査に落ちるプロジェクトがある (書き込みはすべて 422 になる。issuehub projects check で誤りを見る)", "project", project, "errors", errors)
		}
	})
}

func cmdServe(e env, args []string) error {
	if _, err := parseArgs(flag.NewFlagSet("serve", flag.ContinueOnError), args, 0); err != nil {
		return err
	}
	url, err := required(e, "ISSUEHUB_DATABASE_URL")
	if err != nil {
		return err
	}
	addr := e.getenv("ISSUEHUB_ADDR")
	if addr == "" {
		addr = ":6020"
	}
	log := slog.New(slog.NewTextHandler(e.stderr, nil))
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, os.Interrupt)
	defer stop()
	st, err := store.Open(ctx, url)
	if err != nil {
		return err
	}
	defer st.Close()
	pending, err := db.Pending(ctx, st.Pool)
	if err != nil {
		return err
	}
	if len(pending) > 0 {
		return fmt.Errorf("未適用の migration があるので起動しない (issuehub migrate を先に流す): %s", strings.Join(pending, ", "))
	}
	pollMinutes, err := pollInterval(e)
	if err != nil {
		return err
	}
	syncer := &prsync.Syncer{Store: st, Forges: forgesFromEnv(e.getenv), Log: log}
	handler := api.Routes(st, syncer, e.getenv, log)
	// 書き込みは 1 つのトランザクションで、export は作り終えてから送る。遅いクライアントに接続を握らせ続けない上限
	srv := &http.Server{Addr: addr, Handler: handler, ReadHeaderTimeout: 10 * time.Second, ReadTimeout: 60 * time.Second,
		WriteTimeout: 120 * time.Second, IdleTimeout: 120 * time.Second}
	// 起動の直後の 1 件目の書き込みに、モデルの読み込みと初めての導出が乗らないように、受け付ける前に温める
	// (失敗しても起動は続ける。書き込みが自分で読む)
	warmStart := time.Now()
	err = serveWarm(ctx, st, log)
	if ctx.Err() != nil {
		// 温める間に止める指示が来た: 受け付けを始めずに止める
		log.Info("起動の途中で止める指示を受けたので、受け付けを始めずに止める")
		return nil
	}
	if err != nil {
		log.Warn("メモリのモデルを温められなかった (最初の書き込みで読む)", "err", err)
	} else {
		log.Info("メモリのモデルを温めた", "took", time.Since(warmStart).Round(time.Millisecond).String())
	}
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return err
	}
	errs := make(chan error, 1)
	go func() { errs <- srv.Serve(ln) }()
	log.Info("issuehub を起動した", "addr", ln.Addr().String(), "version", version.Version, "pr-poll-minutes", pollMinutes)
	pollCtx, stopPoll := context.WithCancel(ctx)
	defer stopPoll()
	go syncer.Run(pollCtx, time.Duration(pollMinutes)*time.Minute)
	select {
	case err := <-errs:
		return err
	case <-ctx.Done():
	}
	log.Info("止める: 新しい書き込みを断り、走っている書き込みと要求の終わりを待つ", "wait", shutdownWait)
	started := time.Now()
	if !st.Drain(shutdownWait) {
		log.Warn("走っている書き込みが待つ上限までに終わらなかった (書き込みは 1 つのトランザクションなので、止めても半端な版は残らない)")
	}
	sctx, cancel := context.WithTimeout(context.Background(), max(shutdownWait-time.Since(started), time.Second))
	defer cancel()
	if err := srv.Shutdown(sctx); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

func cmdMigrate(e env, args []string) error {
	if _, err := parseArgs(flag.NewFlagSet("migrate", flag.ContinueOnError), args, 0); err != nil {
		return err
	}
	url, err := required(e, "ISSUEHUB_DATABASE_URL")
	if err != nil {
		return err
	}
	backup, err := required(e, "ISSUEHUB_BACKUP_DIR")
	if err != nil {
		return err
	}
	_, err = db.Migrate(context.Background(), db.MigrateOptions{DatabaseURL: url, BackupDir: backup, Log: e.stdout})
	return err
}

func cmdVersion(e env, args []string) error {
	if _, err := parseArgs(flag.NewFlagSet("version", flag.ContinueOnError), args, 0); err != nil {
		return err
	}
	fmt.Fprintf(e.stdout, "issuehub %s\n", version.Version)
	base := strings.TrimRight(e.getenv("ISSUEHUB_URL"), "/")
	if base == "" {
		return nil
	}
	var v struct{ Version string }
	if err := getJSON(base+"/api/v1/version", &v); err != nil {
		return err
	}
	fmt.Fprintf(e.stdout, "サーバ %s (%s)\n", v.Version, base)
	if v.Version != version.Version {
		fmt.Fprintln(e.stdout, "版がサーバと違う: サーバの /download/ から同じ版を取り直す")
	}
	return nil
}

// getJSON は url を GET して v に読む。誤りの形の応答は、その 1 行を誤りにする。
func getJSON(url string, v any) error {
	res, err := httpClient.Get(url)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		var body struct{ Error, Code string }
		if json.NewDecoder(res.Body).Decode(&body) == nil && body.Error != "" {
			return fmt.Errorf("%s (%d %s)", body.Error, res.StatusCode, body.Code)
		}
		return fmt.Errorf("%s: %s", url, res.Status)
	}
	// 応答は JSON の値 1 つ (json.Unmarshal は後ろの空白でない余りを誤りにする。Decoder は最初の値の後ろを見ない)
	raw, err := io.ReadAll(res.Body)
	if err != nil {
		return err
	}
	if err := json.Unmarshal(raw, v); err != nil {
		return fmt.Errorf("%s の応答が読めない: %v", url, err)
	}
	return nil
}

// httpClient は転送を辿らない (`..` を含む ID などでサーバが別の口へ転送した応答を、頼んだ口の応答として読まない)。
var httpClient = &http.Client{
	Timeout:       60 * time.Second,
	CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
}

// pollInterval は定期の照会の間隔 (分)。ISSUEHUB_PR_POLL_MINUTES (既定 10。0 で定期の照会を止める)。
func pollInterval(e env) (int, error) {
	v := strings.TrimSpace(e.getenv("ISSUEHUB_PR_POLL_MINUTES"))
	if v == "" {
		return 10, nil
	}
	n, err := strconv.Atoi(v)
	if err != nil || n < 0 || n > 7*24*60 {
		return 0, fmt.Errorf("ISSUEHUB_PR_POLL_MINUTES は 0〜10080 の整数: %q", v)
	}
	return n, nil
}

// forgesFromEnv は forge の読む口を環境変数から作る。Gitea は ISSUEHUB_GITEA_URL (Gitea の URL) と ISSUEHUB_GITEA_TOKEN、
// GitHub は ISSUEHUB_GITHUB_TOKEN と ISSUEHUB_GITHUB_API_URL (省くと https://api.github.com)。Gitea の URL が無ければ
// Gitea のプロジェクトの照会は誤りになる。
func forgesFromEnv(getenv func(string) string) map[string]forge.Client {
	out := map[string]forge.Client{"github": forge.NewGitHub(getenv("ISSUEHUB_GITHUB_API_URL"), getenv("ISSUEHUB_GITHUB_TOKEN"), nil)}
	if base := strings.TrimSpace(getenv("ISSUEHUB_GITEA_URL")); base != "" {
		out["gitea"] = forge.NewGitea(base, getenv("ISSUEHUB_GITEA_TOKEN"), nil)
	}
	return out
}
