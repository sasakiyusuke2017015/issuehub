package store

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"issuehub/core"
)

// writer は sample に書ける token の書き手。
func writerOf(t *testing.T, s *Store, project string) (Principal, string) {
	t.Helper()
	value, err := s.CreateToken(ctx, project, "test/w", "write", 0)
	if err != nil {
		t.Fatal(err)
	}
	who, err := s.Authenticate(ctx, value)
	if err != nil {
		t.Fatal(err)
	}
	return who, value
}

func meta(who Principal) WriteMeta {
	return WriteMeta{Who: who, Channel: "api", Fingerprint: strings.Repeat("0", 64)}
}

func str(s string) *string { return &s }

func version(t *testing.T, s *Store, project string) int64 {
	t.Helper()
	p, err := s.GetProject(ctx, project)
	if err != nil {
		t.Fatal(err)
	}
	return p.Version
}

func body(t *testing.T, s *Store, project, id string) string {
	t.Helper()
	doc, err := s.GetRecord(ctx, project, id, 0)
	if err != nil {
		t.Fatal(err)
	}
	return doc.Body
}

func testdataText(t *testing.T, rel string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("testdata", "outputs", rel))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// consistent は、DB の改訂から導き直した文書が生成物の写し (derived) と同じで、検査に落ちないことを確かめる。
func consistent(t *testing.T, s *Store, project string) {
	t.Helper()
	cur, err := loadCurrent(ctx, s.Pool, project)
	if err != nil {
		t.Fatal(err)
	}
	diffs, _, err := compareStored(ctx, s.Pool, project, cur.Rendered)
	if err != nil {
		t.Fatal(err)
	}
	for _, d := range diffs {
		t.Errorf("%s: %s\n%s", d.Record, d.What, strings.Join(d.Lines, "\n"))
	}
}

const newIssue = "# {{id}}: ログインが切れる\n\n| 項目 | 値 |\n|---|---|\n| 優先度 | P2 |\n| 作成日時 | 2026-12-08 10:00 JST |\n\n## 系譜\n\n| 関係 | 相手 | 備考 |\n|---|---|---|\n"

func TestCreateIssueMakesFlowInSameVersion(t *testing.T) {
	s := newStore(t)
	importSample(t, s)
	who, _ := writerOf(t, s, "sample")
	res, err := s.Submit(ctx, "sample", meta(who), ChangesetInput{Changes: []Change{{Op: "create", Kind: "issue", Key: "a", Slug: "login", Body: str(newIssue)}}})
	if err != nil {
		t.Fatal(err)
	}
	if res.Version != 2 || res.Created["a"] != "I-0003" || strings.Join(res.Records, ",") != "F-0003,I-0003" {
		t.Fatalf("%+v", res)
	}
	issue := body(t, s, "sample", "I-0003")
	if !strings.HasPrefix(issue, "# I-0003: ログインが切れる") || !strings.Contains(issue, "| 状態 | 未着手 |") {
		t.Fatalf("起票:\n%s", issue)
	}
	if flow := body(t, s, "sample", "F-0003"); !strings.Contains(flow, "| I-0003 |  | 起票 |  |") || !strings.Contains(flow, "| 状態 | 未整理 |") {
		t.Fatalf("フロー:\n%s", flow)
	}
	consistent(t, s, "sample")
}

// 記録 0 件のプロジェクト (projects create で作ったもの) でも、起票を作る書き込みは起票と最小のフローを同じ版で作る。
// 戻るのは、この書き込みより前からある起票がフローの無いまま残っているとき (取り込んだ移行の前の記録) だけ。
func TestEmptyProjectIssueMakesFlow(t *testing.T) {
	s := newStore(t)
	empty := func(id string) Principal {
		t.Helper()
		if err := s.CreateProject(ctx, ProjectSpec{ID: id}); err != nil {
			t.Fatal(err)
		}
		who, _ := writerOf(t, s, id)
		return who
	}
	records := func(res WriteResult) string { return strings.Join(res.Records, ",") }
	flowHas := func(project, flow, issue string) {
		t.Helper()
		if f := body(t, s, project, flow); !strings.Contains(f, "| "+issue+" |  | 起票 |  |") {
			t.Fatalf("%s:\n%s", flow, f)
		}
	}

	// 起票の口: 1 件目と 2 件目。予行と保存で同じ記録を返す
	who := empty("e1")
	dm := meta(who)
	dm.DryRun = true
	dry, err := s.CreateIssue(ctx, "e1", dm, IssueInput{Title: "最初の起票"})
	if err != nil {
		t.Fatal(err)
	}
	res, err := s.CreateIssue(ctx, "e1", meta(who), IssueInput{Title: "最初の起票"})
	if err != nil {
		t.Fatal(err)
	}
	if records(res) != "F-0001,I-0001" || records(dry) != records(res) || res.Created["issue"] != "I-0001" || res.Version != 1 {
		t.Fatalf("予行 %+v / 保存 %+v", dry, res)
	}
	flowHas("e1", "F-0001", "I-0001")
	res, err = s.CreateIssue(ctx, "e1", meta(who), IssueInput{Title: "二つ目の起票"})
	if err != nil {
		t.Fatal(err)
	}
	if records(res) != "F-0002,I-0002" {
		t.Fatalf("%+v", res)
	}
	flowHas("e1", "F-0002", "I-0002")
	// 記録の口の kind issue
	res, err = s.CreateRecord(ctx, "e1", meta(who), RecordInput{Kind: "issue", Slug: "third"})
	if err != nil {
		t.Fatal(err)
	}
	if records(res) != "F-0003,I-0003" {
		t.Fatalf("%+v", res)
	}
	consistent(t, s, "e1")
	// 線と backlog (by flow) が読める
	line, err := s.Line(ctx, "e1", "I-0001")
	if err != nil {
		t.Fatal(err)
	}
	if len(line.Lines) != 1 || line.Lines[0].Kind != "flow" || line.Lines[0].ID != "F-0001" {
		t.Fatalf("%+v", line)
	}
	if _, err := s.Backlog(ctx, "e1", true); err != nil {
		t.Fatal(err)
	}

	// 変更のまとまりの口: 1 件と複数件
	for _, c := range []struct {
		project string
		keys    []string
		want    string
	}{
		{"e2", []string{"a"}, "F-0001,I-0001"},
		{"e3", []string{"a", "b"}, "F-0001,F-0002,I-0001,I-0002"},
	} {
		who := empty(c.project)
		changes := func() []Change {
			out := []Change{}
			for _, k := range c.keys {
				out = append(out, Change{Op: "create", Kind: "issue", Key: k, Slug: "s" + k, Body: str(newIssue)})
			}
			return out
		}
		dm := meta(who)
		dm.DryRun = true
		dry, err := s.Submit(ctx, c.project, dm, ChangesetInput{Changes: changes()})
		if err != nil {
			t.Fatal(err)
		}
		res, err := s.Submit(ctx, c.project, meta(who), ChangesetInput{Changes: changes()})
		if err != nil {
			t.Fatal(err)
		}
		if records(res) != c.want || records(dry) != c.want {
			t.Fatalf("%s: 予行 %+v / 保存 %+v", c.project, dry, res)
		}
		for i, k := range c.keys {
			flowHas(c.project, fmt.Sprintf("F-%04d", i+1), res.Created[k])
		}
		consistent(t, s, c.project)
	}
}

func TestClientWrittenIDAndBadSlug(t *testing.T) {
	s := newStore(t)
	importSample(t, s)
	who, _ := writerOf(t, s, "sample")
	for _, c := range []struct {
		change Change
		code   string
	}{
		{Change{Op: "create", Kind: "issue", ID: "I-0009", Body: str(newIssue)}, "id_assigned_by_server"},
		{Change{Op: "create", Kind: "issue", Slug: "日本語", Body: str(newIssue)}, "invalid_slug"},
		{Change{Op: "create", Kind: "issue", Slug: "a/b", Body: str(newIssue)}, "invalid_slug"},
		{Change{Op: "update", ID: "I-0001", Slug: "..", Body: nil}, "invalid_slug"},
	} {
		_, err := s.Submit(ctx, "sample", meta(who), ChangesetInput{Changes: []Change{c.change}})
		if e := storeError(t, err); e.Code != c.code {
			t.Errorf("%+v: %v", c.change, err)
		}
	}
	if v := version(t, s, "sample"); v != 1 {
		t.Fatalf("版が進んだ: %d", v)
	}
	// slug を付けない日本語の題名だけの起票は issue になる
	res, err := s.Submit(ctx, "sample", meta(who), ChangesetInput{Changes: []Change{{Op: "create", Kind: "issue", Key: "a", Body: str(newIssue)}}})
	if err != nil {
		t.Fatal(err)
	}
	doc, _ := s.GetRecord(ctx, "sample", res.Created["a"], 0)
	if doc.Slug != "issue" {
		t.Fatalf("slug = %s", doc.Slug)
	}
}

