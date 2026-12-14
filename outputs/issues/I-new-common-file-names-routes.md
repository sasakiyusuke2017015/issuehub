# I-new-common-file-names-routes: ありふれた名前に route.ts・page.tsx・route.test.ts・loading.tsx が無い

| 項目 | 値 |
|---|---|
| 優先度 | P2 |
| 状態 | 未着手 |
| 作成日時 | 2026-12-15 00:20 JST |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 派生元 | — | 2026-12-14 の PR 3b の差分の読み直し（Claude Code の読み手 4 人） |

## 経緯

- [core/prs.go](../../core/prs.go) の `commonFileNames`（パスが一致したときだけ数える名前）に、Next.js の `route.ts`・`page.tsx`・`loading.tsx` と `route.test.ts` が無い。ai_edu ではこれらが多くのディレクトリにあり、名前だけで重なりを数えると関係の無い PR が疑いの候補に出うる
- 名前の重なりは別々の名前で 3 つ以上を数える（同じ名前を何度変えても 1 つ）ので、同じ名前だけの重なりでは候補に出ない。別々のありふれた名前が 3 つ重なると出る

## 決めること

- ありふれた名前の範囲は Plan（P-0001 の疑いの節・P-0362 の重なりの決め）の判断。足すなら Plan の文を直してから `commonFileNames` を変える

## いつ

ai_edu を切り替える（P-0002）前。
