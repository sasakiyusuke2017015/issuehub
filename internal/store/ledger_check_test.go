package store

import (
	"crypto/sha256"
	"encoding/hex"
	"slices"
	"strconv"
	"strings"
	"testing"

	"issuehub/core"
	"issuehub/internal/db"
	"issuehub/internal/dbtest"
)

// 前の版で保存した台帳 (P-0001 の「検証台帳の行」の「前の版で保存した台帳」): 前の版の読み (フェンスの中の行と台帳の表の外の
// 行も台帳の行) で受けた台帳と導出の表を、検査を通さずに直接入れたプロジェクトで、projects check と書き込みと取り込み直しを見る。

const (
	lcHeader   = "| ID | 内容 | 担当 | 期限 / トリガー | 状態 | 実施記録 |\n|---|---|---|---|---|---|\n"
	lcV001     = "| V-001 | 共有の検証 | sasaki | 2026-12-31 | 未 | |\n"
	lcV002     = "| V-002 | 閉じた検証 | sasaki | 2026-11-30 | 済み | 2026-11-30 sasaki |\n"
	lcV003     = "| V-003 | 参照される検証 | sasaki | 2026-12-31 | 未 | |\n"
	lcV004     = "| V-004 | 参照の無い検証 | sasaki | 2026-12-31 | 未 | |\n"
	lcSteps    = "\n## 手順\n\n### V-001\n\n- [ ] 開く → 出る\n"
	lcOutside  = "台帳の表（見出し | ID | 内容 | 担当 | 期限 / トリガー | 状態 | 実施記録 |）の外の行は台帳の行として読まない（Archive に移した行は、台帳の見出しの行の下に置く）"
	lcPlanRow  = "| 検証 | 検証 1 | 手元で確かめる | 未 | sasaki・2026-12-31 |\n"
	lcPlanRefs = lcPlanRow + "| 検証 | 検証 2 | 共有の検証 | 未 | V-003 |\n"
)

// lcInput は testdata の記録の集まりの台帳を ledger に替え、P-0001 に V-003 を参照する検証行を足したもの。
func lcInput(t *testing.T, ledger string) (core.Input, string) {
	t.Helper()
	in, _, sha := sample(t)
	for i, r := range in.Records {
		switch {
		case r.Kind == core.KindLedger:
			in.Records[i].Text = ledger
		case r.ID == "P-0001":
			if !strings.Contains(r.Text, lcPlanRow) {
				t.Fatalf("P-0001 に検証 1 の行が無い")
			}
			in.Records[i].Text = strings.Replace(r.Text, lcPlanRow, lcPlanRefs, 1)
		}
	}
	return in, sha
}

// lcStores は migration を流した DB に繋いだ 2 つの Store (直接入れた後は、メモリのモデルを持たない 2 つ目で読む)。
func lcStores(t *testing.T) (*Store, *Store) {
	t.Helper()
	url := dbtest.URL(t)
	if _, err := db.Migrate(ctx, db.MigrateOptions{DatabaseURL: url, BackupDir: t.TempDir()}); err != nil {
		t.Fatal(err)
	}
	open := func() *Store {
		s, err := Open(ctx, url)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(s.Close)
		return s
	}
	return open(), open()
}

// putOldLedger は台帳の今の改訂と derived の本文を old にし、ledger_rows を前の版の読みの rows にする (検査を通さない)。
func putOldLedger(t *testing.T, s *Store, project, old string, rows []string) {
	t.Helper()
	sum := sha256.Sum256([]byte(old))
	for _, q := range []struct {
		sql  string
		args []any
	}{
		{`UPDATE record_revisions v SET body = $3, sha256 = $4 FROM records r
			WHERE v.project = $1 AND v.record_id = $2 AND r.project = v.project AND r.id = v.record_id AND v.revision = r.current_revision`, []any{project, ledgerID, old, hex.EncodeToString(sum[:])}},
		{"UPDATE derived SET body = $3 WHERE project = $1 AND record_id = $2", []any{project, ledgerID, old}},
		{"DELETE FROM ledger_rows WHERE project = $1 AND record_id = $2", []any{project, ledgerID}},
	} {
		if tag, err := s.Pool.Exec(ctx, q.sql, q.args...); err != nil || tag.RowsAffected() == 0 && !strings.HasPrefix(q.sql, "DELETE") {
			t.Fatalf("%s: %v (%v)", q.sql, err, tag)
		}
	}
	for i, id := range rows {
		if _, err := s.Pool.Exec(ctx, `INSERT INTO ledger_rows (project, record_id, ord, row_id, body, owner, due, state, record)
			VALUES ($1, $2, $3, $4, '', '', '', '未', '')`, project, ledgerID, i, id); err != nil {
			t.Fatal(err)
		}
	}
}