func TestParallelCreatesGetDistinctNumbers(t *testing.T) {
	s := newStore(t)
	importSample(t, s)
	who, _ := writerOf(t, s, "sample")
	seen := map[string]bool{}
	for round := 0; round < 20; round++ {
		var wg sync.WaitGroup
		ids := make([]string, 2)
		errs := make([]error, 2)
		for i := range 2 {
			wg.Add(1)
			go func() {
				defer wg.Done()
				res, err := s.Submit(ctx, "sample", meta(who), ChangesetInput{Changes: []Change{{Op: "create", Kind: "issue", Key: "a", Slug: "x", Body: str(newIssue)}}})
				ids[i], errs[i] = res.Created["a"], err
			}()
		}
		wg.Wait()
		for i := range 2 {
			if errs[i] != nil {
				t.Fatal(errs[i])
			}
			if seen[ids[i]] {
				t.Fatalf("同じ番号: %s", ids[i])
			}
			seen[ids[i]] = true
		}
	}
	consistent(t, s, "sample")
}

func TestDeletedNumberIsNotReused(t *testing.T) {
	s := newStore(t)
	importSample(t, s)
	who, _ := writerOf(t, s, "sample")
	res, err := s.Submit(ctx, "sample", meta(who), ChangesetInput{Changes: []Change{{Op: "create", Kind: "note", Key: "n", Body: str("# メモ\n")}}})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Submit(ctx, "sample", meta(who), ChangesetInput{Changes: []Change{{Op: "delete", ID: res.Created["n"]}}}); err != nil {
		t.Fatal(err)
	}
	again, err := s.Submit(ctx, "sample", meta(who), ChangesetInput{Changes: []Change{{Op: "create", Kind: "note", Key: "n", Body: str("# メモ\n")}}})
	if err != nil {
		t.Fatal(err)
	}
	if again.Created["n"] == res.Created["n"] {
		t.Fatalf("番号を使い回した: %s", again.Created["n"])
	}
	if _, err := s.GetRecord(ctx, "sample", res.Created["n"], 0); !IsNotFound(err) {
		t.Fatalf("消した記録が読める: %v", err)
	}
}

func TestBrokenChangesAre422AndWriteNothing(t *testing.T) {
	s := newStore(t)
	importSample(t, s)
	who, _ := writerOf(t, s, "sample")
	plan := body(t, s, "sample", "P-0001")
	for name, c := range map[string]Change{
		"系譜を消す":     {Op: "update", ID: "P-0001", Body: str(strings.Replace(plan, "## 系譜\n", "## けいふ\n", 1))},
		"存在しない相手":   {Op: "update", ID: "P-0001", Body: str(strings.Replace(plan, "| 回収 | I-0001 | 生成 · F-0001 |\n", "| 回収 | I-0001 | 生成 · F-0001 |\n| 派生元 | P-0099 | |\n", 1))},
		"生成物を手で変える": {Op: "update", ID: "P-0001", Body: str(strings.Replace(plan, "⚪ 実装待ち", "✅ 検証完了", 1))},
		"生成行を手で変える": {Op: "update", ID: "P-0001", Body: str(strings.Replace(plan, "| レビュー | R-0001 | 生成 |\n", "", 1))},
		"見出しの ID":   {Op: "update", ID: "I-0001", Body: str(strings.Replace(body(t, s, "sample", "I-0001"), "# I-0001:", "# I-0002:", 1))},
		"手順の記録の形":   {Op: "update", ID: "P-0001", Body: str(strings.Replace(plan, "- [x] 一覧を開く → 行が出る — 2026-12-02 sasaki", "- [x] 一覧を開く → 行が出る", 1))},
	} {
		_, err := s.Submit(ctx, "sample", meta(who), ChangesetInput{Changes: []Change{c}})
		if e, ok := err.(*Error); !ok || e.Status != 422 {
			t.Errorf("%s: %v", name, err)
		}
		// 生成物の誤りの文は、Plan の検証 1b の手順が見る字 (生成物は手で変えない) を含む
		if e, ok := err.(*Error); ok && name == "生成物を手で変える" && (e.Code != "generated_changed" || e.Message != "P-0001: 生成物は手で変えない (生成物はサーバが導く)") {
			t.Errorf("%s: %s %s", name, e.Code, e.Message)
		}
	}
	// 実装の持ち主の無いコード行を残す変更 (フローが行を指定して持つ Plan に、どのフローにも載らない行を足す)
	flow := body(t, s, "sample", "F-0001")
	_, err := s.Submit(ctx, "sample", meta(who), ChangesetInput{Changes: []Change{
		{Op: "update", ID: "F-0001", Body: str(strings.Replace(flow, "| c1 | P-0001 | — | 実装 · 検証 |", "| c1 | P-0001 | PR 1 | 実装 · 検証 |", 1))},
		{Op: "update", ID: "P-0001", Body: str(plan + "| PR | PR 2 | 次の実装 | 未着手 | — |\n")},
	}})
	if e, ok := err.(*Error); !ok || e.Status != 422 || !strings.Contains(fmt.Sprint(e.Details), "PR 2") {
		t.Errorf("持ち主の無い行: %v", err)
	}
	if v := version(t, s, "sample"); v != 1 {
		t.Fatalf("版が進んだ: %d", v)
	}
	if got := body(t, s, "sample", "P-0001"); got != plan {
		t.Fatal("Plan が変わった")
	}
}

// 起票・メモ・記録の口は、題名・本文・slug から store が message を作る。message を送っていない要求には、元の欄の誤り
// (記録の slug は invalid_slug) を返し、予行と保存で同じにする。
func TestCreateChecksSourceFieldsBeforeMessage(t *testing.T) {
	s := newStore(t)
	importSample(t, s)
	who, _ := writerOf(t, s, "sample")
	for _, bad := range []string{"\x00", "\xff"} {
		for _, dry := range []bool{true, false} {
			m := meta(who)
			m.DryRun = dry
			for name, c := range map[string]struct {
				call func() error
				code string
			}{
				"記録の slug": {func() error {
					_, err := s.CreateRecord(ctx, "sample", m, RecordInput{Kind: "audit", Slug: "a" + bad + "b"})
					return err
				}, "invalid_slug"},
				// title を省いた起票は slug を題名にするので、slug の検査を題名の検査より先にする
				"記録 (issue) の slug": {func() error {
					_, err := s.CreateRecord(ctx, "sample", m, RecordInput{Kind: "issue", Slug: "a" + bad + "b"})
					return err
				}, "invalid_slug"},
				"メモの本文": {func() error {
					_, err := s.CreateNote(ctx, "sample", m, NoteInput{Body: "# メモ" + bad + "\n"})
					return err
				}, "invalid"},
				"起票の題名": {func() error { _, err := s.CreateIssue(ctx, "sample", m, IssueInput{Title: "題" + bad}); return err }, "invalid"},
			} {
				e := storeError(t, c.call())
				if e.Status != 422 || e.Code != c.code || strings.Contains(e.Message, "message") {
					t.Errorf("%q dryRun=%v %s: %d %s %s", bad, dry, name, e.Status, e.Code, e.Message)
				}
			}
		}
	}
}

