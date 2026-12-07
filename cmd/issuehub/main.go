// issuehub のコマンド。サブコマンドは「名詞 動詞」の形で並べる。
package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strconv"

	"issuehub/core"
	"issuehub/internal/parity"
	"issuehub/internal/readmodel"
)

const usage = `使い方:
  issuehub dev parity <clone> <sha>   リポジトリの clone の 1 つの commit の記録を中核で導き、commit 済みの生成物との違いを出す (DB を使わない)
  issuehub dev readmodel <clone> <sha> [<pulls.json>]
                                      その commit の記録から線・棚・ライフラインの読み取りモデルを JSON で出す
                                      (pulls.json は PR 番号 → {"merged": bool, "mergedAt": ISO} の PR の状態)
`

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	if len(args) >= 2 && args[0] == "dev" && args[1] == "parity" {
		if len(args) != 4 {
			fmt.Fprint(stderr, usage)
			return 2
		}
		report, err := parity.Run(args[2], args[3])
		if err != nil {
			fmt.Fprintf(stderr, "issuehub dev parity: %v\n", err)
			return 2
		}
		parity.Print(stdout, report)
		if len(report.Differences) > 0 {
			return 1
		}
		return 0
	}
	if len(args) >= 2 && args[0] == "dev" && args[1] == "readmodel" {
		if len(args) != 4 && len(args) != 5 {
			fmt.Fprint(stderr, usage)
			return 2
		}
		if err := devReadmodel(args[2], args[3], args[4:], stdout); err != nil {
			fmt.Fprintf(stderr, "issuehub dev readmodel: %v\n", err)
			return 2
		}
		return 0
	}
	fmt.Fprint(stderr, usage)
	return 2
}

func devReadmodel(clone, commit string, pullsFile []string, stdout io.Writer) error {
	in, _, _, err := parity.Load(clone, commit)
	if err != nil {
		return err
	}
	var pulls map[int]core.Pull
	if len(pullsFile) == 1 {
		raw, err := os.ReadFile(pullsFile[0])
		if err != nil {
			return err
		}
		var byKey map[string]struct {
			Merged   *bool   `json:"merged"`
			MergedAt *string `json:"mergedAt"`
		}
		if err := json.Unmarshal(raw, &byKey); err != nil {
			return fmt.Errorf("%s: %v", pullsFile[0], err)
		}
		pulls = map[int]core.Pull{}
		for k, v := range byKey {
			n, err := strconv.Atoi(k)
			if err != nil {
				return fmt.Errorf("%s: PR 番号でない鍵 %q", pullsFile[0], k)
			}
			p := core.Pull{Merged: v.Merged}
			if v.MergedAt != nil {
				p.MergedAt = *v.MergedAt
			}
			pulls[n] = p
		}
	}
	m, err := readmodel.Build(in, pulls)
	if err != nil {
		return err
	}
	return json.NewEncoder(stdout).Encode(m)
}
