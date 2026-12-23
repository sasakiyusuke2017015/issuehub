package core

import (
	"errors"
	"strings"
	"testing"
)

// 操作の口が道具と構成の文書を書き換える関数: 指定の行だけを変え、ほかの行 (改行の種類・備考・節の外の本文) を残す。

const opsKit = "# K-0001: issuehub\n\n| 項目 | 値 |\n|---|---|\n| 入れ先 | issuehub |\n| 作成日時 | 2026-12-23 10:00 |\n\n" +
	"## 値\n\n| 名前 | 値 |\n|---|---|\n| ROOT | a \\| b |\n| EMPTY |  |\n\n" +
	"## 道具\n\n前置き。\n\n| 道具 | 改訂 | 入れた日 | 備考 |\n|---|---|---|---|\n| T-0001 | 1 | 2026-12-01 | 理由 \\| x |\n| T-0002 | 3 | 2026-12-02 |  |\n\n後の段落。\n"

func edited(t *testing.T, what string, got string, err error, was, want string) {
	t.Helper()
	if err != nil {
		t.Errorf("%s: %v", what, err)
		return
	}
	expect := strings.Replace(opsKit, was, want, 1)
	if expect == opsKit {
		t.Fatalf("%s: 期待が元と同じ", what)
	}
	if got != expect {
		t.Errorf("%s:\n%s\n--- 期待\n%s", what, got, expect)
	}
}