func ledgerRowIDs(t *testing.T, s *Store, project string) []string {
	t.Helper()
	rows, err := s.Pool.Query(ctx, "SELECT row_id FROM ledger_rows WHERE project = $1 AND record_id = $2 ORDER BY ord", project, ledgerID)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	out := []string{}
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			t.Fatal(err)
		}
		out = append(out, id)
	}
	return out
}

// derivedSnapshot は書かないことを確かめるための、版と台帳の改訂と導出の表の写し。
func derivedSnapshot(t *testing.T, s *Store, project string) string {
	t.Helper()
	var v int64
	var rev, body, derived string
	if err := s.Pool.QueryRow(ctx, `SELECT p.version, r.current_revision::text, v.body, d.body FROM projects p
		JOIN records r ON r.project = p.id AND r.id = $2
		JOIN record_revisions v ON v.project = r.project AND v.record_id = r.id AND v.revision = r.current_revision
		JOIN derived d ON d.project = r.project AND d.record_id = r.id WHERE p.id = $1`, project, ledgerID).Scan(&v, &rev, &body, &derived); err != nil {
		t.Fatal(err)
	}
	return strings.Join(append([]string{rev, body, derived, strconv.FormatInt(v, 10)}, ledgerRowIDs(t, s, project)...), "\x00")
}

// (10) 表の外の行 (V-002)・フェンスの中にだけあって参照される行 (V-003)・フェンスの中にだけあって参照も手順の見出しも無い行 (V-004)。
func TestOldLedgerCheckAndReimport(t *testing.T) {
	s, fresh := lcStores(t)
	valid := "# 検証台帳\n\n" + lcHeader + lcV001 + lcV002 + lcV003 + lcV004 + lcSteps
	in, sha := lcInput(t, valid)
	if _, err := s.Import(ctx, ProjectSpec{ID: "sample"}, in, sha); err != nil {
		t.Fatal(err)
	}
	old := "# 検証台帳\n\n" + lcHeader + lcV001 + "\n## Archive\n\n" + lcV002 + "\n```\n" + lcV003 + lcV004 + "```\n" + lcSteps
	putOldLedger(t, s, "sample", old, []string{"V-001", "V-002", "V-003", "V-004"})

	before := derivedSnapshot(t, fresh, "sample")
	res, err := fresh.CheckProject(ctx, "sample")
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Errors) != 2 || !slices.Contains(res.Errors, "検証台帳 V-002: "+lcOutside) ||
		!slices.ContainsFunc(res.Errors, func(e string) bool { return strings.Contains(e, "台帳に無い") && strings.HasSuffix(e, "V-003") }) {
		t.Fatalf("検査の誤り: %q", res.Errors)
	}
	if slices.ContainsFunc(res.Errors, func(e string) bool { return strings.Contains(e, "V-004") }) {
		t.Errorf("参照の無いフェンスの中の V-004 が誤りに出た: %q", res.Errors)
	}
	if after := derivedSnapshot(t, fresh, "sample"); after != before {
		t.Errorf("projects check が書いた")
	}
	// serve の起動の Warm も同じ入力で検査し、誤りの数を渡す (何も書かない)
	warmed := map[string]int{}
	if err := fresh.Warm(ctx, func(project string, n int) { warmed[project] = n }); err != nil || warmed["sample"] != 2 {
		t.Errorf("Warm の誤りの数: %v %v", warmed, err)
	}
	if after := derivedSnapshot(t, fresh, "sample"); after != before {
		t.Errorf("Warm が書いた")
	}

	who, _ := writerOf(t, fresh, "sample")
	if _, err := fresh.Op(ctx, "sample", "I-0001", "priority", meta(who), OpInput{Priority: str("P1")}); storeError(t, err).Code != "check_failed" {
		t.Errorf("台帳と関係の無い書き込み: %v", err)
	}
	for _, c := range []struct {
		op string
		in OpInput
	}{
		{"row", OpInput{Row: "V-002", State: "未"}},
		{"skip", OpInput{Row: "V-002", Reason: "要らない"}},
		{"due", OpInput{Row: "V-002", Due: "2027-01-31"}},
	} {
		if _, err := fresh.Op(ctx, "sample", ledgerID, c.op, meta(who), c.in); storeError(t, err).Status != 404 {
			t.Errorf("V-002 の %s: %v", c.op, err)
		}
	}
	if after := derivedSnapshot(t, fresh, "sample"); after != before {
		t.Errorf("断った書き込みが書いた")
	}

	// 台帳を直して (V-002 の上に台帳の見出しの行を足し、V-003 をフェンスの外の台帳の表へ移し、V-004 はフェンスの中に置いたまま) 取り込み直す
	fixed := "# 検証台帳\n\n" + lcHeader + lcV001 + lcV003 + "\n## Archive\n\n" + lcHeader + lcV002 + "\n```\n" + lcV004 + "```\n" + lcSteps
	if err := fresh.DropProject(ctx, "sample", "sample"); err != nil {
		t.Fatal(err)
	}
	in, sha = lcInput(t, fixed)
	if _, err := fresh.Import(ctx, ProjectSpec{ID: "sample"}, in, sha); err != nil {
		t.Fatal(err)
	}
	if res, err := fresh.CheckProject(ctx, "sample"); err != nil || len(res.Errors) != 0 {
		t.Fatalf("取り込み直した後の検査: %v %q", err, res.Errors)
	}
	if got := ledgerRowIDs(t, fresh, "sample"); !slices.Equal(got, []string{"V-001", "V-003", "V-002"}) {
		t.Errorf("取り込み直した後の ledger_rows: %v", got)
	}
}

