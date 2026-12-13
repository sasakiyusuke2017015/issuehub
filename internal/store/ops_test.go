package store

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"issuehub/core"
)

// decidePlan は論点 1 を持つ Plan (logSection に判断ログの節を入れる。空なら節なし)。回収は同じまとまりの起票 {{new:i}}。
func decidePlan(logSection string) string {
	return "# Plan: 論点のある Plan\n\n| 項目 | 値 |\n|---|---|\n| ステータス |  |\n| 優先度 |  |\n| 作成日時 | 2026-12-10 10:00 JST |\n\n" +
		"## 系譜\n\n| 関係 | 相手 | 備考 |\n|---|---|---|\n| 回収 | {{new:i}} | |\n\n" +
		"## 論点\n\n| ID | 問い | 選択肢 | 決定 | 理由 |\n|---|---|---|---|---|\n| 論点 1 | どちらにするか | a. 甲 b. 乙 |  |  |\n\n" +
		logSection +
		"## 進捗\n\n| 種類 | ID | 内容 | 状態 | 参照 |\n|---|---|---|---|---|\n| 計画 | 計画 | 計画レビュー | 承認 | — |\n| PR | PR 1 | 試しの実装 | 未着手 | — |\n| 検証 | 検証 1 | 試しの検証 | 未 | verify・2099-12-31 |\n\n" +
		"## 検証\n\n### 検証 1\n\n- [ ] 開く → 出る\n- [ ] 保存する → 保存した\n- [ ] 開き直す → 残っている\n"
}

// 判断ログの表が無い Plan でも、論点の決定と判断ログの操作は表を足して通る。予行と保存は同じ本文になり、もう 1 回の操作は同じ表に足す。
// 取り込んだ BOM で始まる Plan・CRLF の Plan も同じ。
func TestDecideAddsDecisionLog(t *testing.T) {
	s := newStore(t)
	if err := s.CreateProject(ctx, ProjectSpec{ID: "d"}); err != nil {
		t.Fatal(err)
	}
	who, _ := writerOf(t, s, "d")
	plans := map[string]string{}
	for name, section := range map[string]string{
		"節なし": "",
		"節だけ": "## 判断ログ\n\nまだ無い\n\n",
		"表あり": "## 判断ログ\n\n| 日付 | 判断 | 理由 |\n|---|---|---|\n\n",
	} {
		res, err := s.Submit(ctx, "d", meta(who), ChangesetInput{Changes: []Change{
			{Op: "create", Kind: "issue", Key: "i", Slug: "i", Body: str(newIssue)},
			{Op: "create", Kind: "plan", Key: "p", Slug: "p", Body: str(decidePlan(section))},
		}})
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		plans[name] = res.Created["p"]
	}
	// 取り込んだ記録 (BOM で始まる Plan と CRLF の Plan。書く口は BOM の本文を断るので取り込みで入れる)
	flow := core.Record{ID: "F-0001", Name: "F-0001-i", Kind: core.KindFlow, Text: core.NewFlowText("F-0001", "i", "", "2026-12-10 10:00 JST", "I-0001")}
	issue := core.Record{ID: "I-0001", Name: "I-0001-i", Kind: core.KindIssue, Text: core.NewIssueText("I-0001", "i", "", "2026-12-10 10:00 JST", "")}
	imported := func(id, text string) core.Record {
		text = strings.Replace(text, "{{new:i}}", "I-0001", 1)
		return core.Record{ID: id, Name: id + "-p", Kind: core.KindPlan, Text: text}
	}
	recs := []core.Record{flow, issue,
		imported("P-0001", "\xef\xbb\xbf"+decidePlan("")),
		imported("P-0002", strings.ReplaceAll(decidePlan(""), "\n", "\r\n"))}
	// 取り込みは sync 済みの記録を受けるので、回収をフローへ写し、生成物を書き出してから渡す
	apply := func(texts map[string]string) {
		for i := range recs {
			if t, ok := texts[recs[i].ID]; ok {
				recs[i].Text = t
			}
		}
	}
	assigned, err := core.AssignFlows(recs, nil, func(string) (string, string, error) { return "", "", fmt.Errorf("作らない") }, "2026-12-10 10:00 JST")
	if err != nil || len(assigned.Refusals) > 0 {
		t.Fatal(err, assigned.Refusals)
	}
	apply(assigned.Writes)
	built, err := core.Build(core.Input{OutputsName: "outputs", Records: recs})
	if err != nil {
		t.Fatal(err)
	}
	synced := map[string]string{}
	for _, w := range built.Writes {
		synced[w.ID] = w.Text
	}
	apply(synced)
	in := core.Input{OutputsName: "outputs", Records: recs}
	if _, err := s.Import(ctx, ProjectSpec{ID: "imp"}, in, strings.Repeat("1", 40)); err != nil {
		t.Fatalf("%v %v", err, storeError(t, err).Details)
	}
	iwho, _ := writerOf(t, s, "imp")
	type target struct{ project, id string }
	targets := map[string]target{"BOM": {"imp", "P-0001"}, "CRLF": {"imp", "P-0002"}}
	for name, id := range plans {
		targets[name] = target{"d", id}
	}
	for name, tg := range targets {
		w := who
		if tg.project == "imp" {
			w = iwho
		}
		for _, c := range []struct {
			op string
			in OpInput
		}{
			{"decide", OpInput{Issue: "論点 1", Choice: "a", Reason: "確認用"}},
			{"log-decision", OpInput{Decision: "決めた", Reason: "確認用"}},
		} {
			op, in := c.op, c.in
			before := body(t, s, tg.project, tg.id)
			dm := meta(w)
			dm.DryRun = true
			dry, err := s.Op(ctx, tg.project, tg.id, op, dm, in)
			if err != nil {
				t.Fatalf("%s の %s の予行: %v", name, op, err)
			}
			res, err := s.Op(ctx, tg.project, tg.id, op, meta(w), in)
			if err != nil {
				t.Fatalf("%s の %s: %v", name, op, err)
			}
			if strings.Join(dry.Records, ",") != strings.Join(res.Records, ",") || !dry.DryRun {
				t.Fatalf("%s の %s: 予行 %+v / 保存 %+v", name, op, dry, res)
			}
			after := body(t, s, tg.project, tg.id)
			if after == before || strings.Count(after, "## 判断ログ") != 1 || !strings.Contains(after, "| 確認用 |") {
				t.Fatalf("%s の %s:\n%s", name, op, after)
			}
			// 操作の口は保存済みの本文の先頭の BOM を外して組み立て、BOM なしで保存する
			if name == "BOM" && !strings.HasPrefix(after, "# Plan: 論点のある Plan\n") {
				t.Fatalf("BOM の Plan の頭: %q", after[:12])
			}
			if name == "CRLF" && strings.Count(after, "\n") != strings.Count(after, "\r\n") {
				t.Fatalf("CRLF の Plan に LF だけの行ができた: %q", after)
			}
		}
		// 2 回の操作は同じ表の 2 行
		after := body(t, s, tg.project, tg.id)
		if !strings.Contains(strings.ReplaceAll(after, "\r\n", "\n"), "| 論点 1: a | 確認用 |\n| "+today()+" | 決めた | 確認用 |\n") {
			t.Fatalf("%s: 同じ表に足していない:\n%s", name, after)
		}
		consistent(t, s, tg.project)
	}
}