func TestKitRowOps(t *testing.T) {
	last := "| T-0002 | 3 | 2026-12-02 |  |\n"
	got, err := AddKitRow(opsKit, "T-0003", 2, "2026-12-23")
	edited(t, "足す", got, err, last, last+"| T-0003 | 2 | 2026-12-23 |  |\n")
	got, err = PinKitRow(opsKit, "T-0001", 5)
	edited(t, "改訂を変える", got, err, "| T-0001 | 1 |", "| T-0001 | 5 |")
	got, err = PinKitRow(opsKit, "T-0002", 5)
	edited(t, "備考の空の行の改訂を変える", got, err, "| T-0002 | 3 |", "| T-0002 | 5 |")
	got, err = RemoveKitRow(opsKit, "T-0001")
	edited(t, "外す", got, err, "| T-0001 | 1 | 2026-12-01 | 理由 \\| x |\n", "")
	got, err = SetKitValue(opsKit, "ROOT", "c|d")
	edited(t, "値を変える", got, err, "| ROOT | a \\| b |", "| ROOT | c\\|d |")
	got, err = SetKitValue(opsKit, "EMPTY", "x")
	edited(t, "空の値を変える", got, err, "| EMPTY |  |", "| EMPTY | x |")
	got, err = SetKitValue(opsKit, "NEW", "")
	edited(t, "値を足す", got, err, "| EMPTY |  |\n", "| EMPTY |  |\n| NEW |  |\n")

	var nf *NotFoundError
	if _, err := PinKitRow(opsKit, "T-0009", 1); !errors.As(err, &nf) {
		t.Errorf("無い行の改訂 = %v", err)
	}
	if _, err := RemoveKitRow(opsKit, "T-0009"); !errors.As(err, &nf) {
		t.Errorf("無い行を外す = %v", err)
	}
	var oe *OpError
	for _, v := range []string{"a\nb", "a\rb", "a\x00b", "a\tb", " a", "a ", "\u3000a", "a\u2028b", "a\u0085b"} {
		if _, err := SetKitValue(opsKit, "ROOT", v); !errors.As(err, &oe) {
			t.Errorf("値 %q = %v", v, err)
		}
	}
	for _, n := range []string{"", "root", "A-B", "1A", "A B"} {
		if _, err := SetKitValue(opsKit, n, "x"); !errors.As(err, &oe) {
			t.Errorf("名前 %q = %v", n, err)
		}
	}
	// 値は書いたとおりに読み戻せる
	for _, v := range []string{"", `a\|b`, `\`, `C:\x\`, "日本語 | と\\", "`x`"} {
		text, err := SetKitValue(opsKit, "ROOT", v)
		if err != nil {
			t.Errorf("値 %q: %v", v, err)
			continue
		}
		if k, errs := ParseKit("K-0001", text); len(errs) > 0 || k.Values[0].Value != v {
			t.Errorf("値 %q → %+v %v", v, k.Values, errs)
		}
	}
}

// 節や表の無い構成には作って足す。改行の種類は本文に合わせる。
func TestKitOpsMakeSections(t *testing.T) {
	bare, err := NewKitText("K-0001", "issuehub")
	if err != nil {
		t.Fatal(err)
	}
	bare += "| 作成日時 | 2026-12-23 10:00 |\n"
	if k, errs := ParseKit("K-0001", bare); len(errs) > 0 || k.Target != "issuehub" || k.CreatedAt != "2026-12-23 10:00" {
		t.Fatalf("新しい構成 = %+v %v\n%s", k, errs, bare)
	}
	for name, text := range map[string]string{
		"節が無い":        bare,
		"末尾に改行が無い":    strings.TrimRight(bare, "\n"),
		"CRLF":        strings.ReplaceAll(bare, "\n", "\r\n"),
		"見出しだけ":       bare + "\n## 道具\n\n## 値\n",
		"表の代わりに段落":    bare + "\n## 値\nまだ無い\n\n## 道具\nまだ無い\n",
		"見出しだけで終わる":   bare + "\n## 道具",
		"閉じていないフェンス":  bare + "\n```\n## 道具\n\n",
		"フェンスの頭で終わる":  bare + "\n前置き。\n\n~~~",
		"ヘッダ表がフェンスの中": strings.Replace(bare, "\n\n", "\n\n```\n", 1),
		// 改行の無い最後の行が CR で終わると、後ろに LF を足したときに初めてフェンスの行と読まれる
		"CR で終わるフェンスの終わり":           bare + "\n```\n中\n```\r",
		"CR で終わるフェンスの頭":             bare + "\n```\r",
		"CRLF の本文の、CR で終わるフェンスの終わり": strings.ReplaceAll(bare, "\n", "\r\n") + "\r\n```\r\n中\r\n```\r",
		"CRLF の本文の、CR で終わるフェンスの頭":   strings.ReplaceAll(bare, "\n", "\r\n") + "\r\n```\r",
	} {
		out, err := AddKitRow(text, "T-0001", 1, "2026-12-23")
		if err == nil {
			out, err = SetKitValue(out, "ROOT", "x")
		}
		if err == nil {
			out, err = AddKitRow(out, "T-0002", 2, "2026-12-23")
		}
		k, errs := ParseKit("K-0001", out)
		if err != nil || len(errs) > 0 || len(k.Rows) != 2 || len(k.Values) != 1 || k.Rows[1] != (KitRow{"T-0002", 2, "2026-12-23", ""}) {
			t.Errorf("%s = %+v %v %v\n%s", name, k, errs, err, out)
		}
		if name == "CRLF" && strings.Count(out, "\n") != strings.Count(out, "\r\n") {
			t.Errorf("CRLF の本文に LF が混ざる: %q", out)
		}
	}
	var oe *OpError
	for _, target := range []string{"", "a\nb", " a"} {
		if _, err := NewKitText("K-0001", target); !errors.As(err, &oe) {
			t.Errorf("入れ先 %q = %v", target, err)
		}
	}
	// 閉じていないフェンスで終わる本文は、フェンスを閉じてから足す
	if out, err := AddKitRow(bare+"\n~~~~ x\n中\n", "T-0001", 1, "2026-12-23"); err != nil || out != bare+"\n~~~~ x\n中\n~~~~\n\n## 道具\n\n| 道具 | 改訂 | 入れた日 | 備考 |\n|---|---|---|---|\n| T-0001 | 1 | 2026-12-23 |  |\n" {
		t.Errorf("閉じていないフェンス = %v\n%s", err, out)
	}
	// 表の見出しが違う・足した行が書いたとおりに読めないときは書き換えない
	if out, err := AddKitRow(bare+"\n## 道具\n\n| 道具 | 版 |\n|---|---|\n", "T-0001", 1, "2026-12-23"); !errors.As(err, &oe) {
		t.Errorf("見出しが違う = %v\n%s", err, out)
	}
	if out, err := AddKitRow(bare, "T-0001", 1, "2026-12-23\n"); !errors.As(err, &oe) {
		t.Errorf("改行の入った日付 = %v\n%s", err, out)
	}
}

