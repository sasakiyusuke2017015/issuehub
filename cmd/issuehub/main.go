// issuehub のコマンド。サブコマンドは「名詞 動詞」の形で並べる。
package main

import (
	"fmt"
	"io"
	"os"

	"issuehub/internal/parity"
)

const usage = `使い方:
  issuehub dev parity <clone> <sha>   リポジトリの clone の 1 つの commit の記録を中核で導き、commit 済みの生成物との違いを出す (DB を使わない)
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
	fmt.Fprint(stderr, usage)
	return 2
}
