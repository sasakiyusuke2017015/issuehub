package api

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"

	"issuehub/internal/store"
)

// 検査を通る台帳 (V-001 の行に実施記録の列が無く、手順が 1 つ残る) で最後の手順を OK にすると、昇格が書く列が無いので、
// REST は 422 check_failed (行 ID と足りない列を details に)・MCP は同じ code の道具の誤りで、版も台帳の本文も変えない。
// 列を足した後は同じ操作で 済み に上げる。
func TestStepPromotionOnShortLedgerRowIs422(t *testing.T) {
	e := newRoutes(t, store.ProjectSpec{ID: "sample"})
	token := e.token(t, "sample", "write")
	post := func(path string, body any) (int, map[string]any) {
		t.Helper()
		b, _ := json.Marshal(body)
		req, _ := http.NewRequest("POST", e.srv.URL+path, strings.NewReader(string(b)))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+token)
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		raw, _ := io.ReadAll(res.Body)
		out := map[string]any{}
		json.Unmarshal(raw, &out)
		return res.StatusCode, out
	}
	ledger := func() string {
		t.Helper()
		doc, err := e.st.GetRecord(t.Context(), "sample", "V", 0)
		if err != nil {
			t.Fatal(err)
		}
		return doc.Body
	}
	short := "# 検証台帳\n\n| ID | 内容 | 担当 | 期限 / トリガー | 状態 | 実施記録 |\n|---|---|---|---|---|---|\n| V-001 | 動作確認 | 担当 | 2026-12-31 | 未 |\n\n## 手順\n\n### V-001\n\n- [ ] 開く → 出る\n"
	if status, out := post("/api/v1/projects/sample/changesets", map[string]any{"changes": []map[string]any{{"op": "update", "id": "V", "body": short}}}); status != 201 {
		t.Fatalf("列の足りない台帳を入れられない (検査を通る形のはず): %d %v", status, out)
	}
	v, before := e.version(t, "sample"), ledger()
	want := "検証台帳 V-001: 手順がすべて OK なので 済み に上げるが、実施記録の列 (6 列目) が無い (行に列を足す)"
	status, out := post("/api/v1/projects/sample/records/V/ops/step", map[string]any{"row": "V-001", "no": 1, "mark": "ok"})
	if details, _ := json.Marshal(out["details"]); status != 422 || out["code"] != "check_failed" || !strings.Contains(string(details), want) {
		t.Errorf("REST: %d %v", status, out)
	}
	r := e.call(t, token, "check_step", map[string]any{"project": "sample", "id": "V", "row": "V-001", "no": 1, "mark": "ok"})
	if toolCode(r) != "check_failed" || r.Result.StructuredContent["status"] != float64(422) || !strings.Contains(r.raw, want) {
		t.Errorf("MCP: %s", r.raw)
	}
	if e.version(t, "sample") != v || ledger() != before {
		t.Fatalf("断った操作で版か台帳が変わった: %d → %d\n%s", v, e.version(t, "sample"), ledger())
	}
	full := strings.Replace(short, "| 未 |\n", "| 未 | |\n", 1)
	if status, out := post("/api/v1/projects/sample/changesets", map[string]any{"changes": []map[string]any{{"op": "update", "id": "V", "body": full}}}); status != 201 {
		t.Fatalf("列を足した台帳: %d %v", status, out)
	}
	if status, out := post("/api/v1/projects/sample/records/V/ops/step", map[string]any{"row": "V-001", "no": 1, "mark": "ok"}); status != 201 {
		t.Fatalf("列のある行の step: %d %v", status, out)
	}
	if got := ledger(); !strings.Contains(got, "| V-001 | 動作確認 | 担当 | 2026-12-31 | 済み | ") || !strings.Contains(got, " 手順で確認 |") {
		t.Errorf("列のある行を上げていない:\n%s", got)
	}
}