func TestSetToolFields(t *testing.T) {
	text := "# T-0001: x\n\n| 項目 | 値 |\n|---|---|\n| 種類 | command |\n| 状態 | 候補 |\n| 範囲 | プロジェクト限定: a |\n\n## 説明\n\n| 状態 | 候補 |\n"
	if got, err := SetToolState(text, ToolAdopted); err != nil || got != strings.Replace(text, "| 状態 | 候補 |", "| 状態 | 採用 |", 1) {
		t.Errorf("状態 = %v\n%s", err, got)
	}
	if got, err := SetToolScope(text, ScopeShared); err != nil || got != strings.Replace(text, "プロジェクト限定: a", "共通", 1) {
		t.Errorf("範囲 = %v\n%s", err, got)
	}
	var oe *OpError
	for _, v := range []string{"", "保留", "採用 "} {
		if _, err := SetToolState(text, v); !errors.As(err, &oe) {
			t.Errorf("状態 %q = %v", v, err)
		}
	}
	for _, v := range []string{"", "限定", "プロジェクト限定:", "プロジェクト限定: a\nb"} {
		if _, err := SetToolScope(text, v); !errors.As(err, &oe) {
			t.Errorf("範囲 %q = %v", v, err)
		}
	}
}

// 読んだ値が今と同じなら、行の字面が違っても本文をそのまま返す。範囲は人の門と同じ読み方で比べ、書けない文字は同じ値でも断る。
func TestSameValueKeepsText(t *testing.T) {
	tool := "# T-0001: x\n\n| 項目 | 値 |\n|---|---|\n|状態|  候補 |\n| 範囲 |プロジェクト限定:a|\n"
	kit := strings.NewReplacer("| T-0001 | 1 | 2026-12-01 | 理由 \\| x |", "|T-0001| 01 |2026-12-01|理由 \\| x|", "| ROOT | a \\| b |", "|ROOT|a \\| b|", "| EMPTY |  |", "|EMPTY||").Replace(opsKit)
	same := func(what, text, got string, err error) {
		t.Helper()
		if err != nil || got != text {
			t.Errorf("%s = %v\n%s", what, err, got)
		}
	}
	got, err := SetToolState(tool, ToolCandidate)
	same("状態", tool, got, err)
	for _, v := range []string{"プロジェクト限定:a", "プロジェクト限定: a", "プロジェクト限定:  a"} {
		got, err = SetToolScope(tool, v)
		same("範囲 "+v, tool, got, err)
	}
	got, err = PinKitRow(kit, "T-0001", 1)
	same("改訂", kit, got, err)
	got, err = SetKitValue(kit, "ROOT", "a | b")
	same("値", kit, got, err)
	got, err = SetKitValue(kit, "EMPTY", "")
	same("空の値", kit, got, err)
	// 読まない余りのセルがある行も同じ
	wide := strings.NewReplacer("|T-0001| 01 |2026-12-01|理由 \\| x|", "|T-0001| 01 |2026-12-01|理由|余り|", "|ROOT|a \\| b|", "|ROOT|a \\| b|余り|").Replace(kit)
	if strings.Count(wide, "余り") != 2 {
		t.Fatalf("余りのセルが無い:\n%s", wide)
	}
	got, err = PinKitRow(wide, "T-0001", 1)
	same("余りのセルのある行の改訂", wide, got, err)
	got, err = SetKitValue(wide, "ROOT", "a | b")
	same("余りのセルのある行の値", wide, got, err)

	var oe *OpError
	for _, v := range []string{"プロジェクト限定: a ", "プロジェクト限定:\ta", "プロジェクト限定: a\n"} {
		if _, err := SetToolScope(tool, v); !errors.As(err, &oe) {
			t.Errorf("範囲 %q = %v", v, err)
		}
	}
	// 名前が違うだけの行・値の違いは書き換える
	if got, err := SetToolScope(tool, "プロジェクト限定: ab"); err != nil || !strings.Contains(got, "| 範囲 | プロジェクト限定: ab |") {
		t.Errorf("違う範囲 = %v\n%s", err, got)
	}
	if got, err := PinKitRow(kit, "T-0001", 10); err != nil || !strings.Contains(got, "| T-0001 | 10 |") {
		t.Errorf("違う改訂 = %v\n%s", err, got)
	}
}