// 読むだけの token には、作る口と操作の口が欄の検査より先に 403 を返す (入力の中身の当否を返さない)。
func TestReadPrincipalGets403BeforeFieldChecks(t *testing.T) {
	s := newStore(t)
	importSample(t, s)
	value, err := s.CreateToken(ctx, "sample", "test/r", "read", 0)
	if err != nil {
		t.Fatal(err)
	}
	who, err := s.Authenticate(ctx, value)
	if err != nil {
		t.Fatal(err)
	}
	m := meta(who)
	for name, call := range map[string]func() error{
		"起票の題名に NUL": func() error { _, err := s.CreateIssue(ctx, "sample", m, IssueInput{Title: "題\x00"}); return err },
		"起票の題名が空":    func() error { _, err := s.CreateIssue(ctx, "sample", m, IssueInput{}); return err },
		"メモの本文に NUL": func() error { _, err := s.CreateNote(ctx, "sample", m, NoteInput{Body: "# メモ\x00"}); return err },
		"メモの本文が空":    func() error { _, err := s.CreateNote(ctx, "sample", m, NoteInput{}); return err },
		"記録の slug": func() error {
			_, err := s.CreateRecord(ctx, "sample", m, RecordInput{Kind: "audit", Slug: "a b"})
			return err
		},
		"記録の種類":       func() error { _, err := s.CreateRecord(ctx, "sample", m, RecordInput{Kind: "nope"}); return err },
		"Review の対象版": func() error { _, err := s.CreateReview(ctx, "sample", m, ReviewInput{}); return err },
		"操作の語彙の外": func() error {
			_, err := s.Op(ctx, "sample", "P-0001", "priority", m, OpInput{Priority: str("P9")})
			return err
		},
		"変更のまとまりの message": func() error {
			_, err := s.Submit(ctx, "sample", m, ChangesetInput{Message: "a\x00"})
			return err
		},
	} {
		if e := storeError(t, call()); e.Status != 403 || e.Code != "forbidden" {
			t.Errorf("%s: %d %s %s", name, e.Status, e.Code, e.Message)
		}
	}
}

// 書く口の BOM の決まり (OpenAPI の body の説明と同じ): 記録の本文の先頭になる本文 (変更のまとまり・メモ・plan・audit・
// flow の記録の口) は先頭が U+FEFF なら 422 invalid。起票の口の body はヘッダの後ろに置くので、記録の本文の先頭にならない。
func TestWriteBodiesStartingWithBOM(t *testing.T) {
	s := newStore(t)
	importSample(t, s)
	who, _ := writerOf(t, s, "sample")
	const bom = "\xef\xbb\xbf"
	plan := bom + body(t, s, "sample", "P-0001")
	audit := core.NewAuditText("元の題", "2026-12-10 10:00 JST")
	// 撤回した Plan は進捗表とフローが要らないので、ほかの検査に掛からずに通る形
	withdrawn := "# Plan: 元の題\n\n| 項目 | 値 |\n|---|---|\n| ステータス | ❌ 撤回 |\n| 作成日時 | 2026-12-10 10:00 JST |\n\n## 系譜\n\n| 関係 | 相手 | 備考 |\n|---|---|---|\n"
	for name, call := range map[string]func() error{
		"変更のまとまり": func() error {
			_, err := s.Submit(ctx, "sample", meta(who), ChangesetInput{Changes: []Change{{Op: "update", ID: "P-0001", Body: &plan}}})
			return err
		},
		"メモ": func() error {
			_, err := s.CreateNote(ctx, "sample", meta(who), NoteInput{Body: bom + "# メモ\n"})
			return err
		},
		"記録の口 (audit)": func() error {
			_, err := s.CreateRecord(ctx, "sample", meta(who), RecordInput{Kind: "audit", Slug: "a", Body: bom + "# 監査: a\n"})
			return err
		},
		// title を付けると本文の見出しを書き換えるので、書き換える前の送られた本文で照らす
		"記録の口 (audit・title つき)": func() error {
			_, err := s.CreateRecord(ctx, "sample", meta(who), RecordInput{Kind: "audit", Slug: "a", Title: str("新しい題"), Body: bom + audit})
			return err
		},
		"記録の口 (plan・title つき)": func() error {
			_, err := s.CreateRecord(ctx, "sample", meta(who), RecordInput{Kind: "plan", Slug: "p", Title: str("新しい題"), Body: bom + withdrawn})
			return err
		},
		"記録の口 (flow・title つき)": func() error {
			_, err := s.CreateRecord(ctx, "sample", meta(who), RecordInput{Kind: "flow", Slug: "f", Title: str("新しい題"), Body: bom + core.NewFlowText("{{id}}", "元の題", "", "2026-12-10 10:00 JST", "")})
			return err
		},
		"Review の下書き": func() error {
			_, err := s.CreateRecord(ctx, "sample", meta(who), RecordInput{Kind: "review", Target: "P-0001@1", Body: bom + "# Review: 元の題\n\n| 項目 | 値 |\n|---|---|\n| レビュアー |  |\n\n## 系譜\n\n| 関係 | 相手 | 備考 |\n|---|---|---|\n"})
			return err
		},
	} {
		if e := storeError(t, call()); e.Status != 422 || e.Code != "invalid" || !strings.Contains(e.Message, "BOM") {
			t.Errorf("%s: %d %s %s", name, e.Status, e.Code, e.Message)
		}
	}
	// 対照: BOM の無い同じ本文は title つきで通る (上の 422 は BOM の検査のもの)
	for kind, text := range map[string]string{"audit": audit, "plan": withdrawn} {
		if _, err := s.CreateRecord(ctx, "sample", meta(who), RecordInput{Kind: kind, Slug: "ok-" + kind, Title: str("新しい題"), Body: text}); err != nil {
			t.Errorf("BOM の無い %s: %v", kind, err)
		}
	}
	made, err := s.CreateIssue(ctx, "sample", meta(who), IssueInput{Title: "起票", Body: bom + "本文"})
	if err != nil {
		t.Fatal(err)
	}
	if got := body(t, s, "sample", made.Created["issue"]); strings.HasPrefix(got, bom) || !strings.Contains(got, "\n"+bom+"本文\n") {
		t.Fatalf("起票の本文:\n%q", got)
	}
}

func TestOpenPlanOutsideFlowIs422WithPlanID(t *testing.T) {
	s := newStore(t)
	importSample(t, s)
	who, _ := writerOf(t, s, "sample")
	plan := "# Plan: 迷子\n\n| 項目 | 値 |\n|---|---|\n| 作成日時 | 2026-12-08 10:00 JST |\n\n## 系譜\n\n| 関係 | 相手 | 備考 |\n|---|---|---|\n\n## 進捗\n\n| 種類 | ID | 内容 | 状態 | 参照 |\n|---|---|---|---|---|\n| PR | PR 1 | 実装 | 未着手 | — |\n| 検証 | 検証 1 | 確かめる | 未 | a・2026-12-31 |\n"
	_, err := s.Submit(ctx, "sample", meta(who), ChangesetInput{Changes: []Change{{Op: "create", Kind: "plan", Slug: "lost", Body: str(plan)}}})
	e := storeError(t, err)
	if e.Status != 422 || !strings.Contains(fmt.Sprint(e.Details), "P-0003") {
		t.Fatalf("%v %v", err, e.Details)
	}
}

func TestHumanStates(t *testing.T) {
	s := newStore(t)
	importSample(t, s)
	who, _ := writerOf(t, s, "sample")
	plan := body(t, s, "sample", "P-0001")
	submit := func(id, text string) {
		t.Helper()
		if _, err := s.Submit(ctx, "sample", meta(who), ChangesetInput{Changes: []Change{{Op: "update", ID: id, Body: str(text)}}}); err != nil {
			t.Fatal(err)
		}
	}
	// 撤回は送れて、外すと導出の値に戻る
	submit("P-0001", strings.Replace(plan, "⚪ 実装待ち", core.StatusWithdrawn, 1))
	if got := body(t, s, "sample", "P-0001"); !strings.Contains(got, "| ステータス | ❌ 撤回 |") {
		t.Fatalf("撤回:\n%s", got)
	}
	// 状態の行を省いた全文の更新は人の値を変えない
	submit("P-0001", strings.Replace(body(t, s, "sample", "P-0001"), "| ステータス | ❌ 撤回 |\n", "", 1))
	if got := body(t, s, "sample", "P-0001"); !strings.Contains(got, "| ステータス | ❌ 撤回 |") {
		t.Fatalf("行を省いて撤回が外れた:\n%s", got)
	}
	submit("P-0001", strings.Replace(body(t, s, "sample", "P-0001"), "❌ 撤回", "🟡 実装中", 1))
	if got := body(t, s, "sample", "P-0001"); !strings.Contains(got, "| ステータス | ⚪ 実装待ち |") {
		t.Fatalf("撤回を外して導出の値に戻らない:\n%s", got)
	}
	// やらない も同じ
	issue := body(t, s, "sample", "I-0002")
	submit("I-0002", strings.Replace(issue, "| 状態 | やらない |", "| 状態 | 未着手 |", 1))
	if got := body(t, s, "sample", "I-0002"); strings.Contains(got, "やらない |") {
		t.Fatalf("やらない が外れない:\n%s", got)
	}
	consistent(t, s, "sample")
}

