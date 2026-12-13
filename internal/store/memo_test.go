package store

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"
	"testing"

	"issuehub/core"
	"issuehub/internal/parity"
)

var (
	stampRe      = regexp.MustCompile(`\d{4}-\d{2}-\d{2} \d{2}:\d{2} JST`)
	generationRe = regexp.MustCompile(`"generation":"[^"]*"`)
)

// shown は書き込みと読みの結果を比べられる形にする (世代はプロジェクトごとに違う値なので除く。時刻は分の境目をまたぐので除く)。
func shown(label string, v any, err error) string {
	b, _ := json.Marshal(v)
	s := generationRe.ReplaceAllString(string(b), `"generation":"<世代>"`)
	return stampRe.ReplaceAllString(fmt.Sprintf("%s: %s %v", label, s, err), "<時刻>")
}

// 書き込みは、変えていない記録の読みを中身ごとに覚えて使い回す (core の覚え)。覚えを使う書き込みの列と、毎回全部を
// 読み直す書き込みの列 (core.SetMemo(false)) で、各書き込みの結果・断り・書き出した記録の木・棚卸しが同じになる。
// 取り込み・作成・判断ログ・やらない・回収の写し・大きな本文の更新・凍結を混ぜる。ai_edu の記録は ISSUEHUB_AIEDU_CLONE と
// ISSUEHUB_AIEDU_SHA があるときだけ。
func TestMemoWritesSameAsRereading(t *testing.T) {
	t.Run("sample", func(t *testing.T) {
		in, _, sha := sample(t)
		memoSequenceSame(t, ProjectSpec{}, in, sha)
	})
	t.Run("ai_edu", func(t *testing.T) {
		clone, sha := os.Getenv("ISSUEHUB_AIEDU_CLONE"), os.Getenv("ISSUEHUB_AIEDU_SHA")
		if clone == "" || sha == "" {
			t.Skip("ISSUEHUB_AIEDU_CLONE と ISSUEHUB_AIEDU_SHA が無い")
		}
		in, full, _, err := parity.Load(clone, sha)
		if err != nil {
			t.Fatal(err)
		}
		memoSequenceSame(t, ProjectSpec{BaseBranch: "develop", OutputsName: in.OutputsName, ReviewTargetSince: in.ReviewTargetSince}, in, full)
	})
}

func fencePlan(kb int) string {
	var b strings.Builder
	b.WriteString("## 背景\n\n")
	for b.Len() < kb*1024 {
		b.WriteString("```\nx\n```\n\n\n")
	}
	return decidePlan(b.String() + "\n")
}