// 判断ログが GFM の表として描かれない形 (3 列の見出しと列の数の違う区切り行・区切り行なし・引用の段落の続き・表の最後の行で閉じるコメントの中) と、
// 足す所が HTML のコメントの中になる形では、
// 論点の決定と判断ログの操作は予行も保存も 422 で、本文を変えない。
func TestDecideRefusesUnreadableLog(t *testing.T) {
	s := newStore(t)
	if err := s.CreateProject(ctx, ProjectSpec{ID: "d"}); err != nil {
		t.Fatal(err)
	}
	who, _ := writerOf(t, s, "d")
	for name, section := range map[string]string{
		"区切りの列が違う":       "## 判断ログ\n\n| 日付 | 判断 | 理由 |\n|---|---|\n\n",
		"区切りなし":          "## 判断ログ\n\n| 日付 | 判断 | 理由 |\n| 2026-12-01 | 作った | 試し |\n\n",
		"コメントの中の見出し":     "<!--\n## 判断ログ\n-->\n\n",
		"引用の続きの表":        "## 判断ログ\n\n> メモ\n| 日付 | 判断 | 理由 |\n|---|---|---|\n| 2026-12-01 | 作った | 試し |\n\n",
		"表の最後の行で閉じるコメント": "## 判断ログ\n\n<!--\n\n| 日付 | 判断 | 理由 |\n|---|---|---|\n| 2026-12-01 | 作った | 試し | -->\n\n",
		"タグの行の次のコメント":    "## 判断ログ\n\n<span>メモ</span>\n<!--\n\n| 日付 | 判断 | 理由 |\n|---|---|---|\n| 2026-12-01 | 作った | 試し |\n\n",
	} {
		res, err := s.Submit(ctx, "d", meta(who), ChangesetInput{Changes: []Change{
			{Op: "create", Kind: "issue", Key: "i", Slug: "i", Body: str(newIssue)},
			{Op: "create", Kind: "plan", Key: "p", Slug: "p", Body: str(decidePlan(section))},
		}})
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		id := res.Created["p"]
		for _, c := range []struct {
			op string
			in OpInput
		}{
			{"decide", OpInput{Issue: "論点 1", Choice: "a", Reason: "確認用"}},
			{"log-decision", OpInput{Decision: "決めた", Reason: "確認用"}},
		} {
			before, beforeVersion := body(t, s, "d", id), version(t, s, "d")
			for _, dry := range []bool{true, false} {
				m := meta(who)
				m.DryRun = dry
				if _, err := s.Op(ctx, "d", id, c.op, m, c.in); storeError(t, err).Status != 422 {
					t.Errorf("%s の %s (予行 %v): %v", name, c.op, dry, err)
				}
			}
			if after := body(t, s, "d", id); after != before {
				t.Errorf("%s の %s: 本文が変わった:\n%s", name, c.op, after)
			}
			if v := version(t, s, "d"); v != beforeVersion {
				t.Errorf("%s の %s: プロジェクトの版が変わった: %d → %d", name, c.op, beforeVersion, v)
			}
		}
	}
}

// changedLines は before と after で違う行 (行数が同じときだけ比べる)。
func changedLines(t *testing.T, before, after string) []string {
	t.Helper()
	b, a := strings.Split(before, "\n"), strings.Split(after, "\n")
	if len(b) != len(a) {
		t.Fatalf("行数が変わった: %d → %d\n%s", len(b), len(a), after)
	}
	out := []string{}
	for i := range b {
		if b[i] != a[i] {
			out = append(out, a[i])
		}
	}
	return out
}

func TestOpsChangeOnlyTheLine(t *testing.T) {
	s := newStore(t)
	importSample(t, s)
	who, _ := writerOf(t, s, "sample")
	for _, c := range []struct {
		id, op string
		in     OpInput
		want   []string
	}{
		{"P-0001", "row", OpInput{Row: "PR 1", State: "実装中", Ref: str("#12")}, []string{"| ステータス | 🟡 実装中 |", "| PR | PR 1 | 試しの実装 | 実装中 | #12 |"}},
		{"P-0001", "due", OpInput{Row: "検証 1", Due: "2027-01-15"}, []string{"| 検証 | 検証 1 | 手元で確かめる | 未 | sasaki・2027-01-15 |"}},
		{"P-0001", "priority", OpInput{Priority: str("P1")}, []string{"| 優先度 | P1 |"}},
		{"V", "due", OpInput{Row: "V-001", Due: "2027-02-01"}, []string{"| V-001 | 共有の検証 | sasaki | 2027-02-01 | 未 |  |"}},
		{"I-0001", "priority", OpInput{Priority: str("P0")}, []string{"| 優先度 | P0 |"}},
	} {
		before := body(t, s, "sample", c.id)
		if _, err := s.Op(ctx, "sample", c.id, c.op, meta(who), c.in); err != nil {
			t.Fatalf("%s %s: %v", c.id, c.op, err)
		}
		got := changedLines(t, before, body(t, s, "sample", c.id))
		// 変わるのは指定の行と、それから導く生成物 (ステータス) だけ。指定の行は sync と同じ形で書き直す
		if strings.Join(got, "\n") != strings.Join(c.want, "\n") {
			t.Errorf("%s %s: 変わった行\n%s", c.id, c.op, strings.Join(got, "\n"))
		}
	}
	consistent(t, s, "sample")
}