func TestBaseAndGeneration(t *testing.T) {
	s := newStore(t)
	importSample(t, s)
	who, _ := writerOf(t, s, "sample")
	p, _ := s.GetProject(ctx, "sample")
	base := p.Version
	issue := body(t, s, "sample", "I-0001")
	edit := func(id, text string, b *int64, gen string) error {
		_, err := s.Submit(ctx, "sample", meta(who), ChangesetInput{Base: b, BaseGeneration: gen, Changes: []Change{{Op: "update", ID: id, Body: str(text)}}})
		return err
	}
	if e := storeError(t, edit("I-0001", issue, &base, "")); e.Code != "generation_required" || e.Status != 422 {
		t.Fatalf("%v", e)
	}
	ahead := base + 5
	if e := storeError(t, edit("I-0001", issue, &ahead, p.Generation)); e.Code != "base_ahead" || e.Status != 409 {
		t.Fatalf("%v", e)
	}
	if e := storeError(t, edit("I-0001", issue, &base, "00000000-0000-0000-0000-000000000000")); e.Code != "generation_mismatch" || e.Details.(map[string]any)["generation"] != p.Generation {
		t.Fatalf("%v", e)
	}
	if err := edit("I-0001", strings.Replace(issue, "| P2 |", "| P1 |", 1), &base, p.Generation); err != nil {
		t.Fatal(err)
	}
	// 同じ記録が base の後に変わっていれば 409
	if e := storeError(t, edit("I-0001", issue, &base, p.Generation)); e.Code != "base_conflict" || e.Status != 409 {
		t.Fatalf("%v", e)
	}
	// 別の記録だけが変わっていれば通る
	if err := edit("I-0002", strings.Replace(body(t, s, "sample", "I-0002"), "| P3 |", "| P2 |", 1), &base, p.Generation); err != nil {
		t.Fatal(err)
	}
	consistent(t, s, "sample")
}

func TestPlaceholdersInCodeStay(t *testing.T) {
	s := newStore(t)
	importSample(t, s)
	who, _ := writerOf(t, s, "sample")
	res, err := s.Submit(ctx, "sample", meta(who), ChangesetInput{Changes: []Change{
		{Op: "create", Kind: "issue", Key: "a", Slug: "a", Body: str(newIssue + "\n本文 `{{new:b}}` と {{new:b}}\n")},
		{Op: "create", Kind: "note", Key: "b", Body: str("# メモ\n\nai_edu の起票 `I-new-x` と ../shots/N-0001/a.png\n")},
	}})
	if err != nil {
		t.Fatal(err)
	}
	got := body(t, s, "sample", res.Created["a"])
	if !strings.Contains(got, "`{{new:b}}` と "+res.Created["b"]) {
		t.Fatalf("置き換え:\n%s", got)
	}
	_, err = s.Submit(ctx, "sample", meta(who), ChangesetInput{Changes: []Change{{Op: "create", Kind: "issue", Body: str(newIssue + "\n{{new:zz}}\n")}}})
	if e := storeError(t, err); e.Status != 422 {
		t.Fatalf("解決できない置き換え: %v", err)
	}
}

// 置き換えるのは作る記録だけ。更新は、同じ変更で宣言した key と同じ名前の {{new:…}} も含めて、送った文字のまま保存する。
func TestUpdateKeepsPlaceholders(t *testing.T) {
	s := newStore(t)
	importSample(t, s)
	who, _ := writerOf(t, s, "sample")
	p, err := s.GetRecord(ctx, "sample", "I-0001", 0)
	if err != nil {
		t.Fatal(err)
	}
	updated := p.Body + "\n更新の {{id}} と {{new:a}} と {{new:zz}}\n"
	res, err := s.Submit(ctx, "sample", meta(who), ChangesetInput{Base: &p.Version, BaseGeneration: p.Generation, Changes: []Change{
		{Op: "create", Kind: "issue", Key: "a", Slug: "a", Body: str(newIssue + "\n作る {{id}} と {{new:a}}\n")},
		{Op: "update", ID: "I-0001", Body: &updated},
	}})
	if err != nil {
		t.Fatal(err)
	}
	if b := body(t, s, "sample", "I-0001"); b != updated {
		t.Fatalf("更新の本文が変わった:\n%s", b)
	}
	id := res.Created["a"]
	if b := body(t, s, "sample", id); !strings.HasPrefix(b, "# "+id+": ") || !strings.Contains(b, "作る "+id+" と "+id+"\n") {
		t.Fatalf("作る記録の置き換え:\n%s", b)
	}
	consistent(t, s, "sample")
}

// 生成物 (ステータス・系譜の生成行・状態) を持つ記録の全文の更新も、改行の混ざった本文を送ったとおりの改行で保存して返す。
func TestUpdateKeepsMixedLineEndings(t *testing.T) {
	s := newStore(t)
	importSample(t, s)
	who, _ := writerOf(t, s, "sample")
	for _, id := range []string{"P-0001", "I-0001", "F-0001"} {
		p, err := s.GetRecord(ctx, "sample", id, 0)
		if err != nil {
			t.Fatal(err)
		}
		// 前半を CRLF、後半を LF にする (生成物の行は前半にも後半にもある)
		lines := strings.SplitAfter(strings.ReplaceAll(p.Body, "\r\n", "\n"), "\n")
		for i := range lines[:len(lines)/2] {
			lines[i] = strings.TrimSuffix(lines[i], "\n") + "\r\n"
		}
		mixed := strings.Join(lines, "") + "混ざった改行の後ろ。\n"
		if _, err := s.Submit(ctx, "sample", meta(who), ChangesetInput{Base: &p.Version, BaseGeneration: p.Generation,
			Changes: []Change{{Op: "update", ID: id, Body: &mixed}}}); err != nil {
			t.Fatalf("%s: %v", id, err)
		}
		if b := body(t, s, "sample", id); b != mixed {
			t.Fatalf("%s の改行が変わった:\n%q\n--- want\n%q", id, b, mixed)
		}
	}
	consistent(t, s, "sample")
}

// 系譜の生成行は取り除いて作り直すので、送った改行を持たない。作り直した生成行は直前の行の改行にそろえ (行を足すときと
// 同じ決まり)、人が書いた行はその行の改行のまま残す。
func TestGeneratedLineageRowsTakePreviousLineEnding(t *testing.T) {
	s := newStore(t)
	importSample(t, s)
	who, _ := writerOf(t, s, "sample")
	p, err := s.GetRecord(ctx, "sample", "P-0001", 0)
	if err != nil {
		t.Fatal(err)
	}
	// 全部を CRLF にし、生成行の 1 行目と、足した人の行だけを LF にする
	crlf := strings.ReplaceAll(strings.ReplaceAll(p.Body, "\r\n", "\n"), "\n", "\r\n")
	sent := strings.Replace(crlf, "|---|---|---|\r\n| レビュー | R-0001 | 生成 |\r\n", "|---|---|---|\r\n| 派生元 | — | 人の行 |\n| レビュー | R-0001 | 生成 |\n", 1)
	if sent == crlf {
		t.Fatal("系譜の表が見つからない")
	}
	if _, err := s.Submit(ctx, "sample", meta(who), ChangesetInput{Base: &p.Version, BaseGeneration: p.Generation,
		Changes: []Change{{Op: "update", ID: "P-0001", Body: &sent}}}); err != nil {
		t.Fatal(err)
	}
	got := body(t, s, "sample", "P-0001")
	if !strings.Contains(got, "| 派生元 | — | 人の行 |\n") || strings.Contains(got, "| 派生元 | — | 人の行 |\r\n") {
		t.Fatalf("人の行の改行が変わった:\n%q", got)
	}
	// 生成行は、どれも直前の行と同じ改行
	lines := strings.SplitAfter(got, "\n")
	end := func(l string) string {
		if strings.HasSuffix(l, "\r\n") {
			return "\r\n"
		}
		return "\n"
	}
	generated := 0
	for i, l := range lines {
		if strings.Contains(l, "| 生成") && strings.HasPrefix(l, "| ") {
			generated++
			if end(l) != end(lines[i-1]) {
				t.Fatalf("生成行 %q の改行が直前の行 %q と違う", l, lines[i-1])
			}
		}
	}
	if generated == 0 || got == sent {
		t.Fatalf("生成行を作り直していない:\n%q", got)
	}
	// 生成行のほかは送ったとおり
	if strings.ReplaceAll(got, "\r\n", "\n") != strings.ReplaceAll(sent, "\r\n", "\n") {
		t.Fatalf("中身が変わった:\n%q", got)
	}
}

