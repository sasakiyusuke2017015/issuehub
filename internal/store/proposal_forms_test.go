package store

import (
	"context"
	"encoding/json"
	"errors"
	"math/rand"
	"slices"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"issuehub/core"
)

// 検査に落ちる形・書き直せない形の文書を持つ改訂の候補 (P-0005): 作る・直す・付け替えるは断りを検査の結果に出して通り、採るのは 422。

// 見出しの末尾の改行なしの印が重なったファイル: 候補は作れて直せて付け替えられ、検査の結果に断りが出る。採るのは 422 で何も変わらない。
func TestProposalDoubledEndingMark(t *testing.T) {
	p := proposalStore(t)
	tool, body := p.tool(skill("a\n"))
	const path = ".claude/skills/x/other.md（末尾の改行なし）"
	marked := func(line string) string {
		return strings.TrimRight(body, "\n") + "\n\n### " + path + "（末尾の改行なし）\n\n~~~\n" + line + "\n~~~\n"
	}
	refused := func(name string, number int) {
		t.Helper()
		doc := p.get(number)
		if len(doc.Check.Refusals) != 1 {
			t.Errorf("%s: 断り = %q", name, doc.Check.Refusals)
		}
		has(t, name+"の断り", doc.Check.Refusals, "末尾の改行なしの印と区別できない): "+path)
		if doc.Check.Contents == nil || !slices.Contains(doc.Check.Contents.Files, path) {
			t.Errorf("%s: 読み取った中身 = %+v", name, doc.Check.Contents)
		}
		detail(t, name, p.refusedOp(name+"を採る", 422, "check_failed", p.human, number, "proposal-accept"), path)
	}
	made := p.propose(tool, 1, marked("B"))
	refused("作った候補", made)
	n := p.propose(tool, 1, swap(t, body, "一言。", "二言。"))
	p.ok(n, "proposal-update", marked("C"))
	refused("直した候補", n)
	p.write(tool, swap(t, body, "一言。", "三言。"))
	p.ok(made, "proposal-rebase")
	refused("付け替えた候補", made)
	if doc := p.get(made); doc.Unresolved || doc.BaseRevision != 2 || !strings.Contains(doc.Body, "三言。") || !strings.Contains(doc.Body, "### "+path+"（末尾の改行なし）\n\n~~~\nB\n~~~\n") {
		t.Errorf("付け替えた候補 = %+v", doc)
	}
	p.ok(made, "proposal-update", swap(t, p.get(made).Body, path+"（末尾の改行なし）", ".claude/skills/x/other.md（末尾の改行なし）"))
	p.ok(made, "proposal-accept")
	if tool, _ := core.ParseTool(tool, bodyOf(t, p.s, tool)); len(tool.Files) != 2 || tool.Files[1].Body != "B" {
		t.Errorf("印を 1 つに直して採った道具 = %+v", tool.Files)
	}
}

