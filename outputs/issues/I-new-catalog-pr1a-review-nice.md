# I-new-catalog-pr1a-review-nice: 道具の棚の PR 1a のコードレビューの細部 7 件（legacy の件数・版の遅れの読む口・試験の足し・入れ先 1 つに構成 1 件など）を決める

| 項目 | 値 |
|---|---|
| 優先度 | P2 |
| 状態 | 未着手 |
| 作成日時 | 2026-12-23 11:15 JST |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 派生元 | P-0005 | Claude Code のコードレビュー（R-new6-agent-catalog-pr1a-code-review・APPROVE）の NICE-TO-HAVE N1〜N7。対象版を動かさずに Codex のコードレビューへ進むため、取り込まずに起票した |

PR 1a のマージの前（Codex のコードレビューの指摘と一緒に）に、取り込むか PR 1b へ送るかを決める。どれも安全と Plan の要件は崩れない。

1. N1: `projects export --legacy` はファイルから T と K を除くが、返す目録の記録に残り、「記録 N 本」の数に入る。legacy のときは目録の記録からも除き、試験で件数も見る
2. N2: 版の遅れ（`ToolPins`）を返す読む口が PR 1a に無い。記録の GET に添えるか、PR 1b の `tools get` で出すと判断ログに書く
3. N3: 同じパックの中の、親子のパスと途中のディレクトリだけ大文字小文字が違うパスの試験を足す
4. N4: 中核の試験の道具 b が単独でもパスの重なりで落ちる。b のファイルを 1 つにする
5. N5: 前の世代の `records push` の試験を、`409` の有無だけでなく `generation_mismatch` で見る
6. N6: `CheckCatalog`・`ParseTool`・`checkKit` が 50 行を超える。段ごとの関数に分ける
7. N7: 「構成は入れ先 1 つに 1 件」を検査していない。どの PR で持つかを決め、要るなら Plan の検査に足す（Plan を直すなら計画レビューを取り直す）

## 対応

- 2026-12-23 実装者（Claude Code）: Codex のコードレビュー（R-new7-agent-catalog-pr1a-code-review・NEEDS WORK）の修正と一緒に、N1・N3・N4・N5 を PR 1a に取り込んだ
  - N1: `--legacy` の書き出しは、返す目録の記録とファイルの一覧からも T と K を除く。試験で件数を見る
  - N3: 同じパックの親子・最後の名前の大文字小文字・途中のディレクトリの大文字小文字の試験を、中核と store に足した（Codex の B4）
  - N4: 中核の構成の試験の道具 b をファイル 1 つにし、各道具が単独で通ることを確かめてから重なりを見る
  - N5: 前の世代の `records push` の試験で `generation_mismatch` も見る（Codex の B5）
- 残りの 3 件は PR 1a では取り込まない。いつ決めるか:
  - N2（版の遅れの読む口）: PR 1b の着手のとき。PR 1b の `tools get` で `ToolPins` を返す形で持つかを、PR 1b の実装の前に決める
  - N6（50 行を超える関数の分割）: PR 1b の実装で `CheckCatalog`・`ParseTool`・`checkKit` に手を入れるとき。振る舞いを変えない整理なので、PR 1a の対象版を動かさない
  - N7（入れ先 1 つに構成 1 件）: PR 1b の着手の前に人が決める。検査に足すなら Plan の本文を直して計画レビューを取り直す（APPROVE 済みの Plan の本文は PR 1a の中では変えない）