// 大きな本文の更新は置き換えを通らず、行数に比例する時間で済む (行の組み合わせを比べない)。時間は同じ試験の中で
// 1 MiB の更新と比べる (行の組み合わせを比べると 5 倍の本文で 25 倍かかる。機械の速さと -race に左右されない)。
func TestLargeUpdateIsLinear(t *testing.T) {
	s := newStore(t)
	importSample(t, s)
	who, _ := writerOf(t, s, "sample")
	update := func(size int) time.Duration {
		t.Helper()
		p, err := s.GetRecord(ctx, "sample", "I-0001", 0)
		if err != nil {
			t.Fatal(err)
		}
		var b strings.Builder
		b.WriteString(p.Body)
		for i := 0; b.Len() < size-64; i++ {
			fmt.Fprintf(&b, "\n行 %d の {{id}} と {{new:k%d}}", i, i)
		}
		text := b.String() + "\n"
		start := time.Now()
		if _, err := s.Submit(ctx, "sample", meta(who), ChangesetInput{Base: &p.Version, BaseGeneration: p.Generation,
			Changes: []Change{{Op: "update", ID: "I-0001", Body: &text}}}); err != nil {
			t.Fatal(err)
		}
		d := time.Since(start)
		if body(t, s, "sample", "I-0001") != text {
			t.Fatalf("%d バイトの本文の更新が変わった", size)
		}
		return d
	}
	small := update(1 << 20)
	if big := update(MaxChangeBytes); big > max(12*small, 2*time.Second) {
		t.Fatalf("5 MiB の更新に %v かかった (1 MiB は %v)", big, small)
	}
}

func TestImages(t *testing.T) {
	s := newStore(t)
	importSample(t, s)
	who, _ := writerOf(t, s, "sample")
	withRef := newIssue + "\n![画面](../shots/{{id}}/shot.png)\n"
	for _, dry := range []bool{false, true} {
		m := meta(who)
		m.DryRun = dry
		for _, c := range []struct {
			in   ChangesetInput
			code string
		}{
			{ChangesetInput{Changes: []Change{{Op: "create", Kind: "issue", Key: "a", Slug: "a", Body: str(withRef)}}}, "invalid_image_ref"},
			{ChangesetInput{Changes: []Change{{Op: "create", Kind: "issue", Key: "a", Slug: "a", Body: str(withRef)}}, Images: map[string]string{"{{new:a}}/shot.png": "k1"}}, "image_missing"},
			{ChangesetInput{Changes: []Change{{Op: "create", Kind: "issue", Key: "a", Slug: "a", Body: str(newIssue)}}, Images: map[string]string{"{{new:a}}/shot.png": "k1"}}, "image_missing"},
			{ChangesetInput{Changes: []Change{{Op: "create", Kind: "issue", Key: "a", Slug: "a", Body: str(newIssue + "\n![x](../shots/P-0001/a.png)\n")}}}, "invalid_image_ref"},
			{ChangesetInput{Changes: []Change{{Op: "create", Kind: "issue", Key: "a", Slug: "a", Body: str(newIssue)}}, Images: map[string]string{"{{new:a}}/CON.png": "k1"}}, "invalid_image_ref"},
			{ChangesetInput{Changes: []Change{{Op: "create", Kind: "issue", Key: "a", Slug: "a", Body: str(withRef)}}, Images: map[string]string{"{{new:a}}/shot.png": "k1", "{{new:a}}/Shot.png": "k2"}}, "invalid_image_ref"},
			{ChangesetInput{Changes: []Change{{Op: "create", Kind: "note", Key: "n", Body: str("# メモ\n")}}, Images: map[string]string{"{{new:n}}/a.png": "k1"}}, "invalid_image_ref"},
			// {{id}}/<名前> は、同じ変更で作る記録がちょうど 1 つならその記録を指す ({{new:<key>}} と同じ検査を通る)
			{ChangesetInput{Changes: []Change{{Op: "create", Kind: "issue", Key: "a", Slug: "a", Body: str(withRef)}}, Images: map[string]string{"{{id}}/shot.png": "k1"}}, "image_missing"},
			{ChangesetInput{Changes: []Change{{Op: "create", Kind: "issue", Slug: "a", Body: str(withRef)}}, Images: map[string]string{"{{id}}/shot.png": "k1"}}, "image_missing"},
			{ChangesetInput{Changes: []Change{{Op: "create", Kind: "issue", Key: "a", Slug: "a", Body: str(newIssue)}}, Images: map[string]string{"{{id}}/CON.png": "k1"}}, "invalid_image_ref"},
			{ChangesetInput{Changes: []Change{{Op: "create", Kind: "issue", Key: "a", Slug: "a", Body: str(withRef)}}, Images: map[string]string{"{{id}}/shot.png": "k1", "{{new:a}}/Shot.png": "k2"}}, "invalid_image_ref"},
			// 作る記録が 2 つ以上・0 なら {{id}} の指す記録が決まらない
			{ChangesetInput{Changes: []Change{{Op: "create", Kind: "issue", Key: "a", Slug: "a", Body: str(withRef)}, {Op: "create", Kind: "issue", Key: "b", Slug: "b", Body: str(newIssue)}}, Images: map[string]string{"{{id}}/shot.png": "k1"}}, "invalid_image_ref"},
			{ChangesetInput{Changes: []Change{{Op: "update", ID: "I-0001", Body: str("# I-0001: 試しの課題\n\n| 項目 | 値 |\n|---|---|\n| 優先度 | P2 |\n| 作成日時 | 2026-12-01 09:00 JST |\n\n## 系譜\n\n| 関係 | 相手 | 備考 |\n|---|---|---|\n| 派生元 | — | 試し |\n")}}, Images: map[string]string{"{{id}}/shot.png": "k1"}}, "invalid_image_ref"},
		} {
			_, err := s.Submit(ctx, "sample", m, c.in)
			if e := storeError(t, err); e.Code != c.code || e.Status != 422 {
				t.Errorf("dryRun %v: %+v: %v", dry, c.in.Images, err)
			}
		}
	}
	if v := version(t, s, "sample"); v != 1 {
		t.Fatalf("版が進んだ: %d", v)
	}
	// 画像を使わない保存は通り、dryRun は版を進めない
	m := meta(who)
	m.DryRun = true
	res, err := s.Submit(ctx, "sample", m, ChangesetInput{Changes: []Change{{Op: "create", Kind: "issue", Key: "a", Slug: "a", Body: str(newIssue)}}})
	if err != nil || !res.DryRun || res.Version != 2 || version(t, s, "sample") != 1 {
		t.Fatalf("dryRun: %+v %v", res, err)
	}
	if _, err := s.Submit(ctx, "sample", meta(who), ChangesetInput{Changes: []Change{{Op: "create", Kind: "issue", Key: "a", Slug: "a", Body: str(newIssue)}}}); err != nil {
		t.Fatal(err)
	}
}

func TestRecoveryIsCopiedToFlow(t *testing.T) {
	s := newStore(t)
	importSample(t, s)
	who, _ := writerOf(t, s, "sample")
	plan := "# Plan: 直す\n\n| 項目 | 値 |\n|---|---|\n| 作成日時 | 2026-12-08 11:00 JST |\n\n## 系譜\n\n| 関係 | 相手 | 備考 |\n|---|---|---|\n| 回収 | {{new:i}} | |\n\n## 進捗\n\n| 種類 | ID | 内容 | 状態 | 参照 |\n|---|---|---|---|---|\n| 計画 | 計画 | 計画レビュー | 作成中 | — |\n| PR | PR 1 | 実装 | 未着手 | — |\n| 検証 | 検証 1 | 確かめる | 未 | a・2026-12-31 |\n"
	res, err := s.Submit(ctx, "sample", meta(who), ChangesetInput{Changes: []Change{
		{Op: "create", Kind: "issue", Key: "i", Slug: "fix", Body: str(newIssue)},
		{Op: "create", Kind: "plan", Key: "p", Slug: "fix", Body: str(plan)},
	}})
	if err != nil {
		t.Fatal(err)
	}
	flow := body(t, s, "sample", "F-0003")
	if !strings.Contains(flow, "| c1 | "+res.Created["p"]+" | — | 実装 · 検証 |") {
		t.Fatalf("フローに写っていない:\n%s", flow)
	}
	if got := body(t, s, "sample", res.Created["p"]); !strings.Contains(got, "| 回収 | "+res.Created["i"]+" | 生成 · F-0003 |") {
		t.Fatalf("回収が生成行にならない:\n%s", got)
	}
	consistent(t, s, "sample")
}