func TestOpStepsAndSkip(t *testing.T) {
	s := newStore(t)
	importSample(t, s)
	who, _ := writerOf(t, s, "sample")
	before := body(t, s, "sample", "P-0001")
	if _, err := s.Op(ctx, "sample", "P-0001", "step", meta(who), OpInput{Row: "検証 1", No: 2, Mark: "ng", Note: "409 が出る"}); err != nil {
		t.Fatal(err)
	}
	got := changedLines(t, before, body(t, s, "sample", "P-0001"))
	if len(got) != 1 || !strings.HasPrefix(got[0], "- [!] 保存する → 保存した行が済みになる — ") || !strings.HasSuffix(got[0], " test/w · 409 が出る") {
		t.Fatalf("step: %q", got)
	}
	// 理由の無い skip は 422 で、何も変えない
	v := version(t, s, "sample")
	if _, err := s.Op(ctx, "sample", "P-0001", "skip", meta(who), OpInput{Row: "検証 1"}); storeError(t, err).Status != 422 {
		t.Fatalf("理由の無い skip: %v", err)
	}
	if version(t, s, "sample") != v {
		t.Fatal("版が増えた")
	}
	// 済みの検証に不具合の手順が残る保存は検査で 422 (手順の記録の形を壊す保存)
	if _, err := s.Op(ctx, "sample", "P-0001", "row", meta(who), OpInput{Row: "検証 1", State: "済み", Ref: str("2026-12-08 sasaki")}); storeError(t, err).Code != "check_failed" {
		t.Fatalf("不具合の残る済み: %v", err)
	}
	before = body(t, s, "sample", "P-0001")
	if _, err := s.Op(ctx, "sample", "P-0001", "skip", meta(who), OpInput{Row: "検証 1", Reason: "手元で見られない"}); err != nil {
		t.Fatal(err)
	}
	if got := changedLines(t, before, body(t, s, "sample", "P-0001")); strings.Join(got, "\n") != "| 検証 | 検証 1 | 手元で確かめる | スキップ | 手元で見られない |" {
		t.Fatalf("skip: %q", got)
	}
	consistent(t, s, "sample")
}

func TestOpErrors(t *testing.T) {
	s := newStore(t)
	importSample(t, s)
	who, _ := writerOf(t, s, "sample")
	for _, c := range []struct {
		id, op string
		in     OpInput
		status int
	}{
		{"P-0001", "row", OpInput{Row: "PR 1", State: "やりかけ"}, 422},
		{"P-0001", "row", OpInput{Row: "PR 9", State: "実装中"}, 404},
		{"P-0001", "step", OpInput{Row: "検証 1", No: 9, Mark: "ok"}, 404},
		{"P-0001", "step", OpInput{Row: "検証 1", No: 2, Mark: "ng"}, 422},
		{"P-0001", "step", OpInput{Row: "検証 1", No: 2, Mark: "ok", Note: "見た\rOK"}, 422},
		{"P-0001", "step", OpInput{Row: "検証 1", No: 2, Mark: "ng", Note: "出 ない"}, 422},
		{"P-0001", "step", OpInput{Row: "検証 1", No: 2, Mark: "ng", Note: "出 ない"}, 422},
		{"P-0001", "decide", OpInput{Issue: "論点 1", Choice: "a", Reason: "r"}, 404},
		{"P-0001", "priority", OpInput{Priority: str("P9")}, 422},
		{"P-0001", "wontdo", OpInput{Reason: "r"}, 422},
		{"I-0001", "wontdo", OpInput{}, 422},
		{"P-0009", "row", OpInput{Row: "PR 1", State: "実装中"}, 404},
		{"P-0001", "nothing", OpInput{}, 404},
	} {
		_, err := s.Op(ctx, "sample", c.id, c.op, meta(who), c.in)
		if e := storeError(t, err); e.Status != c.status {
			t.Errorf("%s %s %+v: %v", c.id, c.op, c.in, err)
		}
	}
	if v := version(t, s, "sample"); v != 1 {
		t.Fatalf("版が増えた: %d", v)
	}
}

func TestOpBase(t *testing.T) {
	s := newStore(t)
	importSample(t, s)
	who, _ := writerOf(t, s, "sample")
	p, _ := s.GetProject(ctx, "sample")
	base := p.Version
	if _, err := s.Op(ctx, "sample", "P-0001", "priority", meta(who), OpInput{Priority: str("P1")}); err != nil {
		t.Fatal(err)
	}
	// base の後に対象が変わっていれば 409、変わっていない別の記録は通る
	if _, err := s.Op(ctx, "sample", "P-0001", "priority", meta(who), OpInput{Base: &base, BaseGeneration: p.Generation, Priority: str("P0")}); storeError(t, err).Status != 409 {
		t.Fatalf("変わった後の base: %v", err)
	}
	if _, err := s.Op(ctx, "sample", "I-0001", "priority", meta(who), OpInput{Base: &base, BaseGeneration: p.Generation, Priority: str("P0")}); err != nil {
		t.Fatalf("変わっていない記録: %v", err)
	}
}

func TestOpWithdrawAndWontdo(t *testing.T) {
	s := newStore(t)
	importSample(t, s)
	who, _ := writerOf(t, s, "sample")
	if _, err := s.Op(ctx, "sample", "P-0001", "withdraw", meta(who), OpInput{}); err != nil {
		t.Fatal(err)
	}
	if b := body(t, s, "sample", "P-0001"); !strings.Contains(b, "| ステータス | ❌ 撤回 |") {
		t.Fatalf("撤回:\n%s", b)
	}
	if _, err := s.Op(ctx, "sample", "P-0001", "withdraw", meta(who), OpInput{Undo: true}); err != nil {
		t.Fatal(err)
	}
	if b := body(t, s, "sample", "P-0001"); !strings.Contains(b, "| ステータス | ⚪ 実装待ち |") {
		t.Fatalf("撤回の取り消し:\n%s", b)
	}
	before := body(t, s, "sample", "P-0001")
	if _, err := s.Op(ctx, "sample", "P-0001", "log-decision", meta(who), OpInput{Decision: "試しを続ける", Reason: "まだ要る"}); err != nil {
		t.Fatal(err)
	}
	if after := body(t, s, "sample", "P-0001"); after != strings.Replace(before, "| 2026-12-01 | 作った | 試し |\n", "| 2026-12-01 | 作った | 試し |\n| "+today()+" | 試しを続ける | まだ要る |\n", 1) {
		t.Fatalf("判断ログ:\n%s", after)
	}
	if _, err := s.Op(ctx, "sample", "I-0002", "wontdo", meta(who), OpInput{Undo: true}); err != nil {
		t.Fatalf("やらない の取り消し: %v", err)
	}
	undone := body(t, s, "sample", "I-0002")
	if _, err := s.Op(ctx, "sample", "I-0002", "wontdo", meta(who), OpInput{Reason: "要らない"}); err != nil {
		t.Fatal(err)
	}
	if b := body(t, s, "sample", "I-0002"); !strings.Contains(b, "| 状態 | やらない |") || !strings.HasSuffix(strings.TrimRight(b, "\n"), "やらない理由: 要らない") {
		t.Fatalf("やらない:\n%s", b)
	}
	// 取り消しは、やらない にした操作が足した理由の行を外す (繰り返しても理由が積み重ならない)
	for _, reason := range []string{"", "別の理由"} {
		if reason != "" {
			if _, err := s.Op(ctx, "sample", "I-0002", "wontdo", meta(who), OpInput{Reason: reason}); err != nil {
				t.Fatal(err)
			}
		}
		if _, err := s.Op(ctx, "sample", "I-0002", "wontdo", meta(who), OpInput{Undo: true}); err != nil {
			t.Fatal(err)
		}
		if b := body(t, s, "sample", "I-0002"); b != undone {
			t.Fatalf("やらない の取り消しの後の本文が、やらない にする前と違う:\n%s\n--- want\n%s", b, undone)
		}
	}
	consistent(t, s, "sample")
}