// 文書の中身が何でも、候補の操作は 4 ** で断るか通るかのどちらかで、サーバの誤りにならない (最新の改訂が今の検査を通らない形でも)。
func TestProposalAnyDocument(t *testing.T) {
	p := proposalStore(t)
	r := rand.New(rand.NewSource(20261225))
	long := strings.Repeat("長", 3000)
	lines := []string{"", "", "\r", "x", "x\r", "~~~", "~~~~", "~~~\r", "```", "~~~ x", "## 説明", "## 依存", "## 登録", "## ファイル", "## 系譜", "## 備考", "##", "# T-0001: y", "#",
		"### .claude/skills/x/a.md", "### .claude/skills/x/a.md（末尾の改行なし）", "### .claude/skills/x/a.md（末尾の改行なし）（末尾の改行なし）", "### （末尾の改行なし）", "###  ",
		"### /etc/passwd", "### .claude/" + strings.Repeat("d/", 1500) + "x", "### .claude/" + long, "|", "||", "|---|", "| | |", `| \| | \ |`, "| 項目 | 値 |", "| パック | a |", "| 種類 | hook |",
		"| イベント | matcher | 項目（JSON 1 行） |", `| Stop | | {"command":"\u0000\ud800"} |`, `| Stop | | {"command":1e999999999999} |`, `| Stop | | ` + strings.Repeat("[", 20000) + " |",
		"| 名前 | 意味 | 例 |", "| A | x | y |", "| 種類 | 相手 | 備考 |", "| env | " + long + " |  |", "{{var:A}}", "{{id}}", "{{", "\u2028", "\x01\x7f", "\ufeff", "\U0010ffff", "か\u3099"}
	base := tdoc{id: "T-0001", name: "x", typ: "hook", vars: "| A | x | y |\n", deps: "| env | HOME |  |\n", reg: "| Stop |  | {\"command\":\"{{var:A}}\"} |\n",
		files: []core.ToolFile{{Path: fileA, Body: "a\nb\n"}, {Path: fileB, Body: ""}}}
	mix := func(lines []string, text string, edits int) string {
		out := strings.Split(text, "\n")
		for range r.Intn(edits + 1) {
			at := r.Intn(len(out) + 1)
			switch n := r.Intn(4); {
			case n == 0 && at < len(out):
				out = slices.Delete(out, at, at+1)
			case n == 1 && at < len(out):
				out = slices.Insert(out, r.Intn(len(out)+1), out[at])
			default:
				out = slices.Insert(out, at, lines[r.Intn(len(lines))])
			}
		}
		return strings.Join(out, "\n")
	}
	count := map[string]int{}
	step := func(what string, f func() (WriteResult, error)) bool {
		t.Helper()
		_, err := f()
		var e *Error
		switch {
		case err == nil:
			count[what]++
		case !errors.As(err, &e) || e.Status < 400 || e.Status > 499:
			t.Fatalf("%s: %v", what, err)
		default:
			count[what+" "+e.Code]++
		}
		return err == nil
	}
	// T-0001 はどの改訂も崩れた形、T-0002 は崩さずに少しずつ変えた形
	file := func(heading string) string { return "\n### " + heading + "\n\n~~~\nB\n~~~\n" }
	calm := []string{"x", "x\r", "", "~~~", "一言。", file(".claude/skills/x/a.md（末尾の改行なし）（末尾の改行なし）"), file(".claude/skills/x/（末尾の改行なし）/a.md"), file("（末尾の改行なし）"), file("/etc/passwd"), file("a/../b")}
	for _, c := range []struct {
		id   string
		pool []string
	}{{"T-0001", lines}, {"T-0002", calm}} {
		id, pool := c.id, c.pool
		base.id = id
		first := oldTool(base)
		revisions := []string{first}
		for range 40 {
			revisions = append(revisions, mix(pool, first, 2))
		}
		insertOld(t, poolExec{t, p.s}, "tool", id, "old", revisions...)
		for range 200 {
			at := 1 + r.Intn(len(revisions))
			text := mix(pool, revisions[at-1], 3)
			number := 0
			if !step("作る", func() (WriteResult, error) {
				res, err := p.send(p.who, ProposalInput{Tool: id, Revision: &at, Body: &text})
				if err == nil {
					number = res.Proposals[0].Number
				}
				return res, err
			}) {
				continue
			}
			run := func(who Principal, op string, body ...string) {
				doc := p.get(number)
				if len(body) > 0 {
					body[0] = mix(pool, doc.Body, 1)
				}
				step(op, func() (WriteResult, error) { return p.op(who, number, op, doc.Version, body...) })
			}
			run(p.who, "proposal-update", "")
			run(p.who, "proposal-rebase")
			run(p.who, "proposal-update", "")
			run(p.human, "proposal-accept")
		}
	}
	t.Logf("件数: %v", count)
	for _, what := range []string{"作る", "proposal-update", "proposal-rebase", "proposal-accept"} {
		if count[what] < 20 {
			t.Errorf("%s の通った数 = %d", what, count[what])
		}
	}
}

// readCounter は、道具の改訂の本文を読んだ回数を数える。
type readCounter struct{ revisions []int }

func (c *readCounter) TraceQueryStart(ctx context.Context, _ *pgx.Conn, data pgx.TraceQueryStartData) context.Context {
	if strings.HasPrefix(data.SQL, "SELECT body FROM record_revisions") && len(data.Args) == 3 {
		c.revisions = append(c.revisions, data.Args[2].(int))
	}
	return ctx
}

func (c *readCounter) TraceQueryEnd(context.Context, *pgx.Conn, pgx.TraceQueryEndData) {}