func TestFrozenAndAuth(t *testing.T) {
	s := newStore(t)
	importSample(t, s)
	who, value := writerOf(t, s, "sample")
	change := ChangesetInput{Changes: []Change{{Op: "create", Kind: "note", Body: str("# メモ\n")}}}
	if _, _, err := s.FreezeProject(ctx, "sample"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Submit(ctx, "sample", meta(who), change); storeError(t, err).Status != 423 {
		t.Fatalf("凍結中: %v", err)
	}
	if _, err := s.UnfreezeProject(ctx, "sample"); err != nil {
		t.Fatal(err)
	}
	readValue, _ := s.CreateToken(ctx, "sample", "test/r", "read", 0)
	reader, _ := s.Authenticate(ctx, readValue)
	if _, err := s.Submit(ctx, "sample", meta(reader), change); storeError(t, err).Status != 403 {
		t.Fatalf("read: %v", err)
	}
	if err := s.RevokeToken(ctx, "sample", "test/w"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Submit(ctx, "sample", meta(who), change); storeError(t, err).Status != 401 {
		t.Fatalf("取り消した token: %v", err)
	}
	_ = value
}

func TestWriteWaitingBeforeLockAfterDropAndImportIs401(t *testing.T) {
	for name, write := range map[string]func(s *Store, who Principal) error{
		"作成": func(s *Store, who Principal) error {
			_, err := s.Submit(ctx, "sample", meta(who), ChangesetInput{Changes: []Change{{Op: "create", Kind: "issue", Slug: "a", Body: str(newIssue)}}})
			return err
		},
		"操作の口": func(s *Store, who Principal) error {
			_, err := s.Op(ctx, "sample", "P-0001", "priority", meta(who), OpInput{Priority: str("P0")})
			return err
		},
	} {
		t.Run(name, func(t *testing.T) { writeWaitingAfterDropAndImport(t, write) })
	}
}

func writeWaitingAfterDropAndImport(t *testing.T, write func(s *Store, who Principal) error) {
	s := newStore(t)
	in, _ := importSample(t, s)
	who, _ := writerOf(t, s, "sample")
	reached, release := make(chan struct{}), make(chan struct{})
	beforeWriteLock = func(string) { close(reached); <-release }
	defer func() { beforeWriteLock = nil }()
	done := make(chan error)
	go func() { done <- write(s, who) }()
	<-reached
	beforeWriteLock = nil
	if err := s.DropProject(ctx, "sample", "sample"); err != nil {
		t.Fatal(err)
	}
	_, _, sha := sample(t)
	if _, err := s.Import(ctx, ProjectSpec{ID: "sample"}, in, sha); err != nil {
		t.Fatal(err)
	}
	close(release)
	if err := <-done; storeError(t, err).Status != 401 {
		t.Fatalf("drop と import の後の書き込み: %v", err)
	}
	if v := version(t, s, "sample"); v != 1 {
		t.Fatalf("新しい世代の版が進んだ: %d", v)
	}
	if b := body(t, s, "sample", "P-0001"); !strings.Contains(b, "| 優先度 | P2 |") {
		t.Fatalf("新しい世代の記録が変わった:\n%s", b)
	}
}

// 1 の認証を通った後・ロックの前で待っている間に token を取り消すと、保存済みの opId に当たる送り直しでも 401 で、保存済みの結果を返さない。
func TestRevokeWhileWaitingBeforeLockWithStoredOpID(t *testing.T) {
	s := newStore(t)
	importSample(t, s)
	who, _ := writerOf(t, s, "sample")
	m := meta(who)
	m.Fingerprint = strings.Repeat("d", 64)
	in := OpInput{OpID: "3c9e1a7b-5d2f-4e8a-b6c0-9f1d3e5a7b9c", Priority: str("P1")}
	first, err := s.Op(ctx, "sample", "P-0001", "priority", m, in)
	if err != nil {
		t.Fatal(err)
	}
	reached, release := make(chan struct{}), make(chan struct{})
	beforeWriteLock = func(string) { close(reached); <-release }
	defer func() { beforeWriteLock = nil }()
	done := make(chan error)
	go func() {
		_, err := s.Op(ctx, "sample", "P-0001", "priority", m, in)
		done <- err
	}()
	<-reached
	beforeWriteLock = nil
	if err := s.RevokeToken(ctx, "sample", "test/w"); err != nil {
		t.Fatal(err)
	}
	close(release)
	if err := <-done; storeError(t, err).Status != 401 {
		t.Fatalf("待っている間に取り消した token の送り直し: %v", err)
	}
	if v := version(t, s, "sample"); v != first.Version {
		t.Fatalf("版が変わった: %d (初回 %d)", v, first.Version)
	}
}

// プロジェクトの行のロックを待っている間に token の期限が過ぎると、ロックを取った後の確かめ直しで 401
// (トランザクションの始まりの時刻で判定しない)。通常の変更も、保存済みの opId の送り直しも同じ。
func TestTokenExpiringWhileWaitingForLockIs401(t *testing.T) {
	s := newStore(t)
	importSample(t, s)
	who, _ := writerOf(t, s, "sample")
	m := meta(who)
	m.Fingerprint = strings.Repeat("e", 64)
	in := OpInput{OpID: "5a7c9e1b-3d5f-4a8c-9e0b-2d4f6a8c0e1b", Priority: str("P1")}
	if _, err := s.Op(ctx, "sample", "P-0001", "priority", m, in); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		name  string
		write func() error
	}{
		{"通常の変更", func() error {
			_, err := s.Submit(ctx, "sample", meta(who), ChangesetInput{Changes: []Change{{Op: "create", Kind: "note", Body: str("# メモ\n")}}})
			return err
		}},
		{"保存済みの opId の送り直し", func() error {
			_, err := s.Op(ctx, "sample", "P-0001", "priority", m, in)
			return err
		}},
	} {
		t.Run(c.name, func(t *testing.T) {
			if _, err := s.Pool.Exec(ctx, "UPDATE api_tokens SET expires_at = NULL WHERE id = $1", who.TokenID); err != nil {
				t.Fatal(err)
			}
			before := version(t, s, "sample")
			holder, err := s.Pool.Begin(ctx)
			if err != nil {
				t.Fatal(err)
			}
			defer holder.Rollback(ctx)
			if _, err := holder.Exec(ctx, "SELECT 1 FROM projects WHERE id = 'sample' FOR UPDATE"); err != nil {
				t.Fatal(err)
			}
			done := make(chan error, 1)
			go func() { done <- c.write() }()
			waitForLockWait(t, s)
			if _, err := s.Pool.Exec(ctx, "UPDATE api_tokens SET expires_at = clock_timestamp() + interval '200 milliseconds' WHERE id = $1", who.TokenID); err != nil {
				t.Fatal(err)
			}
			time.Sleep(500 * time.Millisecond)
			if err := holder.Commit(ctx); err != nil {
				t.Fatal(err)
			}
			if err := <-done; storeError(t, err).Status != 401 {
				t.Fatalf("待っている間に期限の過ぎた token: %v", err)
			}
			if v := version(t, s, "sample"); v != before {
				t.Fatalf("版が変わった: %d (前 %d)", v, before)
			}
		})
	}
}

// lockWaiters は、この DB でロックを待っている接続の数。
func lockWaiters(t *testing.T, s *Store) int {
	t.Helper()
	var n int
	if err := s.Pool.QueryRow(ctx, "SELECT count(*) FROM pg_stat_activity WHERE datname = current_database() AND wait_event_type = 'Lock'").Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

// waitForLockWait は、ほかの接続がロックで待ち始めるまで待つ。
func waitForLockWait(t *testing.T, s *Store) {
	t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for {
		if lockWaiters(t, s) > 0 {
			return
		}
		if time.Now().After(deadline) {
			t.Fatal("書き込みがロックで待たない")
		}
		time.Sleep(20 * time.Millisecond)
	}
}

func TestFreezeRacingWriteDoesNotAdvanceAfterFreeze(t *testing.T) {
	s := newStore(t)
	importSample(t, s)
	who, _ := writerOf(t, s, "sample")
	reached, release := make(chan struct{}), make(chan struct{})
	afterFrozenCheck = func(string) { close(reached); <-release }
	defer func() { afterFrozenCheck = nil }()
	done := make(chan error)
	go func() {
		_, err := s.Submit(ctx, "sample", meta(who), ChangesetInput{Changes: []Change{{Op: "create", Kind: "note", Body: str("# メモ\n")}}})
		done <- err
	}()
	<-reached
	afterFrozenCheck = nil
	frozen := make(chan int64)
	go func() {
		v, _, err := s.FreezeProject(context.Background(), "sample")
		if err != nil {
			t.Error(err)
		}
		frozen <- v
	}()
	close(release)
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	v := <-frozen
	if _, err := s.Submit(ctx, "sample", meta(who), ChangesetInput{Changes: []Change{{Op: "create", Kind: "note", Body: str("# メモ\n")}}}); storeError(t, err).Status != 423 {
		t.Fatalf("凍結の後: %v", err)
	}
	if now := version(t, s, "sample"); now != v {
		t.Fatalf("freeze の返した版 %d の後に版が増えた: %d", v, now)
	}
}

// 取り消しは、確かめ直し (recheck) を通った書き込みの確定を待つ。取り消しが返った後に確定する版は無く、
// 同じ token の新しい書き込みも、確定した書き込みの opId の送り直しも断る。
func TestRevokeWaitsForWriteAfterRecheck(t *testing.T) {
	for _, c := range []struct {
		name   string
		who    func(t *testing.T, s *Store) Principal
		revoke func(s *Store) error
		status int
	}{
		{"token の取り消し", func(t *testing.T, s *Store) Principal { who, _ := writerOf(t, s, "sample"); return who },
			func(s *Store) error { return s.RevokeToken(ctx, "sample", "test/w") }, 401},
		{"代理の token の取り消し", func(t *testing.T, s *Store) Principal { return agentOf(t, s, "sample", "codex", someone) },
			func(s *Store) error { return s.RevokeToken(ctx, "sample", "someone/codex") }, 401},
		{"代理する人の権限を外す", func(t *testing.T, s *Store) Principal { return agentOf(t, s, "sample", "codex", someone) },
			func(s *Store) error { return s.RevokeUser(ctx, "sample", someone) }, 403},
	} {
		t.Run(c.name, func(t *testing.T) {
			s := newStore(t)
			importSample(t, s)
			who := c.who(t, s)
			in := OpInput{OpID: "8d2f6b1c-4e7a-4c9d-a1b3-5f7e9c2d4a6b", Priority: str("P1")}
			reached, release := make(chan struct{}), make(chan struct{})
			afterFrozenCheck = func(string) { close(reached); <-release }
			defer func() { afterFrozenCheck = nil }()
			type written struct {
				res WriteResult
				err error
			}
			wrote := make(chan written, 1)
			go func() {
				res, err := s.Op(ctx, "sample", "P-0001", "priority", meta(who), in)
				wrote <- written{res, err}
			}()
			select {
			case <-reached:
			case w := <-wrote:
				t.Fatalf("確かめ直しの後まで進まなかった: %v", w.err)
			}
			afterFrozenCheck = nil
			// 取り消しが返った時点の版を読む
			type done struct {
				version int64
				err     error
			}
			revoked := make(chan done, 1)
			go func() {
				if err := c.revoke(s); err != nil {
					revoked <- done{err: err}
					return
				}
				p, err := s.GetProject(ctx, "sample")
				revoked <- done{p.Version, err}
			}()
			early := waitForLockOr(t, s, revoked)
			close(release)
			w := <-wrote
			if early != nil {
				t.Fatalf("書き込みの確定の前に取り消しが返った (取り消しの時点の版 %d・その後に確定した版 %d %v)", early.version, w.res.Version, w.err)
			}
			if w.err != nil {
				t.Fatalf("先に確かめ直しを通った書き込み: %v", w.err)
			}
			r := <-revoked
			if r.err != nil || r.version != w.res.Version {
				t.Fatalf("取り消しが返った時点の版 = %d %v, want %d", r.version, r.err, w.res.Version)
			}
			_, err := s.Submit(ctx, "sample", meta(who), ChangesetInput{Changes: []Change{{Op: "create", Kind: "note", Body: str("# メモ\n")}}})
			if e := storeError(t, err); e.Status != c.status {
				t.Errorf("取り消した後の書き込み = %v, want %d", e, c.status)
			}
			_, err = s.Op(ctx, "sample", "P-0001", "priority", meta(who), in)
			if e := storeError(t, err); e.Status != c.status {
				t.Errorf("取り消した後の opId の送り直し = %v, want %d", e, c.status)
			}
			if v := version(t, s, "sample"); v != w.res.Version {
				t.Errorf("取り消した後の版 = %d, want %d", v, w.res.Version)
			}
		})
	}
}

// waitForLockOr は、ほかの接続がロックで待ち始めれば nil を、その前に c が答えればその答えを返す。
func waitForLockOr[T any](t *testing.T, s *Store, c <-chan T) *T {
	t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) {
		select {
		case v := <-c:
			return &v
		case <-time.After(20 * time.Millisecond):
		}
		if lockWaiters(t, s) > 0 {
			return nil
		}
	}
	t.Fatal("ロックで待たず、答えも返らない")
	return nil
}

func TestOpIDRetries(t *testing.T) {
	s := newStore(t)
	importSample(t, s)
	who, _ := writerOf(t, s, "sample")
	op := "6f1c2b8e-0d3a-4b7e-9c1d-2a3b4c5d6e7f"
	m := meta(who)
	m.Fingerprint = strings.Repeat("a", 64)
	create := ChangesetInput{OpID: op, Changes: []Change{{Op: "create", Kind: "issue", Key: "a", Slug: "a", Body: str(newIssue)}}}
	first, err := s.Submit(ctx, "sample", m, create)
	if err != nil {
		t.Fatal(err)
	}
	// 先頭を進める (別の記録を変える)
	if _, err := s.Submit(ctx, "sample", meta(who), ChangesetInput{Changes: []Change{{Op: "update", ID: "I-0002", Body: str(strings.Replace(body(t, s, "sample", "I-0002"), "| P3 |", "| P2 |", 1))}}}); err != nil {
		t.Fatal(err)
	}
	again, err := s.Submit(ctx, "sample", m, create)
	if err != nil {
		t.Fatal(err)
	}
	if again.Version != first.Version || again.Created["a"] != first.Created["a"] || strings.Join(again.Records, ",") != strings.Join(first.Records, ",") || version(t, s, "sample") != first.Version+1 {
		t.Fatalf("送り直し: %+v (初回 %+v)", again, first)
	}
	// opId は UUID の大文字も受け、小文字と同じ opId として扱う (RFC 9562 は 16 進の大文字と小文字を同じ値に読む)
	upper := create
	upper.OpID = strings.ToUpper(op)
	if same, err := s.Submit(ctx, "sample", m, upper); err != nil || same.Version != first.Version || same.Created["a"] != first.Created["a"] {
		t.Fatalf("大文字の opId: %+v %v (初回 %+v)", same, err, first)
	}
	// 別の中身なら 409
	other := m
	other.Fingerprint = strings.Repeat("b", 64)
	if _, err := s.Submit(ctx, "sample", other, create); storeError(t, err).Code != "op_id_reused" {
		t.Fatalf("別の中身: %v", err)
	}
	// 世代だけ変えた fixture: base を付けない送り直しは保存済みの結果を今の世代で返し、その組で次の更新が通る
	if _, err := s.Pool.Exec(ctx, "UPDATE projects SET generation = gen_random_uuid() WHERE id = 'sample'"); err != nil {
		t.Fatal(err)
	}
	p, _ := s.GetProject(ctx, "sample")
	retried, err := s.Submit(ctx, "sample", m, create)
	if err != nil || retried.Generation != p.Generation || retried.Version != first.Version || retried.Created["a"] != first.Created["a"] || version(t, s, "sample") != p.Version {
		t.Fatalf("世代の変わった後の送り直し: %+v %v", retried, err)
	}
	b := retried.Version
	if _, err := s.Submit(ctx, "sample", meta(who), ChangesetInput{Base: &b, BaseGeneration: retried.Generation, Changes: []Change{{Op: "update", ID: first.Created["a"], Body: str(strings.Replace(body(t, s, "sample", first.Created["a"]), "| P2 |", "| P1 |", 1))}}}); err != nil {
		t.Fatalf("返った世代と版での更新: %v", err)
	}
	// 前の世代の baseGeneration を付けた送り直しは 409 で、保存済みの結果を返さない
	withGen := create
	withGen.Base, withGen.BaseGeneration = &b, first.Generation
	if _, err := s.Submit(ctx, "sample", m, withGen); storeError(t, err).Code != "generation_mismatch" {
		t.Fatalf("前の世代の送り直し: %v", err)
	}
	// 操作の口も同じ: 先頭を進めてから世代だけを変えた送り直しは、最初にコミットした版と今の世代を返し、版も記録も増えない
	opMeta := meta(who)
	opMeta.Fingerprint = strings.Repeat("c", 64)
	opID := "0b7d4f2a-8c1e-4a6b-9d3f-5e7a9c1b3d5f"
	opFirst, err := s.Op(ctx, "sample", "P-0001", "priority", opMeta, OpInput{OpID: opID, Priority: str("P0")})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Op(ctx, "sample", "I-0002", "priority", meta(who), OpInput{Priority: str("P1")}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Pool.Exec(ctx, "UPDATE projects SET generation = gen_random_uuid() WHERE id = 'sample'"); err != nil {
		t.Fatal(err)
	}
	p, _ = s.GetProject(ctx, "sample")
	planBefore := body(t, s, "sample", "P-0001")
	opAgain, err := s.Op(ctx, "sample", "P-0001", "priority", opMeta, OpInput{OpID: opID, Priority: str("P0")})
	if err != nil || opAgain.Version != opFirst.Version || opAgain.Version == p.Version || opAgain.Generation != p.Generation ||
		version(t, s, "sample") != p.Version || body(t, s, "sample", "P-0001") != planBefore {
		t.Fatalf("世代の変わった後の操作の送り直し: %+v (初回 %+v・先頭 %d) %v", opAgain, opFirst, p.Version, err)
	}
	// token を取り消した後の送り直しは 401 で、保存済みの結果を返さない
	if err := s.RevokeToken(ctx, "sample", "test/w"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Submit(ctx, "sample", m, create); storeError(t, err).Status != 401 {
		t.Fatalf("取り消した後の送り直し: %v", err)
	}
}

func TestLimits(t *testing.T) {
	s := newStore(t)
	importSample(t, s)
	who, _ := writerOf(t, s, "sample")
	many := make([]Change, 201)
	for i := range many {
		many[i] = Change{Op: "create", Kind: "note", Body: str("# メモ\n")}
	}
	if _, err := s.Submit(ctx, "sample", meta(who), ChangesetInput{Changes: many}); storeError(t, err).Status != 413 {
		t.Fatalf("201 記録: %v", err)
	}
	big := strings.Repeat("a", MaxChangeBytes+1)
	if _, err := s.Submit(ctx, "sample", meta(who), ChangesetInput{Changes: []Change{{Op: "create", Kind: "note", Body: &big}}}); storeError(t, err).Status != 413 {
		t.Fatalf("5MB を超える本文: %v", err)
	}
}

func TestDrainRefusesNewWritesAndWaitsForRunning(t *testing.T) {
	s := newStore(t)
	importSample(t, s)
	who, _ := writerOf(t, s, "sample")
	reached, release := make(chan struct{}), make(chan struct{})
	afterFrozenCheck = func(string) { close(reached); <-release }
	defer func() { afterFrozenCheck = nil }()
	done := make(chan error)
	go func() {
		_, err := s.Submit(ctx, "sample", meta(who), ChangesetInput{Changes: []Change{{Op: "create", Kind: "note", Body: str("# メモ\n")}}})
		done <- err
	}()
	<-reached
	afterFrozenCheck = nil
	drained := make(chan bool)
	go func() { drained <- s.Drain(10 * time.Second) }()
	closing := func() bool {
		g := s.gate()
		g.mu.Lock()
		defer g.mu.Unlock()
		return g.closing
	}
	for !closing() {
		time.Sleep(time.Millisecond)
	}
	if _, err := s.Submit(ctx, "sample", meta(who), ChangesetInput{Changes: []Change{{Op: "create", Kind: "note", Body: str("# メモ\n")}}}); storeError(t, err).Status != 503 {
		t.Fatalf("止まる途中の書き込み: %v", err)
	}
	close(release)
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	if !<-drained {
		t.Fatal("待ち切れなかった")
	}
	if v := version(t, s, "sample"); v != 2 {
		t.Fatalf("版 %d", v)
	}
}

// 書き込みの途中でプロセスが止まる (接続が切れる) と、トランザクションごと戻って半端な版が残らない。
func TestInterruptedWriteLeavesNothing(t *testing.T) {
	s := newStore(t)
	importSample(t, s)
	who, _ := writerOf(t, s, "sample")
	reached, release := make(chan struct{}), make(chan struct{})
	afterFrozenCheck = func(string) { close(reached); <-release }
	defer func() { afterFrozenCheck = nil }()
	cctx, cancel := context.WithCancel(ctx)
	done := make(chan error)
	go func() {
		_, err := s.Submit(cctx, "sample", meta(who), ChangesetInput{Changes: []Change{{Op: "create", Kind: "issue", Slug: "a", Body: str(newIssue)}}})
		done <- err
	}()
	<-reached
	cancel()
	close(release)
	if err := <-done; err == nil {
		t.Fatal("止めた書き込みが通った")
	}
	if v := version(t, s, "sample"); v != 1 {
		t.Fatalf("版 %d", v)
	}
	var n int
	s.Pool.QueryRow(ctx, "SELECT count(*) FROM records WHERE project = 'sample'").Scan(&n)
	if n != 8 {
		t.Fatalf("記録 %d 本", n)
	}
	consistent(t, s, "sample")
}

// 検証台帳: 台帳の無いプロジェクトで V の行を変えると 404。ID を書かずに作ると ID は V になり、2 つ目は 409 (duplicate_id)。
func TestLedgerCreateAndMissingLedger(t *testing.T) {
	s := newStore(t)
	if err := s.CreateProject(ctx, ProjectSpec{ID: "empty"}); err != nil {
		t.Fatal(err)
	}
	who, _ := writerOf(t, s, "empty")
	if _, err := s.Op(ctx, "empty", "V", "row", meta(who), OpInput{Row: "V-001", State: "済み", Ref: str("2026-12-10 test 確認")}); storeError(t, err).Status != 404 {
		t.Fatalf("台帳の無いプロジェクトの V の行: %v", err)
	}
	ledger := "# 検証台帳\n\n| ID | 内容 | 担当 | 期限 / トリガー | 状態 | 実施記録 |\n|---|---|---|---|---|---|\n| V-001 | 共有の検証 | test | 2026-12-31 | 未 | |\n"
	res, err := s.Submit(ctx, "empty", meta(who), ChangesetInput{Message: "台帳を作る", Changes: []Change{{Op: "create", Kind: "ledger", Body: &ledger}}})
	if err != nil {
		t.Fatal(err)
	}
	got, err := s.GetRecord(ctx, "empty", "V", 0)
	if err != nil || got.Kind != "ledger" || got.Slug != ledgerSlug || got.Version != res.Version {
		t.Fatalf("ID を書かずに作った台帳: %+v %v", got, err)
	}
	if _, err := s.Submit(ctx, "empty", meta(who), ChangesetInput{Message: "2 つ目の台帳", Changes: []Change{{Op: "create", Kind: "ledger", Body: &ledger}}}); storeError(t, err).Status != 409 || storeError(t, err).Code != "duplicate_id" {
		t.Fatalf("2 つ目の台帳: %v", err)
	}
	if _, err := s.Op(ctx, "empty", "V", "row", meta(who), OpInput{Row: "V-001", State: "スキップ", Ref: str("試し")}); err != nil {
		t.Fatalf("作った台帳の行: %v", err)
	}
}
