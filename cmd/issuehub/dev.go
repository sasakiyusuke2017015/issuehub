package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"strconv"

	"issuehub/core"
	"issuehub/internal/parity"
	"issuehub/internal/readmodel"
)

func cmdDevParity(e env, args []string) error {
	pos, err := parseArgs(flag.NewFlagSet("dev parity", flag.ContinueOnError), args, 2)
	if err != nil {
		return err
	}
	report, err := parity.Run(pos[0], pos[1])
	if err != nil {
		return err
	}
	parity.Print(e.stdout, report)
	if len(report.Differences) > 0 {
		return exitError(1)
	}
	return nil
}

func cmdDevReadmodel(e env, args []string) error {
	pos, err := parseArgs(flag.NewFlagSet("dev readmodel", flag.ContinueOnError), args, -1)
	if err != nil {
		return err
	}
	if len(pos) != 2 && len(pos) != 3 {
		return errUsage
	}
	return devReadmodel(pos[0], pos[1], pos[2:], e.stdout)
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
