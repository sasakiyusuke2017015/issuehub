package core

// 照合のテスト: 仕様にした issueflow のテストが呼んだ関数の入力と結果 (testdata/fixtures。tools/fixtures/export.mjs が書き出す) を、
// 中核の同じ関数に通して同じ結果になることを確かめる。
//
// fixture の値の書き方は tools/fixtures/recorder.mjs: Map は {"$map": [[鍵, 値], …]}、Set は {"$set": […]}、
// undefined は {"$undef": true}、記録の集まりは {"$input": 番号} (inputs の表を指す)。
//
// 比べ方: 結果を JSON にして比べる。オブジェクトの鍵が無いことと値が null / undefined であることは同じに扱う。
// issuehub に持ち込まない規則 (dropped) の入力エラーは、期待する結果から外してから比べる。

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"sort"
	"strings"
	"testing"
)

type fixtureFile struct {
	Spec   string         `json:"spec"`
	Test   string         `json:"test"`
	Inputs []fixtureInput `json:"inputs"`
	Calls  []fixtureCall  `json:"calls"`
}

type fixtureInput struct {
	Records     []Record            `json:"records"`
	OutputsName string              `json:"outputsName"`
	Files       map[string]FileInfo `json:"files"`
}

type fixtureCall struct {
	Test        string              `json:"test"`
	File        string              `json:"file"`
	Fn          string              `json:"fn"`
	Args        []any               `json:"args"`
	Result      any                 `json:"result"`
	Throws      *string             `json:"throws"`
	OutputsName string              `json:"outputsName"`
	Files       map[string]FileInfo `json:"files"`
}

func (r *Record) UnmarshalJSON(b []byte) error {
	var v struct{ ID, Name, Kind, Text string }
	if err := json.Unmarshal(b, &v); err != nil {
		return err
	}
	*r = Record{ID: v.ID, Name: v.Name, Kind: Kind(v.Kind), Text: v.Text}
	return nil
}

func (f *FileInfo) UnmarshalJSON(b []byte) error {
	var v struct {
		Exists, Symlink, Regular bool
		Size                     int64
	}
	if err := json.Unmarshal(b, &v); err != nil {
		return err
	}
	*f = FileInfo{Exists: v.Exists, Symlink: v.Symlink, Regular: v.Regular, Size: v.Size}
	return nil
}

type mapFiles map[string]FileInfo

func (m mapFiles) Stat(rel string) FileInfo { return m[rel] }

// ── JavaScript の値を読む ─────────────────────────────────

func isUndef(v any) bool {
	m, ok := v.(map[string]any)
	return v == nil || (ok && m["$undef"] == true)
}

func jsStr(v any) string {
	if s, ok := v.(string); ok {
		return s
	}
	return ""
}

func jsStrs(v any) []string {
	list, _ := v.([]any)
	out := []string{}
	for _, x := range list {
		out = append(out, jsStr(x))
	}
	return out
}

func jsPairs(v any) [][2]any {
	m, _ := v.(map[string]any)
	list, _ := m["$map"].([]any)
	out := [][2]any{}
	for _, p := range list {
		pair := p.([]any)
		out = append(out, [2]any{pair[0], pair[1]})
	}
	return out
}

func jsProps(v any) map[string]any {
	m, _ := v.(map[string]any)
	p, _ := m["$props"].(map[string]any)
	return p
}

// plain は fixture の値を普通の JSON に戻す ($undef → null)。構造体へ読むときに使う。
func plain(v any) any {
	switch x := v.(type) {
	case map[string]any:
		if x["$undef"] == true {
			return nil
		}
		out := map[string]any{}
		for k, val := range x {
			out[k] = plain(val)
		}
		return out
	case []any:
		out := make([]any, len(x))
		for i, val := range x {
			out[i] = plain(val)
		}
		return out
	}
	return v
}

func decodeInto(t *testing.T, v any, dst any) {
	t.Helper()
	b, err := json.Marshal(plain(v))
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(b, dst); err != nil {
		t.Fatalf("読めない値 %s: %v", truncate(string(b)), err)
	}
}

func jsPlan(t *testing.T, v any) *Plan {
	var p Plan
	decodeInto(t, v, &p)
	if p.Header == nil {
		p.Header = map[string]string{}
	}
	return &p
}

func jsRow(t *testing.T, v any) ProgressRow {
	var r ProgressRow
	decodeInto(t, v, &r)
	return r
}

func jsPlans(t *testing.T, v any) *Plans {
	ps := NewPlans()
	if isUndef(v) {
		return ps
	}
	for _, p := range jsPairs(v) {
		ps.Add(jsPlan(t, p[1]))
	}
	return ps
}

