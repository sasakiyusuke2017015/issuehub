# I-new-correct-forms-refused-n170: タブの字下げのフェンス・字下げの HTML のブロック・浅い閉じる行など 7 つの形で、行を足す操作が正しく描ける記録を断る

| 項目 | 値 |
|---|---|
| 優先度 | P3 |
| 状態 | 未着手 |
| 作成日時 | 2026-12-11 06:07 JST |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 派生元 | R-new56-extract-issueflow-code-review | P-0001 の PR 3 の Claude Code のコードレビュー 47 の N170 を見送った（46・R-new55 の N160 は N170 (3) と同じ形） |

行を足す操作（判断ログの decide・log-decision、起票の やらない の理由、フローの表へ写す所）の確かめ（[core/place.go](../../core/place.go) の `hiddenLines`・`shallowFenceBody`・`specFenceMarks`・`rawBlockEnd`）は、
markdown-it-py では表が見える次の 7 つの形を、見えない所に足すとして断る（断る側に倒している）:

1. 字下げ 2 の種類 6（`  <div>`）の下のコメント
2. 同じ行で閉じる `<?>`（CommonMark は始まりの `<` から `?>` を探す。コメントの `<!-->` を直したのと同じ型）
3. 項目の中のフェンスをタブで字下げした閉じる行（`- 手順` / `  ```` / `  make` / `\t```` ）。`specFenceMarks` が空白だけを字下げと数え、閉じる行と読まない（R-new55 の N160 も同じ形）
4. 一番外の段の字下げ 2 のフェンスを行の頭で閉じる形（`  ```` … `` ``` ``）。項目の中のフェンスを浅い行で閉じる形と区別できないので断る
5. 前の段落が引用で、その後の字下げ 2 のフェンスの中身がタブの形
6. 入れ子の項目の中のフェンスを浅い行で閉じる形
7. 浅い閉じる行の後ろの閉じる行

ai_edu の記録（243759e4）に書く関数を全件当てて、断るのは 0 件。直し方の案: (2) は `rawBlockEnd` で `<?` の後ろも同じ行から `?>` を探す。
(3) は `specFenceMarks` の字下げもタブを次の 4 の倍数の桁まで進めて数える（読む側の読みと合わせるかを先に決める）。
(1)・(4)〜(7) は入れ物の中にあるかを読む作業が要り、[I-new-list-fence-correct-forms-refused](./I-new-list-fence-correct-forms-refused.md)・[I-new-html-block-nested-starts-refused](./I-new-html-block-nested-starts-refused.md) と同じ区別の問題。
