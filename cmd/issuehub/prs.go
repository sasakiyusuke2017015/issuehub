package main

import (
	"bufio"
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"strings"

	"issuehub/internal/api"
	"issuehub/internal/forge"
	"issuehub/internal/prsync"
	"issuehub/internal/store"
)

// cmdPrsSync は、確認待ち・レビュー待ち・終端でないコード行が指す PR を、最後に取った状態によらずすべて forge から読み直し、
// 基準ブランチにマージされた PR の変更ファイルの取り終えていない期間を取る (コンテナの中で。forge の設定は serve と同じ環境変数)。
func cmdPrsSync(e env, args []string) error {
	fs := flag.NewFlagSet("prs sync", flag.ContinueOnError)
	asJSON := fs.Bool("json", false, "")
	pos, err := parseArgs(fs, args, 1)
	if err != nil {
		return err
	}
	return withStore(e, func(st *store.Store) error {
		sy := &prsync.Syncer{Store: st, Forges: forgesFromEnv(e.getenv)}
		rep, err := sy.SyncProject(context.Background(), pos[0], true)
		if err != nil {
			return err
		}
		if *asJSON {
			if err := printJSON(e, rep); err != nil {
				return err
			}
			if len(rep.Errors) > 0 {
				return exitError(1)
			}
			return nil
		}
		fmt.Fprintf(e.stdout, "読んだ PR %d・forge に無い PR %d・読めなかった PR %d・変更ファイルを取ったマージ済みの PR %d (期間 %d・失敗 %d)\n",
			len(rep.Read), len(rep.Missing), len(rep.Failed), rep.Merged, rep.Ranges, rep.FailedRanges)
		if rep.Discarded {
			fmt.Fprintln(e.stdout, "照会の間にプロジェクトが作り直されたので、取った結果を捨てた")
		}
		for _, msg := range rep.Errors {
			fmt.Fprintf(e.stderr, "  %s\n", msg)
		}
		if len(rep.Errors) > 0 {
			return exitError(1)
		}
		return nil
	})
}

// cmdDevSignWebhook は Gitea の webhook の本文の署名 (X-Gitea-Signature の値) を出す。秘密は今のディレクトリの ./.env の
// プロジェクトの変数 (ISSUEHUB_WEBHOOK_SECRET_<ID>) から読み、署名だけを出す (秘密は出さない)。
func cmdDevSignWebhook(e env, args []string) error {
	fs := flag.NewFlagSet("dev sign-webhook", flag.ContinueOnError)
	project := fs.String("project", "", "")
	pos, err := parseArgs(fs, args, 1)
	if err != nil {
		return err
	}
	if *project == "" {
		return fmt.Errorf("%w: --project が要る", errUsage)
	}
	name := api.SecretEnv(*project)
	secret, err := dotenvValue(".env", name)
	if err != nil {
		return err
	}
	body, err := os.ReadFile(pos[0])
	if err != nil {
		return err
	}
	fmt.Fprintln(e.stdout, forge.SignGitea([]byte(secret), body))
	return nil
}

// dotenvValue は .env の形のファイル (KEY=VALUE の行。# の行と空の行は読まない。値の前後の引用符は外す) から 1 つの値を読む。
func dotenvValue(file, name string) (string, error) {
	f, err := os.Open(file)
	if err != nil {
		return "", fmt.Errorf("%s が読めない (issuehub のリポジトリの根で流す): %w", file, err)
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, value, ok := strings.Cut(strings.TrimPrefix(line, "export "), "=")
		if !ok || strings.TrimSpace(key) != name {
			continue
		}
		value = strings.TrimSpace(value)
		if len(value) >= 2 && (value[0] == '"' || value[0] == '\'') && value[len(value)-1] == value[0] {
			value = value[1 : len(value)-1]
		}
		if value == "" {
			return "", fmt.Errorf("%s の %s が空", file, name)
		}
		return value, nil
	}
	if err := sc.Err(); err != nil {
		return "", err
	}
	return "", errors.New(file + " に " + name + " が無い")
}
