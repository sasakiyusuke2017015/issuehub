package store

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"

	"issuehub/core"
	"issuehub/internal/parity"
)

var ctx = context.Background()

func importSample(t *testing.T, s *Store) (core.Input, ImportResult) {
	t.Helper()
	in, _, sha := sample(t)
	res, err := s.Import(ctx, ProjectSpec{ID: "sample"}, in, sha)
	if err != nil {
		t.Fatal(err)
	}
	return in, res
}

// readTree は dir の下のファイルをパス → 中身で読む。
func readTree(t *testing.T, dir string) map[string]string {
	t.Helper()
	out := map[string]string{}
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		body, err := os.ReadFile(p)
		rel, _ := filepath.Rel(dir, p)
		out[filepath.ToSlash(rel)] = string(body)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func storeError(t *testing.T, err error) *Error {
	t.Helper()
	var e *Error
	if !errors.As(err, &e) {
		t.Fatalf("Error でない: %v", err)
	}
	return e
}

func TestImportThenExportGivesSameOutputs(t *testing.T) {
	s := newStore(t)
	importSample(t, s)
	dir := filepath.Join(t.TempDir(), "export")
	if _, err := s.ExportDir(ctx, "sample", dir, true); err != nil {
		t.Fatal(err)
	}
	want := readTree(t, filepath.Join("testdata", "outputs"))
	delete(want, "README.md") // 索引は持たない
	got := readTree(t, filepath.Join(dir, "outputs"))
	if !reflect.DeepEqual(got, want) {
		for k := range want {
			if got[k] != want[k] {
				t.Errorf("%s が違う:\n%s", k, strings.Join(diffLines(want[k], got[k]), "\n"))
			}
		}
		for k := range got {
			if _, ok := want[k]; !ok {
				t.Errorf("余分なファイル: %s", k)
			}
		}
	}
	if entries, _ := os.ReadDir(dir); len(entries) != 1 {
		t.Fatalf("legacy の書き出しは記録の置き場だけ: %v", entries)
	}
}

func diffLines(a, b string) []string {
	la, lb := strings.Split(a, "\n"), strings.Split(b, "\n")
	out := []string{}
	for i := 0; i < len(la) || i < len(lb); i++ {
		var x, y string
		if i < len(la) {
			x = la[i]
		}
		if i < len(lb) {
			y = lb[i]
		}
		if x != y {
			out = append(out, "- "+x, "+ "+y)
		}
	}
	return out
}

func TestImportRefusesNonEmptyProject(t *testing.T) {
	s := newStore(t)
	in, _ := importSample(t, s)
	_, err := s.Import(ctx, ProjectSpec{ID: "sample"}, in, "again")
	if e := storeError(t, err); e.Status != 409 || e.Code != "not_empty" {
		t.Fatalf("空でないプロジェクトへの取り込み = %+v", e)
	}
	p, err := s.GetProject(ctx, "sample")
	if err != nil {
		t.Fatal(err)
	}
	if p.Version != 1 {
		t.Fatalf("版が進んだ: %d", p.Version)
	}
}

// 先に作った空のプロジェクトへ取り込むと、検査に通した記録の設定を DB に入れる (以後の導出が同じ設定で動く)。
func TestImportIntoEmptyProjectAdoptsRecordSettings(t *testing.T) {
	s := newStore(t)
	if err := s.CreateProject(ctx, ProjectSpec{ID: "sample"}); err != nil {
		t.Fatal(err)
	}
	in, _, sha := sample(t)
	in.ReviewTargetSince = "2099-01-01"
	if _, err := s.Import(ctx, ProjectSpec{ID: "sample", BaseBranch: "develop", OutputsName: in.OutputsName, ReviewTargetSince: in.ReviewTargetSince}, in, sha); err != nil {
		t.Fatal(err)
	}
	p, err := loadProject(ctx, s.Pool, "sample", false)
	if err != nil {
		t.Fatal(err)
	}
	if p.BaseBranch != "develop" || p.OutputsName != "outputs" || p.ReviewTargetSince != "2099-01-01" {
		t.Fatalf("設定 = %+v", p.ProjectSpec)
	}
}

// 記録の設定に baseBranch が無ければ、プロジェクトを作った時の基準ブランチを残す (既定値で上書きしない)。
func TestImportKeepsBaseBranchWhenRecordSettingsHaveNone(t *testing.T) {
	s := newStore(t)
	if err := s.CreateProject(ctx, ProjectSpec{ID: "sample", BaseBranch: "develop"}); err != nil {
		t.Fatal(err)
	}
	in, _, sha := sample(t)
	if _, err := s.Import(ctx, ProjectSpec{ID: "sample", OutputsName: in.OutputsName}, in, sha); err != nil {
		t.Fatal(err)
	}
	p, err := loadProject(ctx, s.Pool, "sample", false)
	if err != nil {
		t.Fatal(err)
	}
	if p.BaseBranch != "develop" {
		t.Fatalf("基準ブランチ = %q, want develop", p.BaseBranch)
	}
}

func TestImportRefusesDifferentForge(t *testing.T) {
	s := newStore(t)
	if err := s.CreateProject(ctx, ProjectSpec{ID: "sample", Forge: "gitea", Repo: "o/r"}); err != nil {
		t.Fatal(err)
	}
	in, _, sha := sample(t)
	_, err := s.Import(ctx, ProjectSpec{ID: "sample", Forge: "github", Repo: "o/r"}, in, sha)
	if e := storeError(t, err); e.Status != 409 || e.Code != "settings_mismatch" {
		t.Fatalf("forge の違う取り込み = %+v", e)
	}
}

// 取り込みの中の一致の検査は DB の改訂から導き直す。改訂が元と違えば、記録・版・番号をまとめて戻す。
func TestImportRollsBackWhenStoredRevisionDiffers(t *testing.T) {
	s := newStore(t)
	if err := s.CreateProject(ctx, ProjectSpec{ID: "sample"}); err != nil {
		t.Fatal(err)
	}
	afterImportWrite = func(ctx context.Context, tx pgx.Tx, project string) error {
		_, err := tx.Exec(ctx, "UPDATE record_revisions SET body = body || 'x' WHERE project = $1 AND record_id = 'I-0001'", project)
		return err
	}
	t.Cleanup(func() { afterImportWrite = nil })
	in, _, sha := sample(t)
	_, err := s.Import(ctx, ProjectSpec{ID: "sample"}, in, sha)
	if e := storeError(t, err); e.Status != 422 || e.Code != "parity" {
		t.Fatalf("改訂の違う取り込み = %+v", e)
	}
	p, err := s.GetProject(ctx, "sample")
	if err != nil {
		t.Fatal(err)
	}
	if p.Version != 0 || len(p.Counts) != 0 || p.Next["I"] != 1 || p.Next["P"] != 1 {
		t.Fatalf("戻っていない: 版 %d・記録 %v・次の番号 %v", p.Version, p.Counts, p.Next)
	}
	var n int
	if err := s.Pool.QueryRow(ctx, "SELECT count(*) FROM changesets WHERE project = 'sample'").Scan(&n); err != nil || n != 0 {
		t.Fatalf("版の記録が残る: %d %v", n, err)
	}
}

// CRLF と LF の混じった sync 済みの記録も取り込める。書き出しは改行の違いを除いて同じ。
func TestImportMixedLineEndings(t *testing.T) {
	src := t.TempDir()
	if err := os.CopyFS(src, os.DirFS("testdata")); err != nil {
		t.Fatal(err)
	}
	rel := filepath.Join("outputs", "issues", "I-0001-sample.md")
	raw, err := os.ReadFile(filepath.Join(src, rel))
	if err != nil {
		t.Fatal(err)
	}
	mixed := strings.TrimSuffix(string(raw), "\n") + "\r\n"
	if err := os.WriteFile(filepath.Join(src, rel), []byte(mixed), 0o644); err != nil {
		t.Fatal(err)
	}
	repo, sha := gitRepo(t, src)
	in, full, _, err := parity.Load(repo, sha)
	if err != nil {
		t.Fatal(err)
	}
	s := newStore(t)
	if _, err := s.Import(ctx, ProjectSpec{ID: "sample"}, in, full); err != nil {
		t.Fatal(err)
	}
	if diffs, _, err := s.Parity(ctx, "sample", in); err != nil || len(diffs) != 0 {
		t.Fatalf("parity = %v %v", diffs, err)
	}
	doc, err := s.GetRecord(ctx, "sample", "I-0001", 0)
	if err != nil {
		t.Fatal(err)
	}
	if !sameText(doc.Body, mixed) {
		t.Fatalf("改行の違いのほかに違う:\n%s", doc.Body)
	}
	// 改行の違いのほかの違いは許さない
	if sameText(doc.Body, mixed+"x") {
		t.Fatal("本文の違いを見逃す")
	}
}

// 撤回の Plan と統合先のある Plan の、切り出した子の無い `統合` 行の参照は人の値で、取り込んでも消えない。
func TestImportKeepsUnderivedMergeRefs(t *testing.T) {
	src := t.TempDir()
	if err := os.CopyFS(src, os.DirFS("testdata")); err != nil {
		t.Fatal(err)
	}
	rel := filepath.Join(src, "outputs", "plans", "P-0002-withdrawn.md")
	raw, err := os.ReadFile(rel)
	if err != nil {
		t.Fatal(err)
	}
	row := "| PR | PR 2 | 切り出した実装 | 統合 | P-0009 に切り出す予定だった |"
	prev := "| PR | PR 1 | やめた実装 | 廃止 | 撤回した |"
	if !strings.Contains(string(raw), prev) {
		t.Fatal("行を足す位置が無い")
	}
	text := strings.Replace(string(raw), prev, prev+"\n"+row, 1)
	if err := os.WriteFile(rel, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
	repo, sha := gitRepo(t, src)
	in, full, _, err := parity.Load(repo, sha)
	if err != nil {
		t.Fatal(err)
	}
	s := newStore(t)
	if _, err := s.Import(ctx, ProjectSpec{ID: "sample"}, in, full); err != nil {
		t.Fatal(err)
	}
	doc, err := s.GetRecord(ctx, "sample", "P-0002", 0)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(doc.Body, row) {
		t.Fatalf("参照が消えた:\n%s", doc.Body)
	}
}

func TestImportSetsNextNumbersToMaxPlusOne(t *testing.T) {
	s := newStore(t)
	importSample(t, s)
	p, err := s.GetProject(ctx, "sample")
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]int{"P": 3, "R": 2, "I": 3, "A": 1, "F": 3, "N": 1}
	if !reflect.DeepEqual(p.Next, want) {
		t.Fatalf("次の番号 = %v, want %v", p.Next, want)
	}
	wantCounts := map[string]int{"plan": 2, "review": 1, "issue": 2, "flow": 2, "ledger": 1}
	if !reflect.DeepEqual(p.Counts, wantCounts) {
		t.Fatalf("記録の数 = %v, want %v", p.Counts, wantCounts)
	}
}

func TestHumanStatesSurviveImportAndExport(t *testing.T) {
	s := newStore(t)
	importSample(t, s)
	var plan, issue, open string
	for id, dst := range map[string]*string{"P-0002": &plan, "I-0002": &issue, "P-0001": &open} {
		if err := s.Pool.QueryRow(ctx, "SELECT human_state FROM records WHERE project = 'sample' AND id = $1", id).Scan(dst); err != nil {
			t.Fatal(err)
		}
	}
	if plan != "withdrawn" || issue != "wontdo" || open != "" {
		t.Fatalf("人が書く状態 = %q %q %q", plan, issue, open)
	}
	// 改訂には人の値が残り、生成物は残らない
	var body string
	if err := s.Pool.QueryRow(ctx, "SELECT body FROM record_revisions WHERE project = 'sample' AND record_id = 'P-0002'").Scan(&body); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(body, "| ステータス | ❌ 撤回 |") {
		t.Fatalf("撤回が改訂に無い:\n%s", body)
	}
	if err := s.Pool.QueryRow(ctx, "SELECT body FROM record_revisions WHERE project = 'sample' AND record_id = 'P-0001'").Scan(&body); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(body, "| ステータス |  |") || strings.Contains(body, "| レビュー | R-0001 | 生成 |") {
		t.Fatalf("生成物が改訂に残る:\n%s", body)
	}
	for id, want := range map[string]string{"P-0002": "| ステータス | ❌ 撤回 |", "I-0002": "| 状態 | やらない |", "P-0001": "| ステータス | ⚪ 実装待ち |"} {
		doc, err := s.GetRecord(ctx, "sample", id, 0)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(doc.Body, want) {
			t.Fatalf("%s の文書に %q が無い:\n%s", id, want, doc.Body)
		}
	}
}

func TestImportStopsWhenCheckFails(t *testing.T) {
	s := newStore(t)
	in, _, sha := sample(t)
	for i, r := range in.Records {
		if r.ID == "R-0001" {
			in.Records[i].Text = strings.Replace(r.Text, "| 対象 | P-0001 | |", "| 対象 | P-0009 | |", 1)
		}
	}
	_, err := s.Import(ctx, ProjectSpec{ID: "sample"}, in, sha)
	if e := storeError(t, err); e.Status != 422 || e.Code != "check_failed" {
		t.Fatalf("検査に落ちた取り込み = %+v", e)
	}
	if _, err := s.GetProject(ctx, "sample"); !IsNotFound(err) {
		t.Fatalf("検査に落ちたのにプロジェクトができた: %v", err)
	}
}

// 番号は、次の番号 (最大 + 1) まで int4 に入る範囲だけを受け付ける。
func TestInvalidRecordsNumberRange(t *testing.T) {
	rec := func(n int) core.Record {
		id := fmt.Sprintf("I-%d", n)
		return core.Record{ID: id, Name: id + "-x", Kind: core.KindIssue, Text: "x"}
	}
	if got := invalidRecords([]core.Record{rec(math.MaxInt32 - 1)}); len(got) != 0 {
		t.Fatalf("上限の 1 つ手前を止めた: %v", got)
	}
	if got := invalidRecords([]core.Record{rec(math.MaxInt32)}); len(got) != 1 {
		t.Fatalf("次の番号があふれる番号を通した: %v", got)
	}
}

// 取り込みも、書く口と同じく本文が BOM で始まる記録を入れない (途中の BOM は本文のうち)。
func TestInvalidRecordsBOM(t *testing.T) {
	rec := func(text string) core.Record {
		return core.Record{ID: "I-0001", Name: "I-0001-x", Kind: core.KindIssue, Text: text}
	}
	if got := invalidRecords([]core.Record{rec("\xef\xbb\xbf# I-0001: x\n")}); len(got) != 1 || !strings.Contains(got[0], "BOM (U+FEFF)") {
		t.Fatalf("BOM で始まる本文: %v", got)
	}
	if got := invalidRecords([]core.Record{rec("# I-0001: x\n\xef\xbb\xbf\n")}); len(got) != 0 {
		t.Fatalf("途中の BOM: %v", got)
	}
}

// changes[].key は {{new:<key>}} に書ける文字だけ (core の置き換えの式が空白と {・} を key に含めない)。
func TestValidKey(t *testing.T) {
	for k, want := range map[string]bool{
		"a": true, "plan-1": true, "論点": true, "a.b_c": true,
		"a b": false, "a\tb": false, "a\nb": false, "a　b": false, "a{b": false, "a}b": false, "a\x00b": false, "a\xffb": false,
	} {
		if got := validKey(k); got != want {
			t.Errorf("validKey(%q) = %v, want %v", k, got, want)
		}
	}
}

// DB の制約で入らない記録は、DB の誤りでなく 422 invalid で記録の名前を並べて止める。
func TestImportRefusesRecordsTheDBCannotHold(t *testing.T) {
	s := newStore(t)
	in, _, sha := sample(t)
	var dup core.Record
	for _, r := range in.Records {
		if r.ID == "P-0002" {
			dup = r
		}
	}
	dup.Name = "P-0002-dup"
	in.Records = append(in.Records, dup, core.Record{ID: "I-99999999999", Name: "I-99999999999-x", Kind: core.KindIssue, Text: "# I-99999999999: x\n"})
	in.Records = append(in.Records, core.Record{ID: "R-new-x-review", Name: "R-new-x-review", Kind: core.KindReview, Text: "# Review: x\n"})
	retitled := map[core.Kind]string{}
	for i, r := range in.Records {
		if r.ID == "R-0001" {
			in.Records[i].Text = r.Text + "\x00"
		}
		// 起票とフローの見出しの ID をファイル名と違う ID にする (issueflow の check の入力エラー)
		if (r.Kind == core.KindIssue || r.Kind == core.KindFlow) && retitled[r.Kind] == "" && strings.HasPrefix(r.Text, "# "+r.ID+":") {
			in.Records[i].Text = "# " + r.ID[:2] + "0099:" + strings.TrimPrefix(r.Text, "# "+r.ID+":")
			retitled[r.Kind] = r.ID
		}
	}
	if retitled[core.KindIssue] == "" || retitled[core.KindFlow] == "" {
		t.Fatalf("見出しを変える起票とフローが sample に無い: %v", retitled)
	}
	_, err := s.Import(ctx, ProjectSpec{ID: "sample"}, in, sha)
	e := storeError(t, err)
	if e.Status != 422 || e.Code != "invalid" {
		t.Fatalf("入らない記録の取り込み = %+v", e)
	}
	got := fmt.Sprint(e.Details)
	for _, want := range []string{"P-0002: 同じ ID の記録が 2 本ある", "I-99999999999: 記録の ID が読めないか、番号が大きすぎる", "R-0001: 本文が UTF-8 でないか NUL を含む",
		"R-new-x-review: 仮の名前のまま。取り込む前に issueflow assign で番号を振る",
		retitled[core.KindIssue] + ": 見出しの ID (I-0099) がファイル名と違う", retitled[core.KindFlow] + ": 見出しの ID (F-0099) がファイル名と違う"} {
		if !strings.Contains(got, want) {
			t.Fatalf("%q が無い:\n%s", want, got)
		}
	}
	if _, err := s.GetProject(ctx, "sample"); !IsNotFound(err) {
		t.Fatalf("止めたのにプロジェクトができた: %v", err)
	}
}

func TestParityAfterImport(t *testing.T) {
	s := newStore(t)
	in, _ := importSample(t, s)
	diffs, counts, err := s.Parity(ctx, "sample", in)
	if err != nil {
		t.Fatal(err)
	}
	if len(diffs) != 0 {
		t.Fatalf("違い = %+v", diffs)
	}
	if counts[core.KindPlan] != 2 || counts[core.KindLedger] != 1 {
		t.Fatalf("数 = %v", counts)
	}
	// 生成物の写しが導き直した文書と違えば、違いに出る
	if _, err := s.Pool.Exec(ctx, "UPDATE derived SET body = body || 'x' WHERE project = 'sample' AND record_id = 'I-0001'"); err != nil {
		t.Fatal(err)
	}
	diffs, _, err = s.Parity(ctx, "sample", in)
	if err != nil {
		t.Fatal(err)
	}
	if len(diffs) != 1 || diffs[0].Record != "I-0001" {
		t.Fatalf("写しの違い = %+v", diffs)
	}
}

func TestListRecordsPages(t *testing.T) {
	s := newStore(t)
	importSample(t, s)
	ids := []string{}
	cursor := ""
	for range 10 {
		page, err := s.ListRecords(ctx, "sample", "", Page{Limit: 3, Cursor: cursor})
		if err != nil {
			t.Fatal(err)
		}
		if page.Total != 8 {
			t.Fatalf("total = %d", page.Total)
		}
		for _, m := range page.Items {
			ids = append(ids, m.ID)
		}
		if page.NextCursor == nil {
			break
		}
		cursor = *page.NextCursor
	}
	want := []string{"F-0001", "F-0002", "I-0001", "I-0002", "P-0001", "P-0002", "R-0001", "V"}
	if !reflect.DeepEqual(ids, want) {
		t.Fatalf("一覧 = %v", ids)
	}
	plans, err := s.ListRecords(ctx, "sample", "plan", Page{Limit: 50})
	if err != nil {
		t.Fatal(err)
	}
	if plans.Total != 2 || plans.Items[0].Status != "⚪ 実装待ち" || plans.Items[1].HumanState != "withdrawn" || plans.Items[0].Title != "試しの Plan" {
		t.Fatalf("Plan の一覧 = %+v", plans)
	}
	if _, err := s.ListRecords(ctx, "sample", "", Page{Limit: 3, Cursor: "!!"}); storeError(t, err).Status != 400 {
		t.Fatal("読めない cursor が 400 でない")
	}
	if _, err := s.ListRecords(ctx, "nothing", "", Page{Limit: 3}); !IsNotFound(err) {
		t.Fatal("無いプロジェクトが 404 でない")
	}
}

func TestGetRecordAtRevision(t *testing.T) {
	s := newStore(t)
	importSample(t, s)
	doc, err := s.GetRecord(ctx, "sample", "P-0001", 1)
	if err != nil {
		t.Fatal(err)
	}
	if !doc.Rendered || doc.At != 1 || doc.Version != 1 || !strings.HasPrefix(doc.Body, "# Plan: 試しの Plan") {
		t.Fatalf("改訂 1 = %+v", doc)
	}
	if _, err := s.GetRecord(ctx, "sample", "P-0001", 2); !IsNotFound(err) {
		t.Fatal("無い改訂が 404 でない")
	}
	if _, err := s.GetRecord(ctx, "sample", "P-0009", 0); !IsNotFound(err) {
		t.Fatal("無い記録が 404 でない")
	}
	revs, err := s.ListRevisions(ctx, "sample", "P-0001", Page{Limit: 50})
	if err != nil {
		t.Fatal(err)
	}
	if revs.Total != 1 || len(revs.Items) != 1 || revs.NextCursor != nil || revs.Items[0].Version != 1 || revs.Items[0].Channel != "import" {
		t.Fatalf("改訂の一覧 = %+v", revs)
	}
	if _, err := s.ListRevisions(ctx, "sample", "P-0001", Page{Limit: 50, Cursor: "!"}); storeError(t, err).Status != 400 {
		t.Fatal("読めない cursor が 400 でない")
	}
	sets, err := s.ListChangesets(ctx, "sample", Page{Limit: 50})
	if err != nil {
		t.Fatal(err)
	}
	if sets.Total != 1 || len(sets.Items[0].Records) != 8 || !strings.HasPrefix(sets.Items[0].Message, "取り込み ") {
		t.Fatalf("版の一覧 = %+v", sets)
	}
}

func TestExportTarHasOutputsAndManifest(t *testing.T) {
	s := newStore(t)
	importSample(t, s)
	var buf bytes.Buffer
	m, err := s.ExportTar(ctx, "sample", &buf)
	if err != nil {
		t.Fatal(err)
	}
	gz, err := gzip.NewReader(&buf)
	if err != nil {
		t.Fatal(err)
	}
	tr := tar.NewReader(gz)
	files := map[string]string{}
	for {
		h, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		if h.Typeflag == tar.TypeReg {
			body, _ := io.ReadAll(tr)
			files[h.Name] = string(body)
		}
	}
	var got Manifest
	if err := json.Unmarshal([]byte(files["manifest.json"]), &got); err != nil {
		t.Fatal(err)
	}
	if got.Version != 1 || len(got.Records) != 8 || got.Next["P"] != 3 {
		t.Fatalf("目録 = %+v", got)
	}
	for p, sum := range m.Files {
		if sha256Hex(files[p]) != sum {
			t.Fatalf("%s の SHA-256 が目録と違う", p)
		}
	}
	if len(files) != len(m.Files)+1 {
		t.Fatalf("tar のファイル = %d, 目録 = %d", len(files), len(m.Files))
	}
	// ディレクトリへの書き出し (legacy でない) と同じ中身
	dir := t.TempDir()
	if _, err := s.ExportDir(ctx, "sample", dir, false); err != nil {
		t.Fatal(err)
	}
	tree := readTree(t, dir)
	for p, body := range files {
		if p != "manifest.json" && tree[p] != body {
			t.Fatalf("%s が書き出しと違う", p)
		}
	}
	if _, ok := tree["manifest.json"]; !ok {
		t.Fatal("書き出しに manifest.json が無い")
	}
}

// 書き出しは取り込みと重なっても、前 (版 0・記録なし・番号 1) か後 (版 1・全部) のどちらかに揃う。
func TestExportDuringImportIsOneVersion(t *testing.T) {
	s := newStore(t)
	if err := s.CreateProject(ctx, ProjectSpec{ID: "sample"}); err != nil {
		t.Fatal(err)
	}
	in, _, sha := sample(t)
	done := make(chan error, 1)
	go func() {
		_, err := s.Import(ctx, ProjectSpec{ID: "sample"}, in, sha)
		done <- err
	}()
	check := func(m Manifest) {
		t.Helper()
		switch {
		case m.Version == 0 && len(m.Records) == 0 && m.Next["P"] == 1 && m.Next["I"] == 1:
		case m.Version == 1 && len(m.Records) == len(in.Records) && m.Next["P"] == 3 && m.Next["I"] == 3:
		default:
			t.Fatalf("版が混ざった: 版 %d・記録 %d・次の番号 %v", m.Version, len(m.Records), m.Next)
		}
	}
	for finished := false; !finished; {
		select {
		case err := <-done:
			if err != nil {
				t.Fatal(err)
			}
			finished = true
		default:
		}
		m, err := s.ExportTar(ctx, "sample", io.Discard)
		if err != nil {
			t.Fatal(err)
		}
		check(m)
	}
}

func TestExportRefusesNonEmptyDir(t *testing.T) {
	s := newStore(t)
	importSample(t, s)
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "x"), nil, 0o644)
	if _, err := s.ExportDir(ctx, "sample", dir, true); err == nil {
		t.Fatal("空でない書き出し先に書いた")
	}
}