func jsLedger(t *testing.T, v any) *Ledger {
	l := newLedger()
	if isUndef(v) {
		return l
	}
	for _, p := range jsPairs(v) {
		var row LedgerRow
		decodeInto(t, p[1], &row)
		l.Order = append(l.Order, jsStr(p[0]))
		l.Rows[jsStr(p[0])] = &row
	}
	props := jsProps(v)
	if d, ok := props["duplicateIds"]; ok {
		l.DuplicateIDs = jsStrs(d)
	}
	if text, ok := props["text"].(string); ok {
		l.Text, l.HasText = text, true
	}
	if steps, ok := props["steps"]; ok && !isUndef(steps) {
		l.Steps = map[string]*StepSection{}
		for _, p := range jsPairs(steps) {
			var s StepSection
			decodeInto(t, p[1], &s)
			l.Steps[jsStr(p[0])] = &s
		}
	}
	return l
}

func jsIssue(t *testing.T, v any) *Issue {
	var i Issue
	decodeInto(t, v, &i)
	return &i
}

func jsIssues(t *testing.T, v any) *Issues {
	is := NewIssues()
	if isUndef(v) {
		return is
	}
	for _, p := range jsPairs(v) {
		is.Add(jsIssue(t, p[1]))
	}
	return is
}

// jsFlow は parseFlow の結果を読む。置換・移行の記録の行は正規表現の exec の配列 (無ければ null)。
func jsFlow(t *testing.T, v any) *Flow {
	var c Flow
	decodeInto(t, v, &c)
	m, _ := v.(map[string]any)
	if rep, ok := m["replacement"].(map[string]any); ok {
		r := &Replacement{}
		if rec, ok := rep["record"].([]any); ok {
			r.HasRecord, r.Line, r.Date, r.RecordOwner, r.Reason = true, jsStr(rec[0]), jsStr(rec[1]), jsStr(rec[2]), jsStr(rec[3])
		}
		decodeInto(t, rep["rows"], &r.Rows)
		c.Replacement = r
	}
	if mig, ok := m["migration"].(map[string]any); ok {
		r := &Migration{}
		if rec, ok := mig["record"].([]any); ok {
			r.HasRecord, r.Line, r.Date, r.Base = true, jsStr(rec[0]), jsStr(rec[1]), jsStr(rec[2])
		}
		decodeInto(t, mig["rows"], &r.Rows)
		c.Migration = r
	}
	if c.Header == nil {
		c.Header = map[string]string{}
	}
	return &c
}

func jsFlows(t *testing.T, v any) *Flows {
	fs := NewFlows()
	for _, p := range jsPairs(v) {
		fs.Add(jsFlow(t, p[1]))
	}
	return fs
}

func jsSections(t *testing.T, v any) []*StepSection {
	var s []*StepSection
	decodeInto(t, v, &s)
	for _, x := range s {
		if x.Steps == nil {
			x.Steps = []*Step{}
		}
	}
	return s
}

func jsLineageDocs(t *testing.T, v any) *lineageDocs {
	docs := newLineageDocs()
	for _, p := range jsPairs(v) {
		var d struct {
			ID       string        `json:"id"`
			Lineage  Lineage       `json:"lineage"`
			Progress []ProgressRow `json:"progress"`
			Status   string        `json:"status"`
		}
		decodeInto(t, p[1], &d)
		docs.set(&LineageDoc{ID: d.ID, Lineage: d.Lineage, Progress: d.Progress, Status: d.Status})
	}
	return docs
}

func jsGenerated(t *testing.T, v any) []GeneratedRow {
	var rows []GeneratedRow
	decodeInto(t, v, &rows)
	return rows
}

func jsReview(v any) *Review {
	m, _ := v.(map[string]any)
	return &Review{ID: jsStr(m["id"]), KindHeader: jsStr(m["kindHeader"]), Slug: jsStr(m["slug"]), Target: jsStr(m["target"]),
		Verdict: jsStr(m["verdict"]), Created: jsStr(m["created"]), Request: jsStr(m["request"])}
}

// ── Go の値を JavaScript の形にする ────────────────────────

type jsMapOut struct {
	keys []string
	vals map[string]any
}

func (m jsMapOut) MarshalJSON() ([]byte, error) {
	pairs := [][2]any{}
	for _, k := range m.keys {
		pairs = append(pairs, [2]any{k, m.vals[k]})
	}
	return json.Marshal(map[string]any{"$map": pairs})
}

func orderedMap[V any](keys []string, m map[string]V) jsMapOut {
	out := jsMapOut{keys: keys, vals: map[string]any{}}
	for _, k := range keys {
		out.vals[k] = m[k]
	}
	return out
}