// 1 つの要求の候補が同じ元の改訂を指すとき、その本文は 1 度だけ読む。
func TestProposalCreateReadsEachBaseOnce(t *testing.T) {
	p := proposalStore(t)
	tool, body := p.tool(skill("a\n"))
	p.write(tool, swap(t, body, "一言。", "二言。"))
	p.write(tool, swap(t, body, "一言。", "三言。"))
	cfg, err := pgxpool.ParseConfig(p.s.Pool.Config().ConnString())
	if err != nil {
		t.Fatal(err)
	}
	reads := &readCounter{}
	cfg.ConnConfig.Tracer = reads
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	p.s = &Store{Pool: pool}
	in := []ProposalInput{}
	for i := range 6 {
		in = append(in, ProposalInput{Tool: tool, Revision: intp(1 + i%2), Body: str(swap(t, body, "\na\n", "\n"+strings.Repeat("a", i+2)+"\n"))})
	}
	res, err := p.send(p.who, in...)
	if err != nil || len(res.Proposals) != 6 {
		t.Fatalf("作った候補 = %+v %v", res, err)
	}
	slices.Sort(reads.revisions)
	if !slices.Equal(reads.revisions, []int{1, 2}) {
		t.Errorf("読んだ改訂 = %v", reads.revisions)
	}
	for i, made := range res.Proposals {
		// 改訂 2 が元なら、候補は説明も変えている
		want := []string{"ファイル " + fileA + " changed"}
		if i%2 == 1 {
			want = append([]string{"## 説明 changed"}, want...)
		}
		wantParts(t, "候補の触れた部分", p.get(made.Number).Check.Touched, want...)
	}
}

// 登録の JSON のエスケープを解くと秘密の形になる候補は作れず、直せない。前の改訂に既にある登録は、構成の固定した改訂どうしの重なりの断りに、
// 値を出さない (検査の結果は認証なしで読める)。
func TestSecretInRegistrationNotQuoted(t *testing.T) {
	p := proposalStore(t)
	secret := "ih_" + strings.Repeat("a", 43)
	row := func(timeout string) string {
		return `| PreToolUse | Bash | {"command":"node","args":["\u0069` + secret[1:] + `"],"timeout":` + timeout + "} |\n"
	}
	doc := func(id string, reg string) string {
		return oldTool(tdoc{id: id, name: "x" + id, typ: "hook", reg: reg, files: []core.ToolFile{{Path: ".claude/hooks/" + id + ".mjs", Body: "a\n"}}})
	}
	plain := `| PreToolUse | Bash | {"command":"node"} |` + "\n"
	p.old("tool", "T-0001", doc("T-0001", plain))
	number := p.propose("T-0001", 1, swap(t, doc("T-0001", plain), "一言。", "二言。"))
	bad := doc("T-0001", row("1")+row("2"))
	for name, f := range map[string]func() (WriteResult, error){
		"候補を作る": func() (WriteResult, error) {
			return p.send(p.who, ProposalInput{Tool: "T-0001", Revision: intp(1), Body: &bad})
		},
		"候補を直す": func() (WriteResult, error) { return p.op(p.who, number, "proposal-update", 1, bad) },
		"道具の全文の更新": func() (WriteResult, error) {
			base, gen := readBase(t, p.s)
			return update(p.s, p.human, "T-0001", bad, base, gen)
		},
	} {
		e := p.refused(name, 422, "check_failed", f)
		if lines, ok := e.Details.([]string); !ok || len(lines) != 1 || !strings.HasSuffix(lines[0], ": 秘密らしい文字列 (token か鍵の形) がある") {
			t.Errorf("%s: 詳細 = %q", name, e.Details)
		}
	}

	insertOld(t, poolExec{t, p.s}, "tool", "T-0002", "two", doc("T-0002", row("1")))
	insertOld(t, poolExec{t, p.s}, "tool", "T-0003", "three", doc("T-0003", row("2")), doc("T-0003", plain))
	insertOld(t, poolExec{t, p.s}, "kit", "K-0001", "issuehub", oldKit("K-0001", "issuehub", krow("T-0002", 1), krow("T-0003", 1)))
	made := p.propose("T-0003", 2, swap(t, doc("T-0003", plain), "一言。", "二言。"))
	check, err := json.Marshal(p.get(made).Check)
	if err != nil || !strings.Contains(string(check), "入れる道具の登録が重なる: フック PreToolUse Bash (秘密らしい文字列があるので出さない) (T-0002 と T-0003)") {
		t.Errorf("検査の結果 = %s %v", check, err)
	}
	e := p.refusedOp("重なる候補を採る", 422, "check_failed", p.human, made, "proposal-accept")
	if all := string(check) + e.Message + strings.Join(e.Details.([]string), "\n"); strings.Contains(all, secret) {
		t.Errorf("理由に値が写る: %s", all)
	}
	var stored string
	if err := p.s.Pool.QueryRow(ctx, "SELECT coalesce(string_agg(check_result::text || body, ''), '') FROM tool_proposals").Scan(&stored); err != nil || strings.Contains(stored, secret) {
		t.Errorf("候補の行に値が残った %v", err)
	}
}