// 改行が混ざった本文に操作を当てても、触らない行の改行を変えない。
func TestOpsKeepMixedLineEndings(t *testing.T) {
	s := newStore(t)
	in, _, sha := sample(t)
	// 生成物を取り除く物の無い記録 (検証台帳) は、取り込んだ改行のまま持つ。前半を CRLF・後半を LF にする
	for i, r := range in.Records {
		if r.Kind == core.KindLedger {
			at := strings.Index(r.Text, "## 手順")
			in.Records[i].Text = strings.ReplaceAll(r.Text[:at], "\n", "\r\n") + r.Text[at:]
		}
	}
	if _, err := s.Import(ctx, ProjectSpec{ID: "sample"}, in, sha); err != nil {
		t.Fatal(err)
	}
	who, _ := writerOf(t, s, "sample")
	stored := func() string {
		t.Helper()
		var b string
		if err := s.Pool.QueryRow(ctx, `SELECT v.body FROM record_revisions v JOIN records r ON r.project = v.project AND r.id = v.record_id
			AND r.current_revision = v.revision WHERE r.project = 'sample' AND r.id = 'V'`).Scan(&b); err != nil {
			t.Fatal(err)
		}
		return b
	}
	before := stored()
	if !strings.Contains(before, "\r\n") || !strings.Contains(before, "### V-001\n") {
		t.Fatalf("混ざった改行で取り込めていない: %q", before)
	}
	if _, err := s.Op(ctx, "sample", "V", "due", meta(who), OpInput{Row: "V-001", Due: "2027-02-01"}); err != nil {
		t.Fatal(err)
	}
	want := strings.Replace(before, "| sasaki | 2026-12-31 | 未 | |\r\n", "| sasaki | 2027-02-01 | 未 |  |\r\n", 1)
	if got := stored(); got != want {
		t.Fatalf("due が触らない行の改行を変えた:\n%q\n--- want\n%q", got, want)
	}
	if _, err := s.Op(ctx, "sample", "V", "step", meta(who), OpInput{Row: "V-001", No: 1, Mark: "ok"}); err != nil {
		t.Fatal(err)
	}
	if got := stored(); !strings.Contains(got, "\r\n| V-001 |") || strings.Count(got, "\r\n") != strings.Count(want, "\r\n") {
		t.Fatalf("step が触らない行の改行を変えた:\n%q", got)
	}
}

// repoLine はこのリポジトリの記録から、want を含む 1 行を返す (取り込んだ記録の地の文の形を試験に使う)。
func repoLine(t *testing.T, path, want string) string {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("..", "..", path))
	if err != nil {
		t.Fatal(err)
	}
	for _, l := range strings.Split(string(raw), "\n") {
		if strings.Contains(l, want) {
			return strings.TrimSuffix(l, "\r")
		}
	}
	t.Fatalf("%s に %q を含む行が無い", path, want)
	return ""
}

