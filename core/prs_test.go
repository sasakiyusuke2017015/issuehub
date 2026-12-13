package core

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
)

// prsFixture は ai_edu の基準 7eb47f005 の P-0340 (PR 2 の節を写した) と、#999 (2026-11-01 05:09:19 UTC に develop へ
// マージ) の変更ファイル 27 本。
func prsFixture(t *testing.T) (string, []string) {
	t.Helper()
	plan, err := os.ReadFile(filepath.Join("testdata", "prs", "P-0340-admin-floor.md"))
	if err != nil {
		t.Fatal(err)
	}
	files, err := os.ReadFile(filepath.Join("testdata", "prs", "pr-999-files.txt"))
	if err != nil {
		t.Fatal(err)
	}
	return string(plan), strings.Fields(string(files))
}

var pr999At = time.Date(2026, 11, 1, 5, 9, 19, 0, time.UTC)

const prsFlow = "# F-0001: 管理者の下限\n\n| 項目 | 値 |\n|---|---|\n| 優先度 | P2 |\n| 状態 | 着手 |\n| 担当 |  |\n| 作成日時 | 2026-10-29 04:00 JST |\n\n" +
	"## 系譜\n\n| 関係 | 相手 | 備考 |\n|---|---|---|\n\n## 問題\n\nx\n\n## 完了条件\n\n| ID | 条件 | 備考 |\n|---|---|---|\n| c1 | x |  |\n\n" +
	"## 起票の対応\n\n| 起票 | 条件 | 理由 | 確認 |\n|---|---|---|---|\n| I-0262 | c1 | 起票 |  |\n\n" +
	"## 実施の対応\n\n| 条件 | 対象 | 行 | 役割 |\n|---|---|---|---|\n| c1 | P-0340 | — | 実装 · 検証 |\n| c1 | #999 |  | 検証 |\n"

func prsContext(t *testing.T, plan string, v *PRView) *LineContext {
	t.Helper()
	lc, err := NewLineContext(Input{Records: []Record{
		{ID: "P-0340", Name: "P-0340-admin-floor", Kind: KindPlan, Text: plan},
		{ID: "F-0001", Name: "F-0001-admin-floor", Kind: KindFlow, Text: prsFlow},
	}, PRs: v})
	if err != nil {
		t.Fatal(err)
	}
	return lc
}

func TestRowSectionFilesReadsOnlyTheRowSection(t *testing.T) {
	plan, _ := prsFixture(t)
	got := rowSectionFiles(plan, "PR 2")
	for _, want := range []string{"seed-users-admin.test.mjs", "provision.mjs", "users/admin.csv", ".claude/settings.json", "packages/db/seeds/README.md", ".env.prod.example"} {
		if !contains(got, want) {
			t.Errorf("PR 2 の節から %s を拾わない: %v", want, got)
		}
	}
	for _, not := range []string{"fix/admin-floor-guard", "fix/seed-admin-into-users-csv"} {
		if contains(got, not) {
			t.Errorf("ファイルでない %s を拾った", not)
		}
	}
	if pr1 := rowSectionFiles(plan, "PR 1"); len(pr1) != 0 {
		t.Errorf("PR 1 の節は何も挙げない: %v", pr1)
	}
	if pr10 := rowSectionFiles("### PR 10: x\n\n`a.go` `b.go`\n", "PR 1"); len(pr10) != 0 {
		t.Errorf("PR 10 の節を PR 1 の節と読んだ: %v", pr10)
	}
}

// P-0340 の PR 2 と #999: 参照していない間は候補 (行・PR 番号・重なったファイル・その PR を持つ起票とフロー) に出て、
// 行を `マージ済み · #999` にするか、参照に `重なりは別の作業（#999）` を書くと消える。
func TestSuspectOverlapP0340AndPR999(t *testing.T) {
	plan, files := prsFixture(t)
	v := &PRView{Forge: true, States: map[int]PRInfo{}, Merged: []MergedPR{{Number: 999, MergedAt: pr999At, Files: files}}}
	got := prsContext(t, plan, v).Suspects()
	if len(got) != 1 {
		t.Fatalf("候補 = %+v", got)
	}
	s := got[0]
	if s.Kind != "overlap" || s.Plan != "P-0340" || s.Row != "PR 2" || s.PR != 999 || s.State != "未着手" {
		t.Fatalf("候補 = %+v", s)
	}
	if !reflect.DeepEqual(s.Flows, []string{"F-0001"}) || !reflect.DeepEqual(s.Issues, []string{"I-0262"}) {
		t.Errorf("起票とフロー = %v %v", s.Issues, s.Flows)
	}
	listed := rowSectionFiles(plan, "PR 2")
	if len(s.Files) < 3 || 2*len(s.Files) < len(listed) {
		t.Errorf("重なり %d / %d: %v", len(s.Files), len(listed), s.Files)
	}
	if !contains(s.Files, "provision.mjs") || contains(s.Files, "seed-users-admin.test.mjs") {
		t.Errorf("重なったファイル = %v", s.Files)
	}
	if text := FormatSuspect(s); !strings.Contains(text, "#999") || !strings.Contains(text, "PR 2") {
		t.Errorf("表示 = %q", text)
	}

	row := "| PR | PR 2 | admin.csv を users.csv に統合 | 未着手 | — |"
	for name, repl := range map[string]string{
		"マージ済み":    "| PR | PR 2 | admin.csv を users.csv に統合 | マージ済み | #999 |",
		"重なりは別の作業": "| PR | PR 2 | admin.csv を users.csv に統合 | 未着手 | 重なりは別の作業（#999） |",
	} {
		changed := strings.Replace(plan, row, repl, 1)
		if changed == plan {
			t.Fatal("固定データの行が見つからない")
		}
		if got := prsContext(t, changed, v).Suspects(); len(got) != 0 {
			t.Errorf("%s: 候補が残る %+v", name, got)
		}
	}
}

