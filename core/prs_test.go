package core

import (
	"encoding/json"
	"fmt"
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
	got := rowSectionFiles(plan, []string{"PR 2"})["PR 2"]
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
	if pr1 := rowSectionFiles(plan, []string{"PR 1", "PR 2"})["PR 1"]; len(pr1) != 0 {
		t.Errorf("PR 1 の節は何も挙げない: %v", pr1)
	}
	if pr10 := rowSectionFiles("### PR 10: x\n\n`a.go` `b.go`\n", []string{"PR 1"}); len(pr10) != 0 {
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
	listed := rowSectionFiles(plan, []string{"PR 2"})["PR 2"]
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

// 棚卸しの drift は照会の対象の行 (開いた Plan の終端でないコード行) だけを照らす。終端の行の PR は照会されず古いので照らさない。
func TestAuditDriftOnlyPolledRows(t *testing.T) {
	plan, _ := prsFixture(t)
	at := pr999At
	v := &PRView{Forge: true, States: map[int]PRInfo{
		998: {State: PRMerged, MergedAt: &at}, 997: {State: PROpen}, 996: {State: PRMerged, MergedAt: &at}, 995: {State: PRClosed}, 994: {State: PRMerged, MergedAt: &at},
	}}
	plan = strings.Replace(plan, "| PR | PR 1 | 管理者の下限 | 未着手 | — |", "| PR | PR 1 | 管理者の下限 | 実装中 | #998 |", 1)
	plan = strings.Replace(plan, "| PR | PR 2 | admin.csv を users.csv に統合 | 未着手 | — |",
		"| PR | PR 2 | admin.csv を users.csv に統合 | マージ済み | #997 |\n| PR | PR 3 | 終端でマージ済み | マージ済み | #996 |\n| PR | PR 4 | 終端で閉じた | 廃止 | #995 で閉じた |", 1)
	// 撤回した (閉じた) Plan の終端でない行は照会されないので、マージ済みの PR を指していても照らさない
	withdrawn := "# Plan: 撤回した Plan\n\n| 項目 | 値 |\n|---|---|\n| ステータス | ❌ 撤回 |\n| 優先度 | P2 |\n| 作成日時 | 2026-10-29 04:15 JST |\n\n" +
		"## 系譜\n\n| 関係 | 相手 | 備考 |\n|---|---|---|\n\n## 進捗\n\n| 種類 | ID | 内容 | 状態 | 参照 |\n|---|---|---|---|---|\n| 計画 | 計画 | 計画レビュー | 承認 | v1 |\n| PR | PR 1 | x | 実装中 | #994 |\n| 検証 | 検証 1 | x | スキップ | 撤回 |\n"
	lc, err := NewLineContext(Input{Records: []Record{
		{ID: "P-0340", Name: "P-0340-admin-floor", Kind: KindPlan, Text: plan},
		{ID: "P-0341", Name: "P-0341-withdrawn", Kind: KindPlan, Text: withdrawn},
		{ID: "F-0001", Name: "F-0001-admin-floor", Kind: KindFlow, Text: prsFlow},
	}, PRs: v})
	if err != nil {
		t.Fatal(err)
	}
	got := []string{}
	for _, r := range lc.Audit("2026-12-14") {
		if r.Kind == "drift" {
			got = append(got, r.Plan+" "+r.ID+" "+r.Detail)
		}
	}
	if len(got) != 1 || !strings.HasPrefix(got[0], "P-0340 PR 1 #998 はマージ済みなのに 実装中") {
		t.Fatalf("drift = %v", got)
	}
}

// 済んでいる疑いの手間は Plan の大きさにほぼ比例する: Plan の本文は 1 本につき 1 度だけ読み、ファイルを比べるのは名前が
// 同じものだけ (行の数・マージ済みの PR の数を 2 倍にしても、比べる回数は 2 倍の内に収まる)。
func TestSuspectsWorkIsLinear(t *testing.T) {
	// common: 行と PR がありふれた名前 (go.mod・main.go) を別々のパスで共有する。名前だけで引くと行 × PR になる。
	work := func(rows, prs int, common bool) (scans, compares int) {
		var b strings.Builder
		b.WriteString("# Plan: 大きな Plan\n\n| 項目 | 値 |\n|---|---|\n| ステータス |  |\n| 優先度 |  |\n| 作成日時 | 2026-10-01 10:00 JST |\n\n## 系譜\n\n| 関係 | 相手 | 備考 |\n|---|---|---|\n\n## 実装計画\n\n")
		for i := 1; i <= rows; i++ {
			if common {
				fmt.Fprintf(&b, "### PR %d: 行 %d\n\n1. `dir%d/go.mod` と `dir%d/main.go` と `dir%d/c%d.go` を直す\n\n", i, i, i, i, i, i)
			} else {
				fmt.Fprintf(&b, "### PR %d: 行 %d\n\n1. `dir%d/a%d.go` と `dir%d/b%d.go` と `dir%d/c%d.go` を直す\n\n", i, i, i, i, i, i, i, i)
			}
		}
		b.WriteString("## 進捗\n\n| 種類 | ID | 内容 | 状態 | 参照 |\n|---|---|---|---|---|\n| 計画 | 計画 | 計画レビュー | 承認 | v1 |\n")
		for i := 1; i <= rows; i++ {
			fmt.Fprintf(&b, "| PR | PR %d | 行 %d | 未着手 | — |\n", i, i)
		}
		merged := []MergedPR{}
		for i := 1; i <= prs; i++ {
			files := []string{fmt.Sprintf("x/a%d.go", i), fmt.Sprintf("x/z%d.go", i)}
			if common {
				files = []string{fmt.Sprintf("x%d/go.mod", i), fmt.Sprintf("x%d/main.go", i)}
			}
			merged = append(merged, MergedPR{Number: 1000 + i, MergedAt: pr999At, Files: files})
		}
		countWork = func(kind string) {
			switch kind {
			case "scan":
				scans++
			case "compare":
				compares++
			}
		}
		defer func() { countWork = nil }()
		got := prsContext(t, b.String(), &PRView{Forge: true, Merged: merged}).Suspects()
		if len(got) != 0 {
			t.Fatalf("候補 %+v", got)
		}
		return scans, compares
	}
	for _, common := range []bool{false, true} {
		s1, c1 := work(200, 200, common)
		s2, c2 := work(400, 400, common)
		if s1 != 1 || s2 != 1 {
			t.Errorf("common=%v: 本文を読んだ回数 %d・%d (1 本の Plan につき 1 回)", common, s1, s2)
		}
		if (!common && c1 == 0) || c2 > 2*c1+10 {
			t.Errorf("common=%v: 比べた回数 %d → %d (行と PR を 2 倍にして 2 倍を超えた)", common, c1, c2)
		}
	}
}

// 見出しから行 ID を拾う手間は、見出しと行 ID の長さに比例する (長さを 2 倍にしても 2 倍の内に収まる)。
// 長い行 ID の節も、ほかの行 ID の続きの見出しを取り違えずに拾う。
func TestHeadingRowIDsWorkIsLinear(t *testing.T) {
	work := func(length int) (steps int, got map[string][]string) {
		var b strings.Builder
		ids := []string{}
		for i := range 20 {
			id := fmt.Sprintf("PR %d %s", i, strings.Repeat("a", length))
			ids = append(ids, id)
			fmt.Fprintf(&b, "### %s: 行\n\n`dir%d/f.go`\n\n### %sb: 続きの見出し\n\n`dir%d/g.go`\n\n", id, i, id, i)
		}
		countWork = func(kind string) {
			if kind == "heading" {
				steps++
			}
		}
		defer func() { countWork = nil }()
		return steps, rowSectionFiles(b.String(), ids)
	}
	s1, got := work(2000)
	s2, _ := work(4000)
	if s1 == 0 || s2 > 2*s1+100 {
		t.Errorf("見出しを辿った手間 %d → %d (長さを 2 倍にして 2 倍を超えた)", s1, s2)
	}
	for i := range 20 {
		id := fmt.Sprintf("PR %d %s", i, strings.Repeat("a", 2000))
		if f := got[id]; len(f) != 1 || f[0] != fmt.Sprintf("dir%d/f.go", i) {
			t.Errorf("%d の節: %v", i, f)
		}
	}
}

// 索引で引いた重なりは、すべての組を fileMatches で照らした結果と同じ。
func TestMergedIndexMatchesFileMatches(t *testing.T) {
	changed := []string{"go.mod", "a/go.mod", "x/a/go.mod", "/a/go.mod", "b/main.go", "a/util.go", "z/util.go", "README.md", "docs/README.md"}
	listed := []string{"go.mod", "a/go.mod", "/a/go.mod", "x/a/go.mod", "main.go", "b/main.go", "util.go", "q/util.go", "README.md", "docs/README.md", "s/docs/README.md"}
	merged := []MergedPR{}
	for _, c := range changed {
		merged = append(merged, MergedPR{Files: []string{c}})
	}
	got := newMergedIndex(merged).overlaps(listed)
	for i, c := range changed {
		var want []string
		for _, l := range listed {
			if fileMatches(l, c) {
				want = append(want, l)
			}
		}
		if strings.Join(got[i], ",") != strings.Join(want, ",") {
			t.Errorf("%s: 索引 %v・総当たり %v", c, got[i], want)
		}
	}
}

// 起票がすべて やらない のフロー (取り下げ) は、同じ PR を実施の対応に持っていても「済んでいる疑い」のフローと起票に出さない。
// 進行中のフローは出す。audit と backlog の一覧は同じ候補を使う。
func TestSuspectFlowsSkipRefused(t *testing.T) {
	plan, _ := prsFixture(t)
	plan = strings.Replace(plan, "| PR | PR 1 | 管理者の下限 | 未着手 | — |", "| PR | PR 1 | 管理者の下限 | 実装中 | #998 |", 1)
	// backlog に載せるため検証行を足す (固定データの P-0340 は PR 2 の節だけを写していて検証行が無い)
	plan = strings.Replace(plan, "| PR | PR 2 | admin.csv を users.csv に統合 | 未着手 | — |", "| PR | PR 2 | admin.csv を users.csv に統合 | 未着手 | — |\n| 検証 | 対象なし | — | スキップ | 試し |", 1)
	issue := func(id, state string) string {
		return "# " + id + ": x\n\n| 項目 | 値 |\n|---|---|\n| 優先度 | P2 |\n| 状態 | " + state + " |\n| 作成日時 | 2026-10-29 04:00 JST |\n\n## 系譜\n\n| 関係 | 相手 | 備考 |\n|---|---|---|\n"
	}
	flow := func(id, issueID string) string {
		return "# " + id + ": x\n\n| 項目 | 値 |\n|---|---|\n| 優先度 | P2 |\n| 状態 |  |\n| 担当 |  |\n| 作成日時 | 2026-10-29 04:00 JST |\n\n" +
			"## 系譜\n\n| 関係 | 相手 | 備考 |\n|---|---|---|\n\n## 完了条件\n\n| ID | 条件 | 備考 |\n|---|---|---|\n| c1 | x |  |\n\n" +
			"## 起票の対応\n\n| 起票 | 条件 | 理由 | 確認 |\n|---|---|---|---|\n| " + issueID + " | c1 | 起票 |  |\n\n" +
			"## 実施の対応\n\n| 条件 | 対象 | 行 | 役割 |\n|---|---|---|---|\n| c1 | #998 |  | 検証 |\n"
	}
	at := pr999At
	lc, err := NewLineContext(Input{Records: []Record{
		{ID: "P-0340", Name: "P-0340-admin-floor", Kind: KindPlan, Text: plan},
		{ID: "F-0001", Name: "F-0001-admin-floor", Kind: KindFlow, Text: prsFlow},
		{ID: "F-0002", Name: "F-0002-live", Kind: KindFlow, Text: flow("F-0002", "I-0300")},
		{ID: "F-0003", Name: "F-0003-refused", Kind: KindFlow, Text: flow("F-0003", "I-0301")},
		{ID: "I-0300", Name: "I-0300-live", Kind: KindIssue, Text: issue("I-0300", "")},
		{ID: "I-0301", Name: "I-0301-refused", Kind: KindIssue, Text: issue("I-0301", "やらない")},
	}, PRs: &PRView{Forge: true, States: map[int]PRInfo{998: {State: PRMerged, MergedAt: &at}}}})
	if err != nil {
		t.Fatal(err)
	}
	b := lc.Backlog()
	for name, list := range map[string][]Suspect{"audit": lc.Suspects(), "backlog": b.Suspects} {
		if len(list) != 1 || list[0].PR != 998 {
			t.Fatalf("%s の候補 = %+v", name, list)
		}
		if s := list[0]; !reflect.DeepEqual(s.Flows, []string{"F-0002"}) || !reflect.DeepEqual(s.Issues, []string{"I-0300"}) {
			t.Errorf("%s のフローと起票 = %v %v", name, s.Flows, s.Issues)
		}
	}
}

// 確認待ち・済んでいる疑い・棚卸しのずれは、PR の状態の写しと一緒に取った時刻を返す (forge が止まっていても最後の値と取った時刻)。
func TestPRStatesCarryFetchedAt(t *testing.T) {
	plan, _ := prsFixture(t)
	plan = strings.Replace(plan, "| PR | PR 1 | 管理者の下限 | 未着手 | — |", "| PR | PR 1 | 管理者の下限 | 実装中 | #999 |", 1)
	at := pr999At
	fetched := time.Date(2026, 12, 14, 3, 4, 0, 0, time.UTC)
	lc := prsContext(t, plan, &PRView{Forge: true, States: map[int]PRInfo{999: {State: PRMerged, MergedAt: &at, FetchedAt: &fetched}}})
	sp := lc.Suspects()
	if len(sp) != 1 || sp[0].Kind != "merged" || sp[0].FetchedAt == nil || *sp[0].FetchedAt != "2026-12-14T03:04:00Z" {
		t.Fatalf("済んでいる疑い = %+v", sp)
	}
	if text := FormatSuspect(sp[0]); !strings.Contains(text, "取った時刻 2026-12-14 12:04 JST") {
		t.Errorf("疑いの表示 = %q", text)
	}
	drift := ""
	for _, r := range lc.Audit("2026-12-14") {
		if r.Kind == "drift" {
			drift = r.Detail
		}
	}
	if !strings.Contains(drift, "取った時刻 2026-12-14 12:04 JST") {
		t.Errorf("ずれ = %q", drift)
	}
	var w *Wait
	if c := lc.Turn("2026-12-14").Confirm; len(c) == 1 {
		w = &c[0]
	}
	if w == nil || w.FetchedAt == nil || *w.FetchedAt != "2026-12-14T03:04:00Z" {
		t.Fatalf("確認待ち = %+v", w)
	}
	b, _ := json.Marshal(w)
	if !strings.Contains(string(b), `"fetchedAt":"2026-12-14T03:04:00Z"`) {
		t.Errorf("確認待ちの JSON = %s", b)
	}
	// 未取得は fetchedAt が null
	lc = prsContext(t, plan, &PRView{Forge: true})
	for _, l := range lc.Turn("2026-12-14").Confirm {
		if b, _ := json.Marshal(l); !strings.Contains(string(b), `"fetchedAt":null`) {
			t.Errorf("未取得の確認待ちの JSON = %s", b)
		}
	}
}

// 重なりの閾値の「名前の 3 つ以上」は名前 (ファイルの名前) の種類で数える。同じ名前のファイルを 3 つ挙げた節に、その名前の
// ファイルを 1 つ変えた PR は候補にしない (1 つの変更が挙げた 3 つに当たって 3 つに数えない)。別の名前 3 つなら候補にする。
func TestSuspectOverlapCountsNames(t *testing.T) {
	plan, _ := prsFixture(t)
	head := "### PR 1: 管理者の下限 (`fix/admin-floor-guard`)\n\n1. trigger とガード行を足す\n"
	if !strings.Contains(plan, head) {
		t.Fatal("固定データの節が見つからない")
	}
	plan = strings.Replace(plan, head, "### PR 1: 管理者の下限 (`fix/admin-floor-guard`)\n\n1. `web/a/route.ts`・`web/b/route.ts`・`web/c/route.ts` を直す\n", 1)
	after := pr999At
	for name, c := range map[string]struct {
		files []string
		want  bool
	}{
		"同じ名前の 1 つ": {[]string{"web/a/route.ts"}, false},
		"同じ名前の 3 つ": {[]string{"web/a/route.ts", "web/b/route.ts", "web/c/route.ts"}, false},
		"別の名前の 3 つ": {nil, true},
	} {
		p := plan
		files := c.files
		if files == nil {
			p = strings.Replace(plan, "`web/a/route.ts`・`web/b/route.ts`・`web/c/route.ts`", "`web/a/route.ts`・`web/b/page.tsx`・`web/c/layout.tsx`", 1)
			files = []string{"web/a/route.ts", "web/b/page.tsx", "web/c/layout.tsx"}
		}
		got := []Suspect{}
		for _, s := range prsContext(t, p, &PRView{Forge: true, Merged: []MergedPR{{Number: 77, MergedAt: after, Files: files}}}).Suspects() {
			if s.Row == "PR 1" {
				got = append(got, s)
			}
		}
		if (len(got) == 1) != c.want {
			t.Errorf("%s: 候補 = %+v (want %v)", name, got, c.want)
		}
	}
}
