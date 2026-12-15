# I-new-pr-list-first-page-width: PR の一覧の総件数と rel=last の照合が、1 ページ目の件数を幅に使えない形を見逃す

| 項目 | 値 |
|---|---|
| 優先度 | P3 |
| 状態 | 未着手 |
| 作成日時 | 2026-12-15 17:46 JST |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 派生元 | P-0001 | PR 3b の Codex のコードレビュー v27（R-new24-extract-issueflow-code-review） の N1 |

## 経緯

- [internal/forge/forge.go](../../internal/forge/forge.go) の `listCheck.countError` は、総件数から数えたページ数と rel=last の照合を、1 ページ目が続きを示したときだけ 1 ページ目の件数を幅にして行う。GitHub の 1 ページ目が Link 無しで短く、X-Total-Count が付いている形や、1 ページ目が Link 無しで 2 ページ目が rel=last を示す形では照合を飛ばし、打ち切りで残った PR だけで期間を保存しうる
- forge が自分で食い違う 200 を返す形の仲間で、P-0001 の判断ログの 2026-12-15 の人の決定（この仲間は起票で扱う）に当たる。実機の Gitea・GitHub がこの形を返すことは知られていない

## 直し方の方向

- GitHub は要求した件数（ページを縮めない）を幅に使い、Gitea も後のページの件数や Link から幅が決まれば総件数と最後のページを照らす

## いつ

実機の forge でこの形の応答を見たとき、または一覧の走査を次に触るとき。