// 取り込んだ記録の地の文 (コードの外) にある {{id}}・{{new:<key>}} は、操作の口・全文の更新で置き換えず、
// 解決できない語にも数えない。全文の更新は新しく足した語も置き換えず、送った文字のまま保存する。メモの本文は置き換えない。
func TestPlaceholdersInProseAreKept(t *testing.T) {
	s := newStore(t)
	in, _, sha := sample(t)
	// このリポジトリの P-0001 の判断ログ (地の文の {{id}}) と R-0009 (地の文の {{new:<key>}}) の行を、取り込む記録の地の文に入れる
	planProse := "作るときは H1 に {{id}} と書き、同じ変更では {{new:k}} で指す。\n\n" +
		repoLine(t, "outputs/plans/P-0001-extract-issueflow.md", "images の {{id}} は") + "\n"
	issueProse := "\n" + repoLine(t, "outputs/reviews/R-0009-extract-issueflow-review.md", "{{new:<key>}}") + "\n\n地の文の {{id}} と {{new:k}}。\n"
	for i, r := range in.Records {
		switch r.ID {
		case "P-0001":
			in.Records[i].Text = strings.Replace(r.Text, "試しの Plan。\n", "試しの Plan。\n\n"+planProse, 1)
		case "I-0001":
			in.Records[i].Text = r.Text + issueProse
		}
	}
	if _, err := s.Import(ctx, ProjectSpec{ID: "sample"}, in, sha); err != nil {
		t.Fatal(err)
	}
	who, _ := writerOf(t, s, "sample")
	keeps := func(id, prose, what string) string {
		t.Helper()
		b := body(t, s, "sample", id)
		if !strings.Contains(b, prose) {
			t.Fatalf("%s: %s の地の文が変わった:\n%s", what, id, b)
		}
		return b
	}
	before := keeps("P-0001", planProse, "取り込み")
	if _, err := s.Op(ctx, "sample", "P-0001", "priority", meta(who), OpInput{Priority: str("P1")}); err != nil {
		t.Fatal(err)
	}
	if got := changedLines(t, before, keeps("P-0001", planProse, "priority")); strings.Join(got, "\n") != "| 優先度 | P1 |" {
		t.Fatalf("priority が変えた行: %q", got)
	}
	for _, c := range []struct {
		op string
		in OpInput
	}{
		{"row", OpInput{Row: "PR 1", State: "実装中"}},
		{"step", OpInput{Row: "検証 1", No: 2, Mark: "ng", Note: "保存できない"}},
		{"due", OpInput{Row: "検証 1", Due: "2027-01-31"}},
		{"log-decision", OpInput{Decision: "続ける", Reason: "要る"}},
		{"withdraw", OpInput{}},
		{"withdraw", OpInput{Undo: true}},
		{"ng-issue", OpInput{Row: "検証 1", No: 2, Title: str("保存できない")}},
	} {
		if _, err := s.Op(ctx, "sample", "P-0001", c.op, meta(who), c.in); err != nil {
			t.Fatalf("%s: %v", c.op, err)
		}
		keeps("P-0001", planProse, c.op)
	}
	if b := body(t, s, "sample", "P-0001"); !strings.Contains(b, " · 保存できない 起票 I-0003") {
		t.Fatalf("ng-issue の印:\n%s", b)
	}
	for _, c := range []struct {
		op string
		in OpInput
	}{
		{"priority", OpInput{Priority: str("P1")}},
		{"issue-update", OpInput{Title: str("試しの課題 (直した)")}},
	} {
		if _, err := s.Op(ctx, "sample", "I-0001", c.op, meta(who), c.in); err != nil {
			t.Fatalf("I-0001 の %s: %v", c.op, err)
		}
		keeps("I-0001", issueProse, c.op)
	}
	// 全文の更新: 今の本文をそのまま送り直すと 1 バイトも変わらない
	update := func(text string) (WriteResult, error) {
		doc, err := s.GetRecord(ctx, "sample", "P-0001", 0)
		if err != nil {
			t.Fatal(err)
		}
		return s.Submit(ctx, "sample", meta(who), ChangesetInput{Base: &doc.Version, BaseGeneration: doc.Generation, Message: "全文",
			Changes: []Change{{Op: "update", ID: "P-0001", Body: &text}}})
	}
	current := body(t, s, "sample", "P-0001")
	if _, err := update(current); err != nil {
		t.Fatal(err)
	}
	if b := body(t, s, "sample", "P-0001"); b != current {
		t.Fatalf("同じ本文の送り直しで変わった:\n%s\n--- want\n%s", b, current)
	}
	// 更新は置き換えない: 足した {{id}} も解決できない {{new:…}} も、送った文字のまま保存する
	for _, added := range []string{
		strings.Replace(current, "試しの Plan。\n", "試しの Plan。\n\n足した行の {{id}}。\n", 1),
		strings.Replace(current, "試しの Plan。\n", "試しの Plan。\n\n足した行の {{new:zz}}。\n", 1),
	} {
		if _, err := update(added); err != nil {
			t.Fatal(err)
		}
		if b := keeps("P-0001", planProse, "全文の更新"); b != added {
			t.Fatalf("更新の本文が変わった:\n%s", b)
		}
	}
	// メモの本文は置き換えない
	note := "# API のメモ\n\n同じ変更の中で作る記録は {{new:<key>}} で指し、作る記録の H1 は {{id}} と書く。\n"
	res, err := s.CreateNote(ctx, "sample", meta(who), NoteInput{Body: note})
	if err != nil {
		t.Fatal(err)
	}
	if b := body(t, s, "sample", res.Created["note"]); b != note {
		t.Fatalf("メモの本文が変わった:\n%s", b)
	}
	consistent(t, s, "sample")
}