// ヘッダ表の見出しの行が `状態`・`範囲` で始まる文書でも、読んでいるデータの行だけを書き換え、見出しと仕切りの行・同じ行の
// 余りのセルを残す。
func TestSetToolFieldsWritesTheReadRow(t *testing.T) {
	for _, head := range []string{"| 状態 | 採用 |", "| 状態 | 値 |", "| 範囲 | 共通 |", "| 範囲 | 値 |", "|---|---|"} {
		for _, end := range []string{"\n", "\r\n"} {
			text := strings.ReplaceAll("# T-0001: x\n\n"+head+"\n| :--- | ---: |\n| 状態 | 試用 | 余り |\n| 範囲 | プロジェクト限定: a |\n", "\n", end)
			for _, c := range []struct {
				set              func(string, string) (string, error)
				value, was, want string
			}{
				{SetToolState, ToolAdopted, "| 状態 | 試用 | 余り |", "| 状態 | 採用 | 余り |"},
				{SetToolScope, `プロジェクト限定: a|b\`, "| 範囲 | プロジェクト限定: a |", `| 範囲 | プロジェクト限定: a\|b\ |`},
				{SetToolState, ToolTrial, "", ""},
				{SetToolScope, "プロジェクト限定:a", "", ""},
			} {
				if got, err := c.set(text, c.value); err != nil || got != strings.Replace(text, c.was, c.want, 1) {
					t.Errorf("見出し %q を %q に = %v\n%s", head, c.value, err, got)
				}
			}
		}
	}
	// 読む行が 1 つに決まらなければ書かない
	var oe *OpError
	for _, text := range []string{
		"# T-0001: x\n",
		"# T-0001: x\n\n| 状態 | 試用 |\n|---|---|\n| 種類 | rule |\n",
		"# T-0001: x\n\n| 項目 | 値 |\n|---|---|\n| 状態 |\n",
		"# T-0001: x\n\n| 項目 | 値 |\n|---|---|\n| 状態 | 試用 |\n| 状態 | 採用 |\n",
	} {
		if got, err := SetToolState(text, ToolAdopted); !errors.As(err, &oe) {
			t.Errorf("%q = %v\n%s", text, err, got)
		}
	}
}

// 余りのセルは、値を変えても残す。
func TestKitOpsKeepExtraCells(t *testing.T) {
	wide := strings.NewReplacer("| ROOT | a \\| b |", "| ROOT | a \\| b | 余り |", "| T-0001 | 1 | 2026-12-01 | 理由 \\| x |", "| T-0001 | 1 | 2026-12-01 | 理由 \\| x | 余り |").Replace(opsKit)
	if got, err := SetKitValue(wide, "ROOT", "c"); err != nil || got != strings.Replace(wide, "| ROOT | a \\| b |", "| ROOT | c |", 1) {
		t.Errorf("値 = %v\n%s", err, got)
	}
	if got, err := PinKitRow(wide, "T-0001", 5); err != nil || got != strings.Replace(wide, "| T-0001 | 1 |", "| T-0001 | 5 |", 1) {
		t.Errorf("改訂 = %v\n%s", err, got)
	}
}