// 検査が初めから 0 件のプロジェクトでも、前の版で導いた ledger_rows (参照の無いフェンスの中の V-004) が残り、取り込み直すと消える。
func TestOldLedgerRowsWithoutCheckErrors(t *testing.T) {
	s, fresh := lcStores(t)
	text := "# 検証台帳\n\n" + lcHeader + lcV001 + lcV002 + lcV003 + "\n```\n" + lcV004 + "```\n" + lcSteps
	in, sha := lcInput(t, text)
	if _, err := s.Import(ctx, ProjectSpec{ID: "sample"}, in, sha); err != nil {
		t.Fatal(err)
	}
	putOldLedger(t, s, "sample", text, []string{"V-001", "V-002", "V-003", "V-004"})
	if res, err := fresh.CheckProject(ctx, "sample"); err != nil || len(res.Errors) != 0 {
		t.Fatalf("検査: %v %q", err, res.Errors)
	}
	if got := ledgerRowIDs(t, fresh, "sample"); !slices.Equal(got, []string{"V-001", "V-002", "V-003", "V-004"}) {
		t.Fatalf("前の版の ledger_rows: %v", got)
	}
	if err := fresh.DropProject(ctx, "sample", "sample"); err != nil {
		t.Fatal(err)
	}
	if _, err := fresh.Import(ctx, ProjectSpec{ID: "sample"}, in, sha); err != nil {
		t.Fatal(err)
	}
	if got := ledgerRowIDs(t, fresh, "sample"); !slices.Equal(got, []string{"V-001", "V-002", "V-003"}) {
		t.Errorf("取り込み直した後の ledger_rows: %v", got)
	}
}

// 台帳の表の外の行を持つ台帳の取り込みは check_failed で断られ、プロジェクトを作らない。
func TestImportRefusesOutsideLedgerRows(t *testing.T) {
	s := newStore(t)
	in, sha := lcInput(t, "# 検証台帳\n\n"+lcHeader+lcV001+lcV003+"\n## Archive\n\n"+lcV002+lcSteps)
	_, err := s.Import(ctx, ProjectSpec{ID: "sample"}, in, sha)
	e := storeError(t, err)
	lines, _ := e.Details.([]string)
	if e.Code != "check_failed" || !slices.Contains(lines, "検証台帳 V-002: "+lcOutside) {
		t.Fatalf("取り込み: %+v", e)
	}
	if _, err := s.CheckProject(ctx, "sample"); !IsNotFound(err) {
		t.Errorf("プロジェクトが作られた: %v", err)
	}
}