func memoSequenceSame(t *testing.T, spec ProjectSpec, in core.Input, commit string) {
	defer core.SetMemo(true)
	s := newStore(t)
	type run struct {
		project string
		who     Principal
		ids     map[string]string
		out     []string
	}
	const on, off = "memo-kept", "memo-reread"
	runs := []*run{{project: on}, {project: off}}
	for _, r := range runs {
		core.SetMemo(r.project == on)
		sp := spec
		sp.ID = r.project
		res, err := s.Import(ctx, sp, in, commit)
		r.out = append(r.out, shown("import", res, err))
		r.who, _ = writerOf(t, s, r.project)
		r.ids = map[string]string{}
	}
	firstPlan := ""
	if list, err := s.ListRecords(ctx, on, "plan", Page{}); err == nil && len(list.Items) > 0 {
		firstPlan = list.Items[0].ID
	}
	steps := []func(r *run) (any, error){
		func(r *run) (any, error) {
			res, err := s.Submit(ctx, r.project, meta(r.who), ChangesetInput{Changes: []Change{
				{Op: "create", Kind: "issue", Key: "i", Slug: "i", Body: str(newIssue)},
				{Op: "create", Kind: "plan", Key: "p", Slug: "p", Body: str(decidePlan(""))},
			}})
			r.ids["i"], r.ids["p"] = res.Created["i"], res.Created["p"]
			return res, err
		},
		func(r *run) (any, error) {
			return s.Op(ctx, r.project, r.ids["p"], "log-decision", meta(r.who), OpInput{Decision: "決めた", Reason: "確認用"})
		},
		func(r *run) (any, error) {
			res, err := s.CreateIssue(ctx, r.project, meta(r.who), IssueInput{Title: "二つ目"})
			r.ids["i2"] = res.Created["issue"]
			return res, err
		},
		// 同じ起票を回収する 2 本目の Plan (同じフローへ写す) と、大きなフェンスの多い Plan
		func(r *run) (any, error) {
			res, err := s.Submit(ctx, r.project, meta(r.who), ChangesetInput{Changes: []Change{
				{Op: "create", Kind: "plan", Key: "p2", Slug: "p2", Body: str(strings.ReplaceAll(decidePlan(""), "{{new:i}}", r.ids["i"]))},
				{Op: "create", Kind: "issue", Key: "i", Slug: "i3", Body: str(newIssue)},
				{Op: "create", Kind: "plan", Key: "p", Slug: "big", Body: str(fencePlan(64))},
			}})
			r.ids["p2"], r.ids["big"] = res.Created["p2"], res.Created["p"]
			return res, err
		},
		func(r *run) (any, error) {
			return s.Op(ctx, r.project, r.ids["i2"], "wontdo", meta(r.who), OpInput{Reason: "要らない"})
		},
		func(r *run) (any, error) {
			if firstPlan == "" {
				return nil, nil
			}
			return s.Op(ctx, r.project, firstPlan, "log-decision", meta(r.who), OpInput{Decision: "取り込んだ Plan に足す", Reason: "確認用"})
		},
		func(r *run) (any, error) {
			return s.Op(ctx, r.project, r.ids["big"], "log-decision", meta(r.who), OpInput{Decision: "大きい Plan に足す", Reason: "確認用"})
		},
		func(r *run) (any, error) {
			return s.Op(ctx, r.project, r.ids["p"], "decide", meta(r.who), OpInput{Issue: "論点 1", Choice: "a", Reason: "確認用"})
		},
		func(r *run) (any, error) {
			return s.Op(ctx, r.project, r.ids["i2"], "wontdo", meta(r.who), OpInput{Undo: true})
		},
		func(r *run) (any, error) {
			v, already, err := s.FreezeProject(ctx, r.project)
			return fmt.Sprint(v, already), err
		},
		func(r *run) (any, error) {
			return s.Op(ctx, r.project, r.ids["p"], "log-decision", meta(r.who), OpInput{Decision: "凍結の後", Reason: "確認用"})
		},
	}
	for i, step := range steps {
		for _, r := range runs {
			core.SetMemo(r.project == on)
			res, err := step(r)
			r.out = append(r.out, shown(fmt.Sprint(i), res, err))
		}
	}
	core.SetMemo(true)
	trees := []map[string]string{}
	for _, r := range runs {
		audit, err := s.Audit(ctx, r.project)
		r.out = append(r.out, shown("audit", audit, err))
		backlog, err := s.Backlog(ctx, r.project, false)
		r.out = append(r.out, shown("backlog", backlog, err))
		dir := filepath.Join(t.TempDir(), r.project)
		if _, err := s.ExportDir(ctx, r.project, dir, true); err != nil {
			t.Fatal(err)
		}
		tree := readTree(t, dir)
		for k, v := range tree {
			tree[k] = stampRe.ReplaceAllString(v, "<時刻>")
		}
		trees = append(trees, tree)
	}
	// 凍結の後の書き込み (最後) のほかは通っていること (断りを比べているだけの試験にしない)
	for i, o := range runs[0].out[1 : len(runs[0].out)-3] {
		if !strings.HasSuffix(o, " <nil>") {
			t.Errorf("書き込み %d が通らない: %.300s", i, o)
		}
	}
	if last := runs[0].out[len(runs[0].out)-3]; strings.HasSuffix(last, " <nil>") {
		t.Errorf("凍結の後の書き込みが通った: %.300s", last)
	}
	for i := range runs[0].out {
		a := strings.ReplaceAll(runs[0].out[i], on, "<p>")
		b := strings.ReplaceAll(runs[1].out[i], off, "<p>")
		if a != b {
			t.Errorf("覚えを使う書き込みと読み直す書き込みが違う:\n%s\n%s", runs[0].out[i], runs[1].out[i])
		}
	}
	if !reflect.DeepEqual(trees[0], trees[1]) {
		for k := range trees[0] {
			if trees[0][k] != trees[1][k] {
				t.Errorf("書き出した %s が違う", k)
			}
		}
		t.Fatal("書き出した記録の木が違う")
	}
	if !strings.Contains(trees[0][treePath(t, trees[0], runs[0].ids["big"])], "大きい Plan に足す") {
		t.Fatal("大きい Plan の判断ログが書き出しに無い")
	}
}

func treePath(t *testing.T, tree map[string]string, id string) string {
	t.Helper()
	for k := range tree {
		if strings.Contains(k, "/"+id+"-") {
			return k
		}
	}
	t.Fatalf("%s が書き出しに無い", id)
	return ""
}
