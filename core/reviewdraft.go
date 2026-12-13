package core

import (
	"regexp"
	"strconv"
	"strings"
)

// Review の対象版と、作るときに固定する項目 (対象・対象版・比較元・関連 PR)。

var revisionTargetRe = regexp.MustCompile(`^([PA]-\d{4,})@([1-9]\d{0,8})$`)

// RevisionTarget は計画レビューの対象版 `<ID>@<改訂>` を読む。
func RevisionTarget(v string) (id string, revision int, ok bool) {
	m := revisionTargetRe.FindStringSubmatch(v)
	if m == nil {
		return "", 0, false
	}
	n, _ := strconv.Atoi(m[2])
	return m[1], n, true
}

// IsCommitSHA は 40 桁の 16 進 (コードレビューの対象版・比較元)。
func IsCommitSHA(v string) bool { return targetVersionRe.MatchString(v) }

// ReviewFixed は Review を作った後に変えられない項目。
type ReviewFixed struct {
	Target, TargetVersion, BaseSHA, PR string
}

// ReviewFixedOf は Review の本文から固定の項目を読む (無い項目は空)。
func ReviewFixedOf(text string) ReviewFixed {
	r := ParseReview("", "", text)
	h := ParsePlan(text, "").Header
	f := ReviewFixed{Target: r.Target, BaseSHA: targetVersionOf(h["比較元"]), PR: jsTrim(h["関連 PR"])}
	if r.TargetVersion != nil {
		f.TargetVersion = *r.TargetVersion
	}
	return f
}

// HasVerdict は Review に判定が入っているか (下書きでない)。
func HasVerdict(text string) bool { return ParseVerdict(text) != "" }

// ReviewDraftFields は `reviews new` が下書きに入れる値。
type ReviewDraftFields struct {
	Title         string
	Created       string
	Target        string // 系譜の 対象 (空なら行を書かない)
	TargetVersion string
	BaseSHA       string
	PR            string
}

// ReviewDraft は下書きの Review を作る。base が空ならテンプレートの形で作り、あれば base のヘッダと系譜の 対象 を f の値で書き直す。
func ReviewDraft(base string, f ReviewDraftFields) (string, error) {
	text := base
	if strings.TrimSpace(text) == "" {
		text = strings.Join([]string{
			"# Review: " + oneLine(f.Title),
			"",
			"| 項目 | 値 |",
			"|---|---|",
			"| 作成日時 | " + f.Created + " |",
			"| レビュアー |  |",
			"",
			"## 系譜",
			"",
			"| 関係 | 相手 | 備考 |",
			"|---|---|---|",
			"",
			"## 依頼",
			"",
			"## 判定",
			"",
			"| 項目 | 判定 | スコープ / 意味 |",
			"|---|---|---|",
			"| 最終判定 | APPROVE / NEEDS WORK / BLOCKED | この Review 全体として次工程へ進めるか |",
			"",
			"## 指摘事項",
			"",
		}, "\n")
	}
	var err error
	if _, ok := HeaderValue(text, "作成日時"); !ok {
		if text, err = setHeaderField(text, "作成日時", f.Created); err != nil {
			return "", err
		}
	}
	for _, kv := range [][2]string{{"対象版", f.TargetVersion}, {"比較元", f.BaseSHA}, {"関連 PR", f.PR}} {
		if text, err = setHeaderField(text, kv[0], kv[1]); err != nil {
			return "", err
		}
	}
	text = replaceLineageRows(text, func(current []currentLineageRow) []currentLineageRow {
		out := []currentLineageRow{}
		for _, r := range current {
			if !r.Generated && r.Rel == "対象" {
				continue
			}
			out = append(out, r)
		}
		if f.Target != "" {
			// 足す行は元の文書の行でない (Line -1)。改行は直前の行にそろう
			out = append([]currentLineageRow{{LineageRow: LineageRow{Line: -1}, raw: "| 対象 | " + f.Target + " |  |"}}, out...)
		}
		return out
	})
	return text, nil
}