// 作成日時より前にマージされた PR は候補にならない。PR の状態の写しが無ければ (issueflow と同じ形) 何も出さない。
func TestSuspectOverlapNeedsMergeAfterCreated(t *testing.T) {
	plan, files := prsFixture(t)
	early := time.Date(2026, 10, 28, 19, 0, 0, 0, time.UTC) // 2026-10-29 04:00 JST
	v := &PRView{Forge: true, Merged: []MergedPR{{Number: 999, MergedAt: early, Files: files}}}
	if got := prsContext(t, plan, v).Suspects(); len(got) != 0 {
		t.Errorf("作成日時より前のマージが候補に出た: %+v", got)
	}
	if got := prsContext(t, plan, nil).Suspects(); len(got) != 0 {
		t.Errorf("PR の写しなしで候補が出た: %+v", got)
	}
}

// ありふれた名前 (README.md) はパスが一致したときだけ数える。
func TestFileMatchesCommonNames(t *testing.T) {
	for _, c := range []struct {
		listed, changed string
		want            bool
	}{
		{"provision.mjs", "scripts/provision.mjs", true},
		{"README.md", "docs/README.md", false},
		{"packages/db/seeds/README.md", "packages/db/seeds/README.md", true},
		{"seeds/README.md", "packages/db/seeds/README.md", true},
		{"db/README.md", "packages/web/README.md", false},
	} {
		if got := fileMatches(c.listed, c.changed); got != c.want {
			t.Errorf("fileMatches(%q, %q) = %v", c.listed, c.changed, got)
		}
	}
}

// 終端でない行の参照の PR がマージ済みなら merged の候補。行がすべて終端の Plan と、PR を取る前 (未取得) は出ない。
func TestSuspectMerged(t *testing.T) {
	plan, _ := prsFixture(t)
	plan = strings.Replace(plan, "| PR | PR 1 | 管理者の下限 | 未着手 | — |", "| PR | PR 1 | 管理者の下限 | 実装中 | #998 |", 1)
	at := pr999At
	merged := &PRView{Forge: true, States: map[int]PRInfo{998: {State: PRMerged, MergedAt: &at}}}
	got := prsContext(t, plan, merged).Suspects()
	if len(got) != 1 || got[0].Kind != "merged" || got[0].Row != "PR 1" || got[0].PR != 998 {
		t.Fatalf("候補 = %+v", got)
	}
	if got := prsContext(t, plan, &PRView{Forge: true}).Suspects(); len(got) != 0 {
		t.Errorf("未取得で候補が出た: %+v", got)
	}
	if got := prsContext(t, plan, &PRView{Forge: true, States: map[int]PRInfo{998: {State: PROpen}}}).Suspects(); len(got) != 0 {
		t.Errorf("開いている PR で候補が出た: %+v", got)
	}
	done := strings.Replace(plan, "| PR | PR 1 | 管理者の下限 | 実装中 | #998 |", "| PR | PR 1 | 管理者の下限 | マージ済み | #998 |", 1)
	done = strings.Replace(done, "| PR | PR 2 | admin.csv を users.csv に統合 | 未着手 | — |", "| PR | PR 2 | admin.csv を users.csv に統合 | 廃止（試し） | — |", 1)
	if got := prsContext(t, done, merged).Suspects(); len(got) != 0 {
		t.Errorf("行がすべて終端の Plan が出た: %+v", got)
	}
}

func TestConfirmableFor(t *testing.T) {
	for _, c := range []struct {
		forge bool
		state string
		want  bool
	}{
		{false, PRUnfetched, true}, {false, PROpen, true},
		{true, PRUnfetched, false}, {true, PROpen, false}, {true, PRClosed, false}, {true, PRMerged, true},
	} {
		if got := ConfirmableFor(c.forge, c.state); got != c.want {
			t.Errorf("ConfirmableFor(%v, %s) = %v", c.forge, c.state, got)
		}
	}
}