func sortedKeys[V any](m map[string]V) []string {
	keys := []string{}
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

func nullable(s string) any {
	if s == "" {
		return nil
	}
	return s
}

func strSet(list []string) map[string]any { return map[string]any{"$set": list} }

func planWrites(ws []issueWrite) []map[string]string {
	out := []map[string]string{}
	for _, w := range ws {
		out = append(out, map[string]string{"id": w.id, "text": w.text})
	}
	return out
}

// ── 入力エラーのうち持ち込まない規則 ───────────────────────

var droppedError = regexp.MustCompile(`^(仮の名前のまま: |(Plan|Review|Issue|Audit|フロー): ファイル名が |(Plan|Review|Issue|Audit|フロー): 同じ番号のファイルが 2 本ある|(起票 )?[A-Z]-[^ ]+: 見出しの ID \([^)]*\) がファイル名と違う)`)

func keepErrors(list []string) (kept []string, dropped int) {
	kept = []string{}
	for _, e := range list {
		if droppedError.MatchString(e) {
			dropped++
			continue
		}
		kept = append(kept, e)
	}
	return kept, dropped
}

// ── 仕様から意図して変えた所 ─────────────────────────────
// 巻き取った起票の要件で issueflow と変えた結果は、期待の側をここで書き換えてから比べる (起票の ID と並べる)。

var intendedChanges = []struct {
	issue string
	from  *regexp.Regexp
	to    string
}{
	// I-0509: 直し方は「URL の終わりまでを囲む」にし、ASCII で切った値は例として出す (日本語を含む正しい URL を切らせない)
	{"I-0509", regexp.MustCompile(`^(.* の \d+ 行目: )裸の URL の後ろに文字が続いている \((<[^>]*>) と山括弧で囲む\)(: .*)$`), "${1}裸の URL の後ろに文字が続いている (URL の終わりまでを <…> で囲む。例: ${2})${3}"},
}

// intendedFor は書き換えを診断にだけ当てる: 検査の関数 (validate…) は結果の全体、build は errors だけ。
func intendedFor(fn string, v any) any {
	if strings.HasPrefix(fn, "validate") {
		return intended(v)
	}
	if m, ok := v.(map[string]any); ok && fn == "build" {
		if errs, ok := m["errors"]; ok {
			m["errors"] = intended(errs)
		}
	}
	return v
}

func intended(v any) any {
	switch x := v.(type) {
	case string:
		for _, c := range intendedChanges {
			x = c.from.ReplaceAllString(x, c.to)
		}
		return x
	case map[string]any:
		for k, val := range x {
			x[k] = intended(val)
		}
	case []any:
		for i, val := range x {
			x[i] = intended(val)
		}
	}
	return v
}

// ── 呼び出しを流す ─────────────────────────────────────────

type replay struct {
	t      *testing.T
	file   *fixtureFile
	inputs map[int]*LineContext
}

func (r *replay) input(v any) (Input, bool) {
	m, ok := v.(map[string]any)
	if !ok {
		return Input{}, false
	}
	n, ok := m["$input"].(float64)
	if !ok {
		return Input{}, false
	}
	in := r.file.Inputs[int(n)]
	return Input{Records: in.Records, OutputsName: in.OutputsName, Files: mapFiles(in.Files)}, true
}

func (r *replay) context(v any) (*LineContext, bool) {
	m, ok := v.(map[string]any)
	if !ok {
		return nil, false
	}
	n, ok := m["$input"].(float64)
	if !ok {
		return nil, false
	}
	if ctx, ok := r.inputs[int(n)]; ok {
		return ctx, true
	}
	in, _ := r.input(v)
	ctx, err := NewLineContext(in)
	if err != nil {
		r.t.Fatalf("線の文脈を作れない: %v", err)
	}
	r.inputs[int(n)] = ctx
	return ctx, true
}

var errSkip = fmt.Errorf("流さない")

// run は呼び出しを中核で流し、比べる値 (JavaScript の結果の形) と、比べる前に期待する結果を直す関数を返す。
func (r *replay) run(c fixtureCall) (got any, expect any, err error) {
	t := r.t
	a := c.Args
	arg := func(i int) any {
		if i < len(a) {
			return a[i]
		}
		return nil
	}
	expect = c.Result
	switch c.Fn {
	// record-id
	case "isId":
		return IsID(jsStr(arg(0))), expect, nil
	case "isProvisional":
		return IsProvisional(jsStr(arg(0))), expect, nil
	case "prefixOf":
		return prefixOf(jsStr(arg(0))), expect, nil
	case "idNumber":
		n, ok := idNumber(jsStr(arg(0)))
		if !ok {
			return nil, expect, nil // NaN は JSON で null
		}
		return n, expect, nil
	case "compareIds":
		return sign(CompareIDs(jsStr(arg(0)), jsStr(arg(1)))), signOf(expect), nil
	case "createdKey":
		k, ok := createdKey(jsStr(arg(0)))
		if !ok {
			return nil, expect, nil
		}
		return k, expect, nil
	case "compareRecords":
		x, y := arg(0).(map[string]any), arg(1).(map[string]any)
		return sign(compareRecords(jsStr(x["id"]), jsStr(x["created"]), jsStr(y["id"]), jsStr(y["created"]))), signOf(expect), nil
	// lineage
	case "parseLineage":
		return ParseLineage(jsStr(arg(0))), expect, nil
	case "validateLineage":
		return validateLineage(jsLineageDocs(t, arg(0))), expect, nil
	case "deriveGenerated":
		docs := jsLineageDocs(t, arg(0))
		g := deriveGenerated(docs)
		return orderedMap(docs.order, g), expect, nil
	case "writeLineage":
		return writeLineage(jsStr(arg(0)), jsGenerated(t, arg(1))), expect, nil
	// 表とフェンス
	case "splitTableRow":
		return splitTableRow(jsStr(arg(0))), expect, nil
	case "escCell":
		return escCell(jsStr(arg(0))), expect, nil
	case "fenceMarks":
		names := map[FenceMark]any{FenceNone: nil, FenceOpen: "open", FenceClose: "close", FenceInside: "inside"}
		out := []any{}
		for _, m := range fenceMarks(jsStrs(arg(0))) {
			out = append(out, names[m])
		}
		return out, expect, nil
	case "fencedLineIndexes":
		set := fencedLineIndexes(jsStrs(arg(0)))
		idx := []int{}
		for i := range set {
			idx = append(idx, i)
		}
		sort.Ints(idx)
		return map[string]any{"$set": idx}, sortSet(expect), nil
	case "setTableCell":
		o := arg(1).(map[string]any)
		heading := ""
		if h, ok := o["heading"].(string); ok {
			heading = h
		}
		out, err := setTableCell(jsStr(arg(0)), heading, int(o["idColumn"].(float64)), jsStr(o["id"]), int(o["column"].(float64)), jsStr(o["value"]))
		return out, expect, err
	case "setHeaderField":
		out, err := setHeaderField(jsStr(arg(0)), jsStr(arg(1)), jsStr(arg(2)))
		return out, expect, err
	case "writeHeaderStatus":
		return writeHeaderStatus(jsStr(arg(0)), jsStr(arg(1))), expect, nil
	case "sections":
		return Sections(jsStr(arg(0))), expect, nil
	// Plan と進捗表
	case "parsePlan":
		return ParsePlan(jsStr(arg(0)), jsStr(arg(1))), expect, nil
	case "lineageTargets":
		m, _ := arg(0).(map[string]any)
		var l Lineage
		decodeInto(t, m["lineage"], &l)
		return lineageTargets(l, jsStr(arg(1))), expect, nil
	case "validateDecisions":
		return validateDecisions(jsPlan(t, arg(0))), expect, nil
	case "validatePlanHeader":
		return validatePlanHeader(jsPlan(t, arg(0))), expect, nil
	case "validateProgress":
		return validateProgress(jsPlan(t, arg(0))), expect, nil
	case "parseLedger":
		l := ParseLedger(jsStr(arg(0)))
		rows := map[string]*LedgerRow{}
		for k, v := range l.Rows {
			rows[k] = v
		}
		return map[string]any{"$map": orderedMap(l.Order, rows).pairs(), "$props": map[string]any{"duplicateIds": l.DuplicateIDs}}, expect, nil
	case "parseHoldTrigger":
		h := parseHoldTrigger(jsStr(arg(0)))
		if h == nil {
			return nil, expect, nil
		}
		return holdJSON(h), expect, nil
	case "holdTriggerError":
		var h HoldTrigger
		decodeInto(t, arg(0), &h)
		return nullable(holdTriggerError(&h)), expect, nil
	case "validatePlanRefs":
		return validatePlanRefs(jsPlan(t, arg(0)), jsPlans(t, arg(1))), expect, nil
	case "validateLedgerRefs":
		return validateLedgerRefs(jsPlan(t, arg(0)), jsLedger(t, arg(1))), expect, nil
	case "validateLedger":
		return validateLedger(jsLedger(t, arg(0)), jsPlans(t, arg(1))), expect, nil
	case "mergeChildren":
		return mergeChildren(jsPlan(t, arg(0)), jsRow(t, arg(1)), jsPlans(t, arg(2))), expect, nil
	case "mergedInto":
		return mergedInto(jsPlan(t, arg(0))), expect, nil
	case "isClosedPlan":
		return isClosedPlan(jsPlan(t, arg(0))), expect, nil
	case "isClosedHeader":
		return isClosedHeader(jsStr(arg(0))), expect, nil
	case "resolveMerge":
		res := resolveMerge(jsRow(t, arg(0)), jsPlan(t, arg(1)), jsPlans(t, arg(2)))
		out := map[string]any{"state": res.state}
		if res.err != "" {
			out["error"] = res.err
		}
		return out, expect, nil
	case "ledgerRefOf":
		return nullable(ledgerRefOf(jsRow(t, arg(0)))), expect, nil
	case "effectiveCheckState":
		return effectiveCheckState(jsRow(t, arg(0)), jsLedger(t, arg(1))), expect, nil
	case "deriveStatus":
		res := deriveStatus(jsPlan(t, arg(0)), jsPlans(t, arg(1)), jsLedger(t, arg(2)))
		return map[string]any{"status": nullable(res.Status), "errors": res.Errors, "rule": res.Rule}, expect, nil
	case "writeMergeRefs":
		return writeMergeRefs(jsStr(arg(0)), jsPlan(t, arg(1)), jsPlans(t, arg(2))), expect, nil
	// 起票
	case "parseIssueFile":
		return ParseIssue(jsStr(arg(0)), jsStr(arg(1))), expect, nil
	case "parseIssueResolution":
		ref := jsStr(arg(0))
		if !parseIssueResolution(ref) {
			return nil, expect, nil
		}
		var pr int
		fmt.Sscan(firstPRRe.FindStringSubmatch(ref)[1], &pr)
		return map[string]any{"pr": pr, "date": resolutionDateRe.FindStringSubmatch(ref)[1]}, expect, nil
	case "parseIssuePendingCheck":
		ref := jsStr(arg(0))
		if !parseIssuePendingCheck(ref) {
			return nil, expect, nil
		}
		var n int
		fmt.Sscan(pendingCheckRe.FindStringSubmatch(jsTrim(ref))[1], &n)
		return n, expect, nil
	case "issueRefIndex":
		plans := jsPlans(t, arg(0))
		order, index := issueRefIndex(plans)
		return orderedMap(order, index), expect, nil
	case "lineIndex":
		plans := jsPlans(t, arg(0))
		order, _ := issueRefIndex(plans)
		return orderedMap(order, lineIndex(plans)), expect, nil
	case "validatePlanLines":
		return validatePlanLines(jsPlans(t, arg(0)), jsIssues(t, arg(1))), expect, nil
	case "deriveIssueState":
		plans := []*Plan{}
		list, _ := arg(1).([]any)
		for _, p := range list {
			plans = append(plans, jsPlan(t, p))
		}
		return deriveIssueState(jsIssue(t, arg(0)), plans), expect, nil
	case "validateIssues":
		checkRefs := true
		if o, ok := arg(2).(map[string]any); ok {
			if v, ok := o["checkRefs"].(bool); ok {
				checkRefs = v
			}
		}
		errs := validateIssues(jsIssues(t, arg(0)), jsPlans(t, arg(1)), checkRefs)
		kept, _ := keepErrors(jsStrs(expect))
		return errs, kept, nil
	case "writeIssueStates":
		return planWrites(writeIssueStates(jsIssues(t, arg(0)), jsPlans(t, arg(1)))), expect, nil
	case "writeFlowIssueStates":
		states := map[string]string{}
		for _, p := range jsPairs(arg(1)) {
			states[jsStr(p[0])] = jsStr(p[1])
		}
		return planWrites(writeFlowIssueStates(jsIssues(t, arg(0)), states)), expect, nil
	case "reviewIndex":
		return nil, nil, errSkip // 棚の一覧の形 (byTarget・unmatched)。線の中で使う並びは resolveLines・issueLifelines が見る
	// フロー
	case "parseFlow":
		return flowJSON(ParseFlow(jsStr(arg(0)), jsStr(arg(1)))), dropKeys(expect, "tables", "slug"), nil
	case "flowSuccessors":
		return flowSuccessors(jsFlow(t, arg(0))), expect, nil
	case "withdrawnConditions":
		return strSet(withdrawnList(jsFlow(t, arg(0)), jsIssues(t, arg(1)))), expect, nil
	case "flowPlans":
		c := jsFlow(t, arg(0))
		plans := jsPlans(t, arg(1))
		live := false
		issues := NewIssues()
		if o, ok := arg(2).(map[string]any); ok {
			live, _ = o["liveOnly"].(bool)
			if v, ok := o["issues"]; ok && !isUndef(v) {
				issues = jsIssues(t, v)
			}
		}
		cv := plansOf(c, plans, live, issues)
		out := map[string]any{}
		for id, rng := range cv.byID {
			out[id] = rangeJSON(rng)
		}
		return orderedMap(cv.order, out), expect, nil
	case "flowRecoveries":
		flows := jsFlows(t, arg(0))
		rec := flowRecoveries(flows)
		return rec, mapToObject(expect), nil
	case "deriveFlowState":
		o, _ := arg(1).(map[string]any)
		ctx := flowCtx{plans: jsPlans(t, o["plansById"]), ledger: jsLedger(t, o["ledger"]), issues: jsIssues(t, o["issues"])}
		return deriveFlowState(jsFlow(t, arg(0)), ctx), expect, nil
	// 検証の手順と画像
	case "parseStepSections":
		return parseStepSections(jsStr(arg(0)), jsStr(arg(1))), expect, nil
	case "partialDoneProblem":
		var steps []*Step
		decodeInto(t, arg(0), &steps)
		return nullable(partialDoneProblem(steps, jsStr(arg(1)))), expect, nil
	case "validatePlanSteps":
		return validatePlanSteps(jsPlan(t, arg(0)), jsSections(t, arg(1))), expect, nil
	case "validateLedgerSteps":
		return validateLedgerSteps(jsLedger(t, arg(0)), jsSections(t, arg(1))), expect, nil
	case "promotePlanSteps":
		return promotePlanSteps(jsStr(arg(0)), jsPlan(t, arg(1)), jsSections(t, arg(2))), expect, nil
	case "promoteLedgerSteps":
		return promoteLedgerSteps(jsStr(arg(0)), jsLedger(t, arg(1)), jsSections(t, arg(2))), expect, nil
	case "brokenBareUrls":
		return brokenBareURLs(jsStr(arg(0))), expect, nil
	case "validatePlanAssets":
		o := arg(0).(map[string]any)
		return validatePlanAssets(jsStr(o["id"]), jsStr(o["text"]), c.OutputsName, mapFiles(c.Files)), expect, nil
	case "validateLedgerAssets":
		o := arg(0).(map[string]any)
		return validateLedgerAssets(jsStr(o["text"]), c.OutputsName, mapFiles(c.Files)), expect, nil
	// Review
	case "parseVerdict":
		return nullable(ParseVerdict(jsStr(arg(0)))), expect, nil
	case "parseRequest":
		return nullable(ParseRequest(jsStr(arg(0)))), expect, nil
	case "targetVersionOf":
		return targetVersionOf(jsStr(arg(0))), expect, nil
	// ライフラインと線
	case "minuteOf":
		return minuteOf(jsStr(arg(0))), expect, nil
	case "jstMinute":
		return jstMinute(jsStr(arg(0))), expect, nil
	case "reviewKind":
		return ReviewKind(jsReview(arg(0))), expect, nil
	case "build":
		return r.build(c)
	case "lineCore", "lineContext":
		if _, ok := r.context(arg(0)); !ok {
			return nil, nil, errSkip
		}
		return nil, nil, errSkip // 文脈を作るだけ。比べるのは、この文脈で引いた線
	case "resolveLines":
		ctx, ok := r.context(arg(1))
		if !ok {
			return nil, nil, errSkip
		}
		q := jsStr(arg(0))
		if !IsLineID(q) {
			return nil, nil, errSkip // 語句の全文検索は中核に持たない
		}
		return ctx.LinesOfID(jsTrim(q)), expect, nil
	case "flowBoard":
		ctx, ok := r.context(arg(0))
		if !ok {
			return nil, nil, errSkip
		}
		return ctx.FlowBoard(), expect, nil
	case "issueLifelines":
		ctx, ok := r.context(arg(0))
		if !ok {
			return nil, nil, errSkip
		}
		order, lifelines := ctx.IssueLifelines(ctx.FlowBoard().Flows, jsPulls(arg(2)))
		return orderedMap(order, lifelines), expect, nil
	case "waitingSummary":
		ctx, ok := r.context(arg(0))
		if !ok {
			return nil, nil, errSkip
		}
		return Waiting(ctx.FlowBoard().Flows), expect, nil
	case "lifelinePullNumbers":
		ctx, ok := r.context(arg(0))
		if !ok {
			return nil, nil, errSkip
		}
		return ctx.LifelinePullNumbers(), expect, nil
	}
	return nil, nil, fmt.Errorf("照合の手段が無い関数: %s", c.Fn)
}

// build は記録の集まりを Build に通す。持ち込まない規則の入力エラーは期待する結果から外し、
// それで入力エラーが無くなった (issueflow は持ち込まない規則だけで書き出しを止めた) ときは書き出しを比べない。
func (r *replay) build(c fixtureCall) (any, any, error) {
	in, ok := r.input(c.Args[0])
	if !ok {
		return nil, nil, errSkip
	}
	if len(c.Args) > 1 {
		if o, ok := c.Args[1].(map[string]any); ok {
			in.Strict, _ = o["rejectProvisional"].(bool)
			if s, ok := o["reviewTargetSince"].(string); ok {
				in.ReviewTargetSince = s
			}
		}
	}
	res, err := Build(in)
	if err != nil {
		return nil, nil, err
	}
	exp := c.Result.(map[string]any)
	kept, dropped := keepErrors(jsStrs(exp["errors"]))
	got := map[string]any{"errors": res.Errors}
	want := map[string]any{"errors": kept}
	if dropped == 0 || len(kept) > 0 {
		writes := []map[string]any{}
		for _, w := range res.Writes {
			writes = append(writes, map[string]any{"id": w.ID, "what": w.What, "text": w.Text})
		}
		wantWrites := []any{}
		for _, w := range exp["writes"].([]any) {
			wantWrites = append(wantWrites, dropKeys(w, "file"))
		}
		got["writes"], want["writes"] = writes, wantWrites
		statuses := map[string]string{}
		for _, e := range exp["entries"].([]any) {
			m := e.(map[string]any)
			statuses[jsStr(m["plan"].(map[string]any)["id"])] = jsStr(m["status"])
		}
		got["statuses"], want["statuses"] = res.Statuses, statuses
	}
	r.sameWithoutNames(in, res)
	return got, want, nil
}

// sameWithoutNames は、Plan・フロー・起票の名前を空にしても、互いに入れ替えても、Build の結果が変わらないことを確かめる
// (中核は記録の ID で引き、名前からは slug しか取らない)。
func (r *replay) sameWithoutNames(in Input, want Result) {
	r.t.Helper()
	named := []int{}
	for i, rec := range in.Records {
		if rec.Kind == KindPlan || rec.Kind == KindFlow || rec.Kind == KindIssue {
			named = append(named, i)
		}
	}
	variants := map[string]func(i, k int) string{
		"名前なし":    func(int, int) string { return "" },
		"名前の入れ替え": func(i, k int) string { return in.Records[named[(k+1)%len(named)]].Name },
	}
	for label, nameOf := range variants {
		recs := append([]Record{}, in.Records...)
		for k, i := range named {
			recs[i].Name = nameOf(i, k)
		}
		v := in
		v.Records = recs
		got, err := Build(v)
		if err != nil {
			r.t.Errorf("%s: %v", label, err)
			continue
		}
		if d := firstDiff("", normalize(asJSON(r.t, want)), normalize(asJSON(r.t, got))); d != "" {
			r.t.Errorf("%s で Build の結果が変わる%s", label, d)
		}
	}
}

func jsPulls(v any) map[int]Pull {
	if isUndef(v) {
		return nil
	}
	out := map[int]Pull{}
	for _, p := range jsPairs(v) {
		n := int(p[0].(float64))
		m, _ := p[1].(map[string]any)
		pull := Pull{MergedAt: jsStr(m["mergedAt"])}
		if b, ok := m["merged"].(bool); ok {
			pull.Merged = &b
		}
		out[n] = pull
	}
	return out
}

func (m jsMapOut) pairs() [][2]any {
	out := [][2]any{}
	for _, k := range m.keys {
		out = append(out, [2]any{k, m.vals[k]})
	}
	return out
}

func holdJSON(h *HoldTrigger) map[string]any {
	out := map[string]any{"since": h.Since, "raw": h.Raw, "kind": nullable(h.Kind)}
	if h.Numbers != nil {
		out["numbers"] = h.Numbers
	}
	if h.Plan != "" {
		out["plan"] = h.Plan
	}
	if h.ID != "" {
		out["id"] = h.ID
	}
	if h.Reason != "" {
		out["reason"] = h.Reason
	}
	return out
}

func rangeJSON(r *planRange) map[string]any {
	set := func(rr rowRange) map[string]any {
		return map[string]any{"all": rr.all, "rows": strSet(sortedKeys(rr.rows))}
	}
	out := set(r.rowRange)
	out["impl"], out["verify"] = set(r.impl), set(r.verify)
	return out
}

func flowJSON(c *Flow) map[string]any {
	b, _ := json.Marshal(c)
	var out map[string]any
	json.Unmarshal(b, &out)
	out["text"] = c.Text
	record := func(has bool, parts ...string) any {
		if !has {
			return nil
		}
		return parts
	}
	if c.Replacement != nil {
		r := c.Replacement
		out["replacement"] = map[string]any{"record": record(r.HasRecord, r.Line, r.Date, r.RecordOwner, r.Reason), "rows": nonNil(r.Rows)}
	} else {
		out["replacement"] = nil
	}
	if c.Migration != nil {
		m := c.Migration
		out["migration"] = map[string]any{"record": record(m.HasRecord, m.Line, m.Date, m.Base), "rows": nonNil(m.Rows)}
	} else {
		out["migration"] = nil
	}
	return out
}

func nonNil[T any](s []T) []T {
	if s == nil {
		return []T{}
	}
	return s
}

func sign(n int) int {
	switch {
	case n < 0:
		return -1
	case n > 0:
		return 1
	}
	return 0
}

func signOf(v any) any {
	if f, ok := v.(float64); ok {
		return sign(int(math.Copysign(math.Ceil(math.Abs(f)), f)))
	}
	return v
}

func dropKeys(v any, keys ...string) any {
	m, ok := v.(map[string]any)
	if !ok {
		return v
	}
	out := map[string]any{}
	for k, val := range m {
		if !contains(keys, k) {
			out[k] = val
		}
	}
	return out
}

// mapToObject は {"$map": [[鍵, 値]]} を鍵の順を問わない JSON のオブジェクトにする。
func mapToObject(v any) any {
	out := map[string]any{}
	for _, p := range jsPairs(v) {
		out[jsStr(p[0])] = p[1]
	}
	return out
}

func sortSet(v any) any {
	m, ok := v.(map[string]any)
	if !ok {
		return v
	}
	list, _ := m["$set"].([]any)
	nums := []float64{}
	for _, x := range list {
		nums = append(nums, x.(float64))
	}
	sort.Float64s(nums)
	out := []any{}
	for _, n := range nums {
		out = append(out, n)
	}
	return map[string]any{"$set": out}
}

// ── 比べる ─────────────────────────────────────────────────

// normalize は比べる形にする: $undef と null の鍵を落とし、数は float64 にそろえる。
func normalize(v any) any {
	switch x := v.(type) {
	case map[string]any:
		if x["$undef"] == true {
			return nil
		}
		out := map[string]any{}
		for k, val := range x {
			if n := normalize(val); n != nil {
				out[k] = n
			}
		}
		return out
	case []any:
		out := make([]any, len(x))
		for i, val := range x {
			out[i] = normalize(val)
		}
		return out
	}
	return v
}

func asJSON(t *testing.T, v any) any {
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	var out any
	if err := json.Unmarshal(b, &out); err != nil {
		t.Fatal(err)
	}
	return out
}

func truncate(s string) string {
	if len(s) > 600 {
		return s[:600] + "…"
	}
	return s
}

// firstDiff は 2 つの値の最初の違いの場所と中身。
func firstDiff(path string, a, b any) string {
	switch x := a.(type) {
	case map[string]any:
		y, ok := b.(map[string]any)
		if !ok {
			break
		}
		keys := map[string]bool{}
		for k := range x {
			keys[k] = true
		}
		for k := range y {
			keys[k] = true
		}
		for _, k := range sortedKeys(keys) {
			if d := firstDiff(path+"."+k, x[k], y[k]); d != "" {
				return d
			}
		}
		return ""
	case []any:
		y, ok := b.([]any)
		if !ok {
			break
		}
		for i := 0; i < len(x) && i < len(y); i++ {
			if d := firstDiff(fmt.Sprintf("%s[%d]", path, i), x[i], y[i]); d != "" {
				return d
			}
		}
		if len(x) != len(y) {
			ja, _ := json.Marshal(a)
			jb, _ := json.Marshal(b)
			return fmt.Sprintf("%s: 期待 %d 件 / 中核 %d 件\n  期待: %s\n  中核: %s", path, len(x), len(y), truncate(string(ja)), truncate(string(jb)))
		}
		return ""
	}
	if reflect.DeepEqual(a, b) {
		return ""
	}
	ja, _ := json.Marshal(a)
	jb, _ := json.Marshal(b)
	return fmt.Sprintf("%s:\n  期待: %s\n  中核: %s", path, truncate(string(ja)), truncate(string(jb)))
}

func TestFixtures(t *testing.T) {
	files, err := filepath.Glob(filepath.Join("testdata", "fixtures", "*.json"))
	if err != nil || len(files) == 0 {
		t.Fatalf("fixture が無い: %v", err)
	}
	for _, path := range files {
		raw, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		var f fixtureFile
		if err := json.Unmarshal(raw, &f); err != nil {
			t.Fatalf("%s: %v", path, err)
		}
		name := strings.TrimSuffix(filepath.Base(path), ".json")
		t.Run(name, func(t *testing.T) {
			if f.Spec == "" {
				t.Fatal("fixture に仕様の sha が無い")
			}
			r := &replay{t: t, file: &f, inputs: map[int]*LineContext{}}
			replayed, skipped := 0, map[string]int{}
			for i, c := range f.Calls {
				got, want, err := r.run(c)
				if err == errSkip {
					skipped[c.Fn]++
					continue
				}
				where := fmt.Sprintf("%s #%d %s (テスト「%s」)", name, i, c.Fn, c.Test)
				if c.Throws != nil {
					if err == nil {
						t.Errorf("%s: issueflow は例外 (%s) を投げたが、中核は投げない", where, *c.Throws)
					} else if err.Error() != *c.Throws {
						t.Errorf("%s: 例外の理由が違う\n  期待: %s\n  中核: %s", where, *c.Throws, err.Error())
					}
					replayed++
					continue
				}
				if err != nil {
					t.Errorf("%s: %v", where, err)
					continue
				}
				replayed++
				if d := firstDiff("", intendedFor(c.Fn, normalize(asJSON(t, want))), normalize(asJSON(t, got))); d != "" {
					t.Errorf("%s: 結果が違う%s", where, d)
				}
			}
			t.Logf("%d 件を流した。流さなかった呼び出し: %v", replayed, skipped)
		})
	}
}
