package core

import (
	"strings"
)

// 記録を題名だけで作るときの本文 (`<plans|audits|flows> new` の --from を省いた形) と、作るときにサーバが入れる 作成日時。

// NewPlanText は題名だけの Plan (計画行は 作成中・コード行 1 本・検証は決めるまでスキップ)。
func NewPlanText(title, createdAt string) string {
	return strings.Join([]string{
		"# Plan: " + oneLine(title),
		"",
		"| 項目 | 値 |",
		"|---|---|",
		"| 優先度 |  |",
		"| 作成日時 | " + createdAt + " |",
		"",
		lineageHeading,
		"",
		lineageTableHead[0],
		lineageTableHead[1],
		"",
		"## 目的",
		"",
		oneLine(title),
		"",
		"## 判断ログ",
		"",
		"| 日付 | 判断 | 理由 |",
		"|---|---|---|",
		"",
		"## 進捗",
		"",
		"| 種類 | ID | 内容 | 状態 | 参照 |",
		"|---|---|---|---|---|",
		"| 計画 | 計画 | 計画レビュー | 作成中 | — |",
		"| PR | PR 1 | " + escCell(oneLine(title)) + " | 未着手 | — |",
		"| 検証 | 検証 1 | 検証 | スキップ | 検証は Plan を書くときに決める |",
		"",
	}, "\n")
}

// NewAuditText は題名だけの Audit。
func NewAuditText(title, createdAt string) string {
	return strings.Join([]string{
		"# " + oneLine(title),
		"",
		"| 項目 | 値 |",
		"|---|---|",
		"| 作成日時 | " + createdAt + " |",
		"",
		lineageHeading,
		"",
		lineageTableHead[0],
		lineageTableHead[1],
		"",
		"## 結果",
		"",
	}, "\n")
}

// SetTitle は H1 の題名を書き換える (Plan は `# Plan: <題名>`、起票とフローは `# <ID>: <題名>`、ほかは `# <題名>`)。H1 が無ければ先頭に足す。
func SetTitle(kind Kind, text, id, title string) string {
	var h1 string
	switch kind {
	case KindPlan:
		h1 = "# Plan: " + oneLine(title)
	case KindIssue, KindFlow:
		h1 = "# " + id + ": " + oneLine(title)
	default:
		h1 = "# " + oneLine(title)
	}
	eol, lines := splitLines(text)
	marks := fenceMarks(lines)
	for i, l := range lines {
		if marks[i] == FenceNone && strings.HasPrefix(l, "# ") {
			lines[i] = h1
			return strings.Join(lines, eol)
		}
	}
	return h1 + eol + eol + text
}

// EnsureCreatedAt は、ヘッダ表があって 作成日時 の行が無ければ createdAt で足す (作る記録の 作成日時 はサーバが入れる)。
func EnsureCreatedAt(text, createdAt string) string {
	if _, ok := HeaderValue(text, "作成日時"); ok {
		return text
	}
	next, err := setHeaderField(text, "作成日時", createdAt)
	if err != nil {
		return text
	}
	return next
}