func TestListRevisionsPages(t *testing.T) {
	s := newStore(t)
	importSample(t, s)
	for v := 2; v <= 3; v++ {
		if _, err := s.Pool.Exec(ctx, `INSERT INTO changesets (project, version, author, channel, message, record_ids)
			VALUES ('sample', $1, 't', 'api', 'm', '{P-0001}')`, v); err != nil {
			t.Fatal(err)
		}
		if _, err := s.Pool.Exec(ctx, `INSERT INTO record_revisions (project, record_id, revision, version, body, human_state, sha256)
			VALUES ('sample', 'P-0001', $1, $2, 'b', '', $3)`, v, int64(v), sha256Hex("b")); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := s.Pool.Exec(ctx, "UPDATE records SET current_revision = 3 WHERE project = 'sample' AND id = 'P-0001'"); err != nil {
		t.Fatal(err)
	}
	got := []int{}
	cursor := ""
	for pages := 0; ; pages++ {
		page, err := s.ListRevisions(ctx, "sample", "P-0001", Page{Limit: 2, Cursor: cursor})
		if err != nil {
			t.Fatal(err)
		}
		if page.Total != 3 || pages > 1 {
			t.Fatalf("ページ = %+v", page)
		}
		for _, r := range page.Items {
			got = append(got, r.Revision)
		}
		if page.NextCursor == nil {
			break
		}
		cursor = *page.NextCursor
	}
	if !reflect.DeepEqual(got, []int{3, 2, 1}) {
		t.Fatalf("改訂 = %v", got)
	}
}

func TestListProjectsPages(t *testing.T) {
	s := newStore(t)
	for _, id := range []string{"c", "a", "b"} {
		if err := s.CreateProject(ctx, ProjectSpec{ID: id}); err != nil {
			t.Fatal(err)
		}
	}
	got := []string{}
	cursor := ""
	for pages := 0; ; pages++ {
		page, err := s.ListProjects(ctx, Page{Limit: 2, Cursor: cursor})
		if err != nil {
			t.Fatal(err)
		}
		if page.Total != 3 || pages > 1 {
			t.Fatalf("ページ = %+v", page)
		}
		for _, p := range page.Items {
			got = append(got, p.ID)
		}
		if page.NextCursor == nil {
			break
		}
		cursor = *page.NextCursor
	}
	if strings.Join(got, ",") != "a,b,c" {
		t.Fatalf("一覧 = %v", got)
	}
	if _, err := s.ListProjects(ctx, Page{Limit: 2, Cursor: "!"}); storeError(t, err).Status != 400 {
		t.Fatal("読めない cursor が 400 でない")
	}
}

func TestCreateProjectValidates(t *testing.T) {
	s := newStore(t)
	for _, spec := range []ProjectSpec{{ID: "Bad"}, {ID: "x", Forge: "gitlab", Repo: "a/b"}, {ID: "x", Forge: "github"}, {ID: "x", Repo: "a/b"}} {
		if err := s.CreateProject(ctx, spec); storeError(t, err).Status != 422 {
			t.Fatalf("%+v が通った", spec)
		}
	}
	if err := s.CreateProject(ctx, ProjectSpec{ID: "hub", Forge: "github", Repo: "owner/issuehub"}); err != nil {
		t.Fatal(err)
	}
	if err := s.CreateProject(ctx, ProjectSpec{ID: "hub"}); storeError(t, err).Status != 409 {
		t.Fatal("同じ ID で 2 回作れた")
	}
	p, err := s.GetProject(ctx, "hub")
	if err != nil {
		t.Fatal(err)
	}
	if *p.Forge != "github" || *p.Repo != "owner/issuehub" || p.Next["N"] != 1 || p.Version != 0 {
		t.Fatalf("プロジェクト = %+v", p)
	}
}