// やらない の取り消しは、本文のコードフェンスの中の同じ形の行 (記入例) を外さず、ほかを 1 バイトも変えない。
func TestWontdoUndoKeepsFencedExample(t *testing.T) {
	s := newStore(t)
	importSample(t, s)
	who, _ := writerOf(t, s, "sample")
	example := "記入の例:\n\n```\n" + wontdoReason + "記入例\n```\n\n\n"
	if _, err := s.Op(ctx, "sample", "I-0002", "issue-update", meta(who), OpInput{Body: str(example)}); err != nil {
		t.Fatal(err)
	}
	// 取り込んだ起票にコード例だけがある: 状態の値のほかは変えない
	before := body(t, s, "sample", "I-0002")
	if _, err := s.Op(ctx, "sample", "I-0002", "wontdo", meta(who), OpInput{Undo: true}); err != nil {
		t.Fatal(err)
	}
	undone := body(t, s, "sample", "I-0002")
	tail := func(b string) string { return b[strings.Index(b, "記入の例:"):] }
	if !strings.Contains(before, "記入の例:") || !strings.Contains(undone, "記入の例:") || tail(undone) != tail(before) {
		t.Fatalf("コード例だけの起票の取り消しで本文が変わった:\n%q\n--- before\n%q", undone, before)
	}
	// 正規の理由の後ろにコード例がある・理由が末尾にある、のどちらも、取り消すと やらない にする前に戻る
	if _, err := s.Op(ctx, "sample", "I-0002", "wontdo", meta(who), OpInput{Reason: "本当"}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Op(ctx, "sample", "I-0002", "wontdo", meta(who), OpInput{Undo: true}); err != nil {
		t.Fatal(err)
	}
	if b := body(t, s, "sample", "I-0002"); b != undone {
		t.Fatalf("取り消しの後の本文が、やらない にする前と違う:\n%q\n--- want\n%q", b, undone)
	}
	consistent(t, s, "sample")
}

// 起票済みの ng-issue は、既にある起票の ID と、同じロックの下で読んだ世代と版を返す (通常と dryRun)。
// 応答を組むまでに drop と作り直しが入っても、世代をまたぐ組を返さない。
func TestNgIssueReuseAnswersFromItsLock(t *testing.T) {
	for _, dry := range []bool{false, true} {
		t.Run(fmt.Sprintf("dryRun=%v", dry), func(t *testing.T) {
			s := newStore(t)
			in, _ := importSample(t, s)
			who, _ := writerOf(t, s, "sample")
			if _, err := s.Op(ctx, "sample", "P-0001", "step", meta(who), OpInput{Row: "検証 1", No: 2, Mark: "ng", Note: "保存できない"}); err != nil {
				t.Fatal(err)
			}
			first, err := s.Op(ctx, "sample", "P-0001", "ng-issue", meta(who), OpInput{Row: "検証 1", No: 2, Title: str("保存できない")})
			if err != nil {
				t.Fatal(err)
			}
			before, err := s.GetProject(ctx, "sample")
			if err != nil {
				t.Fatal(err)
			}
			afterWriteTx = func(string) {
				afterWriteTx = nil
				if err := s.DropProject(ctx, "sample", "sample"); err != nil {
					t.Error(err)
					return
				}
				_, _, sha := sample(t)
				if _, err := s.Import(ctx, ProjectSpec{ID: "sample"}, in, sha); err != nil {
					t.Error(err)
				}
			}
			defer func() { afterWriteTx = nil }()
			m := meta(who)
			m.DryRun = dry
			again, err := s.Op(ctx, "sample", "P-0001", "ng-issue", m, OpInput{Row: "検証 1", No: 2, Title: str("保存できない")})
			if err != nil {
				t.Fatal(err)
			}
			if again.Created["issue"] != first.Created["issue"] || again.Generation != before.Generation || again.Version != before.Version || again.DryRun != dry {
				t.Fatalf("再送の応答 %+v, want 起票 %s・世代 %s・版 %d", again, first.Created["issue"], before.Generation, before.Version)
			}
			if now, err := s.GetProject(ctx, "sample"); err != nil || now.Generation == before.Generation {
				t.Fatalf("作り直しが入っていない: %+v %v", now, err)
			}
		})
	}
}

func TestNgIssueTwiceMakesOne(t *testing.T) {
	s := newStore(t)
	importSample(t, s)
	who, _ := writerOf(t, s, "sample")
	if _, err := s.Op(ctx, "sample", "P-0001", "step", meta(who), OpInput{Row: "検証 1", No: 2, Mark: "ng", Note: "I-0002 と同じに見える"}); err != nil {
		t.Fatal(err)
	}
	// 備考の中のほかの ID (I-0002) は見ずに作る
	first, err := s.Op(ctx, "sample", "P-0001", "ng-issue", meta(who), OpInput{Row: "検証 1", No: 2, Title: str("保存できない")})
	if err != nil {
		t.Fatal(err)
	}
	id := first.Created["issue"]
	if id != "I-0003" || !strings.Contains(strings.Join(first.Records, ","), "F-0003") {
		t.Fatalf("初回: %+v", first)
	}
	if b := body(t, s, "sample", "P-0001"); !strings.Contains(b, " · I-0002 と同じに見える 起票 I-0003") {
		t.Fatalf("手順の印:\n%s", b)
	}
	issue := body(t, s, "sample", id)
	if !strings.Contains(issue, "# I-0003: 保存できない") || !strings.Contains(issue, "| 派生元 | P-0001 |") {
		t.Fatalf("起票:\n%s", issue)
	}
	v := version(t, s, "sample")
	again, err := s.Op(ctx, "sample", "P-0001", "ng-issue", meta(who), OpInput{Row: "検証 1", No: 2, Title: str("保存できない")})
	if err != nil || again.Created["issue"] != id || version(t, s, "sample") != v {
		t.Fatalf("2 回目: %+v %v", again, err)
	}
	consistent(t, s, "sample")
}

// 操作の対象が base の後に変わっていれば、今の手順や値を解釈する前に 409 (base_conflict)。
// 古い base の ng-issue は、別の版で起票済みになった手順でも既にある起票を返さず、印の外れた手順でも 422 にしない。
func TestOpStaleBaseConflictsBeforeReadingCurrentValues(t *testing.T) {
	s := newStore(t)
	importSample(t, s)
	who, _ := writerOf(t, s, "sample")
	if _, err := s.Op(ctx, "sample", "P-0001", "step", meta(who), OpInput{Row: "検証 1", No: 2, Mark: "ng", Note: "落ちる"}); err != nil {
		t.Fatal(err)
	}
	p, _ := s.GetProject(ctx, "sample")
	stale := p.Version
	stamp := func(in OpInput) OpInput {
		in.Base, in.BaseGeneration = &stale, p.Generation
		return in
	}
	conflict := func(name string, id, op string, in OpInput) {
		t.Helper()
		v := version(t, s, "sample")
		_, err := s.Op(ctx, "sample", id, op, meta(who), stamp(in))
		if e := storeError(t, err); e.Code != "base_conflict" {
			t.Fatalf("%s: %v", name, err)
		}
		if version(t, s, "sample") != v {
			t.Fatalf("%s: 版が変わった", name)
		}
	}
	// 別の版で不具合の印が外れた手順
	if _, err := s.Op(ctx, "sample", "P-0001", "step", meta(who), OpInput{Row: "検証 1", No: 2, Mark: "open"}); err != nil {
		t.Fatal(err)
	}
	conflict("印の外れた手順", "P-0001", "ng-issue", OpInput{Row: "検証 1", No: 2, Title: str("落ちる")})
	// 別の版で起票済みになった手順
	if _, err := s.Op(ctx, "sample", "P-0001", "step", meta(who), OpInput{Row: "検証 1", No: 2, Mark: "ng", Note: "落ちる"}); err != nil {
		t.Fatal(err)
	}
	p, _ = s.GetProject(ctx, "sample")
	stale = p.Version
	if _, err := s.Op(ctx, "sample", "P-0001", "ng-issue", meta(who), OpInput{Row: "検証 1", No: 2, Title: str("落ちる")}); err != nil {
		t.Fatal(err)
	}
	conflict("起票済みの手順", "P-0001", "ng-issue", OpInput{Row: "検証 1", No: 2, Title: str("落ちる")})
	// ほかの操作も同じ: 別の版で やらない を戻した起票 (I-0002) への、古い base の戻し
	p, _ = s.GetProject(ctx, "sample")
	stale = p.Version
	if _, err := s.Op(ctx, "sample", "I-0002", "wontdo", meta(who), OpInput{Undo: true}); err != nil {
		t.Fatal(err)
	}
	conflict("戻した やらない", "I-0002", "wontdo", OpInput{Undo: true})
}

// ng-issue の本文と images は、作る起票の画像として同じ検査を通る。断られたら起票・フロー・手順の印・版は変わらない
// (通常の保存と dryRun で同じ)。
func TestNgIssueImages(t *testing.T) {
	s := newStore(t)
	importSample(t, s)
	who, _ := writerOf(t, s, "sample")
	if _, err := s.Op(ctx, "sample", "P-0001", "step", meta(who), OpInput{Row: "検証 1", No: 2, Mark: "ng", Note: "落ちる"}); err != nil {
		t.Fatal(err)
	}
	v := version(t, s, "sample")
	plan := body(t, s, "sample", "P-0001")
	withRef := str("画面が白くなる。\n\n![画面](../shots/{{id}}/image-1.png)\n")
	for _, dry := range []bool{false, true} {
		m := meta(who)
		m.DryRun = dry
		for _, c := range []struct {
			name   string
			body   *string
			images map[string]string
			code   string
		}{
			{"対応だけ", nil, map[string]string{"{{id}}/image-1.png": "k1"}, "image_missing"},
			{"本文と対応", withRef, map[string]string{"{{id}}/image-1.png": "k1"}, "image_missing"},
			{"{{new:issue}} の対応", withRef, map[string]string{"{{new:issue}}/image-1.png": "k1"}, "image_missing"},
			{"対応の無い本文の参照", withRef, nil, "invalid_image_ref"},
			{"名前の形", nil, map[string]string{"{{id}}/CON.png": "k1"}, "invalid_image_ref"},
			{"別の記録の置き場", nil, map[string]string{"I-0001/image-1.png": "k1"}, "invalid_image_ref"},
		} {
			_, err := s.Op(ctx, "sample", "P-0001", "ng-issue", m, OpInput{Row: "検証 1", No: 2, Title: str("白くなる"), Body: c.body, Images: c.images})
			if e := storeError(t, err); e.Status != 422 || e.Code != c.code {
				t.Errorf("dryRun %v: %s: %v", dry, c.name, err)
			}
		}
	}
	if version(t, s, "sample") != v || body(t, s, "sample", "P-0001") != plan {
		t.Fatal("断られた ng-issue で版か手順の印が変わった")
	}
	// 画像の無い本文は通り、起票の本文に入る
	res, err := s.Op(ctx, "sample", "P-0001", "ng-issue", meta(who), OpInput{Row: "検証 1", No: 2, Title: str("白くなる"), Body: str("画面が白くなる。\n")})
	if err != nil {
		t.Fatal(err)
	}
	if b := body(t, s, "sample", res.Created["issue"]); !strings.Contains(b, "画面が白くなる。") {
		t.Fatalf("起票:\n%s", b)
	}
	consistent(t, s, "sample")
}

// ng-issue の題名は起票の口と同じく書かれたまま持つ ({{id}}・{{new:…}} を置き換えず、422 にしない)。本文は作る記録として置き換える。
func TestNgIssueKeepsTitle(t *testing.T) {
	s := newStore(t)
	importSample(t, s)
	who, _ := writerOf(t, s, "sample")
	for no, title := range map[int]string{1: "{{id}} が壊れる", 2: "{{new:zz}} が壊れる"} {
		if _, err := s.Op(ctx, "sample", "P-0001", "step", meta(who), OpInput{Row: "検証 1", No: no, Mark: "ng", Note: "落ちる"}); err != nil {
			t.Fatal(err)
		}
		res, err := s.Op(ctx, "sample", "P-0001", "ng-issue", meta(who), OpInput{Row: "検証 1", No: no, Title: str(title), Body: str("本文の {{id}}。\n")})
		if err != nil {
			t.Fatalf("%s: %v", title, err)
		}
		id := res.Created["issue"]
		if b := body(t, s, "sample", id); !strings.HasPrefix(b, "# "+id+": "+title+"\n") || !strings.Contains(b, "\n本文の "+id+"。\n") {
			t.Fatalf("%s:\n%s", title, b)
		}
	}
	consistent(t, s, "sample")
}

// 操作の口が受けた images は、どの操作でも画像の検査を通る。画像を取らない操作の images は 422 (invalid_image_ref)。
// 起票済みの手順の ng-issue は、images があれば 422 で、無ければ既にある起票を返す (dryRun は dryRun の結果)。
func TestOpImagesAreChecked(t *testing.T) {
	s := newStore(t)
	importSample(t, s)
	who, _ := writerOf(t, s, "sample")
	if _, err := s.Op(ctx, "sample", "P-0001", "step", meta(who), OpInput{Row: "検証 1", No: 2, Mark: "ng", Note: "落ちる"}); err != nil {
		t.Fatal(err)
	}
	first, err := s.Op(ctx, "sample", "P-0001", "ng-issue", meta(who), OpInput{Row: "検証 1", No: 2, Title: str("白くなる")})
	if err != nil {
		t.Fatal(err)
	}
	issueID := first.Created["issue"]
	v := version(t, s, "sample")
	bodies := map[string]string{}
	for _, id := range []string{"P-0001", "I-0001", issueID} {
		bodies[id] = body(t, s, "sample", id)
	}
	img := func(target string) map[string]string { return map[string]string{target + "/image-1.png": "k1"} }
	for _, dry := range []bool{false, true} {
		m := meta(who)
		m.DryRun = dry
		for _, c := range []struct {
			name, id, op string
			in           OpInput
			code         string
		}{
			{"row", "P-0001", "row", OpInput{Row: "PR 1", State: "実装中", Images: img("P-0001")}, "invalid_image_ref"},
			{"priority", "P-0001", "priority", OpInput{Priority: str("P1"), Images: img("P-0001")}, "invalid_image_ref"},
			{"step", "P-0001", "step", OpInput{Row: "検証 1", No: 1, Mark: "ok", Images: img("P-0001")}, "invalid_image_ref"},
			{"skip", "P-0001", "skip", OpInput{Row: "検証 1", Reason: "r", Images: img("P-0001")}, "invalid_image_ref"},
			{"wontdo", "I-0001", "wontdo", OpInput{Reason: "r", Images: img("I-0001")}, "invalid_image_ref"},
			{"issue-update の対応", "I-0001", "issue-update", OpInput{Images: img("I-0001")}, "image_missing"},
			// 更新は置き換えないので、{{id}} は作る記録の語で、更新する記録を指さない
			{"issue-update の {{id}}", "I-0001", "issue-update", OpInput{Images: img("{{id}}")}, "invalid_image_ref"},
			{"issue-update の別の記録", "I-0001", "issue-update", OpInput{Images: img("P-0001")}, "invalid_image_ref"},
			{"起票済みの ng-issue", "P-0001", "ng-issue", OpInput{Row: "検証 1", No: 2, Title: str("白くなる"), Images: img("{{id}}")}, "invalid_image_ref"},
			// 欄があれば空のオブジェクトでも断る (欄の有無で決める)
			{"priority の空の images", "P-0001", "priority", OpInput{Priority: str("P1"), Images: map[string]string{}}, "invalid_image_ref"},
			{"起票済みの ng-issue の空の images", "P-0001", "ng-issue", OpInput{Row: "検証 1", No: 2, Images: map[string]string{}}, "invalid_image_ref"},
		} {
			_, err := s.Op(ctx, "sample", c.id, c.op, m, c.in)
			if e := storeError(t, err); e.Status != 422 || e.Code != c.code {
				t.Errorf("dryRun %v: %s: %v", dry, c.name, err)
			}
		}
	}
	if version(t, s, "sample") != v {
		t.Fatal("断られた操作で版が進んだ")
	}
	for id, b := range bodies {
		if body(t, s, "sample", id) != b {
			t.Fatalf("断られた操作で %s が変わった", id)
		}
	}
	// 起票済みの手順の ng-issue は、既にある起票を返す。dryRun は dryRun の結果
	m := meta(who)
	m.DryRun = true
	res, err := s.Op(ctx, "sample", "P-0001", "ng-issue", m, OpInput{Row: "検証 1", No: 2, Title: str("白くなる")})
	if err != nil || res.Created["issue"] != issueID || !res.DryRun || res.Version != v {
		t.Fatalf("起票済みの ng-issue の dryRun = %+v, %v", res, err)
	}
	res, err = s.Op(ctx, "sample", "P-0001", "ng-issue", meta(who), OpInput{Row: "検証 1", No: 2, Title: str("白くなる")})
	if err != nil || res.Created["issue"] != issueID || res.DryRun || version(t, s, "sample") != v {
		t.Fatalf("起票済みの ng-issue = %+v, %v", res, err)
	}
}

func TestOpRacingFreeze(t *testing.T) {
	s := newStore(t)
	importSample(t, s)
	who, _ := writerOf(t, s, "sample")
	reached, release := make(chan struct{}), make(chan struct{})
	afterFrozenCheck = func(string) { close(reached); <-release }
	defer func() { afterFrozenCheck = nil }()
	done := make(chan error)
	go func() {
		_, err := s.Op(ctx, "sample", "P-0001", "priority", meta(who), OpInput{Priority: str("P1")})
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
	if _, err := s.Op(ctx, "sample", "P-0001", "priority", meta(who), OpInput{Priority: str("P0")}); storeError(t, err).Status != 423 {
		t.Fatalf("凍結の後: %v", err)
	}
	if now := version(t, s, "sample"); now != v {
		t.Fatalf("freeze の返した版 %d の後に版が増えた: %d", v, now)
	}
}

func TestOpIDOnOtherRecordIsReused(t *testing.T) {
	s := newStore(t)
	importSample(t, s)
	who, _ := writerOf(t, s, "sample")
	m := meta(who)
	m.Fingerprint = strings.Repeat("c", 64)
	op := "0b7d1c2e-3f4a-4b5c-8d6e-7f8091a2b3c4"
	if _, err := s.Op(ctx, "sample", "P-0001", "priority", m, OpInput{OpID: op, Priority: str("P1")}); err != nil {
		t.Fatal(err)
	}
	// 指紋はパス (対象の ID) を含むので、別の記録への同じ opId は指紋が違う
	other := m
	other.Fingerprint = strings.Repeat("d", 64)
	before := body(t, s, "sample", "I-0001")
	if _, err := s.Op(ctx, "sample", "I-0001", "priority", other, OpInput{OpID: op, Priority: str("P1")}); storeError(t, err).Code != "op_id_reused" {
		t.Fatalf("別の記録: %v", err)
	}
	if body(t, s, "sample", "I-0001") != before {
		t.Fatal("2 件目の記録が変わった")
	}
}

// issue-update: 題名だけ・本文だけが指定の所だけを変え (系譜の表の最後の行と人の状態を残す)、images を付けた本文は 422 (image_missing)。
func TestOpIssueUpdate(t *testing.T) {
	s := newStore(t)
	importSample(t, s)
	who, _ := writerOf(t, s, "sample")
	before := body(t, s, "sample", "I-0001")
	if _, err := s.Op(ctx, "sample", "I-0001", "issue-update", meta(who), OpInput{Title: str("題名を変えた課題")}); err != nil {
		t.Fatal(err)
	}
	if got := changedLines(t, before, body(t, s, "sample", "I-0001")); strings.Join(got, "\n") != "# I-0001: 題名を変えた課題" {
		t.Fatalf("題名だけ: 変わった行\n%s", strings.Join(got, "\n"))
	}
	// 題名の改行・単独の \r・U+2028 は、起票を作る口と同じに 1 つの空白に潰す
	if _, err := s.Op(ctx, "sample", "I-0001", "issue-update", meta(who), OpInput{Title: str("題\r名 を\n変えた")}); err != nil {
		t.Fatal(err)
	}
	if got := changedLines(t, before, body(t, s, "sample", "I-0001")); strings.Join(got, "\n") != "# I-0001: 題 名 を 変えた" {
		t.Fatalf("行の終わりの文字の題名: 変わった行\n%q", got)
	}
	// 本文は系譜の表より後ろを置き換える。表の最後の行も人の状態 (やらない) も残る
	refused := body(t, s, "sample", "I-0002")
	if _, err := s.Op(ctx, "sample", "I-0002", "issue-update", meta(who), OpInput{Body: str("書き直した本文。\n")}); err != nil {
		t.Fatal(err)
	}
	after := body(t, s, "sample", "I-0002")
	head := refused[:strings.Index(refused, "やらない理由")]
	if !strings.HasPrefix(after, head) || !strings.Contains(after, "| 派生元 | — | 試し |\n") || !strings.Contains(after, "| 状態 | やらない |") ||
		!strings.Contains(after, "書き直した本文。") || strings.Contains(after, "やらない理由: 試し。") {
		t.Fatalf("本文だけ:\n%s", after)
	}
	// 画像の参照を付けた本文は、キーの行がまだ無いので 422 で、版も本文も変わらない
	v := version(t, s, "sample")
	_, err := s.Op(ctx, "sample", "I-0001", "issue-update", meta(who), OpInput{
		Body:   str("画面の写し: ![写し](../shots/I-0001/image-1.png)\n"),
		Images: map[string]string{"I-0001/image-1.png": strings.Repeat("a", 64)},
	})
	if e := storeError(t, err); e.Status != 422 || e.Code != "image_missing" {
		t.Fatalf("images 付きの本文: %v", err)
	}
	if version(t, s, "sample") != v || strings.Contains(body(t, s, "sample", "I-0001"), "画面の写し") {
		t.Fatal("断った書き込みで版か本文が変わった")
	}
	consistent(t, s, "sample")
}
