# I-new-catalog-d130-review-nice: 道具の棚の Plan の字面 6 件（操作の口は base を受けない・「入れた」を引く所・世代を付けられる口・構成の ?at= の読めない値・無い構成の ?at=・null の title）を直す

| 項目 | 値 |
|---|---|
| 優先度 | P2 |
| 状態 | 未着手 |
| 作成日時 | 2026-12-23 22:54 JST |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 派生元 | P-0005 | Claude Code の計画レビュー（R-new8-agent-catalog-plan-review・APPROVE）の NICE-TO-HAVE N1〜N4 と、Codex の計画レビュー（R-new7-agent-catalog-plan-review・APPROVE）の NICE-TO-HAVE N1・N2。APPROVE の後に本文を変えると計画レビューを取り直すので、本文を直さずに起票した |

どれも P-0005 の字面で、1〜5 は PR 1b の実装を直さない（6 は対応のとおり実装を直した）。本文を次に直すとき（遅くとも書いた時期まで）にまとめて入れる。

1. **操作の口は `base` を受けない**（N1。PR 4 に着手する前まで）: 本文が `base` を受けないと書くのは `tool-delete` だけ。実装は 7 つの操作（`tool-state`・`tool-scope`・`tool-delete`・`kit-add`・`kit-remove`・`kit-pin`・`kit-value`）のどれも、`base` を付けると 400（`bad_request`）で断る。P-0001 の「操作の口」は「棚の画面は、表示している版を必ず `base` に付けて送る」なので、PR 4 をそのとおり書くと、ドラッグ・上げる・状態と範囲の変更が 400 になる。「7 つの操作はどれも `base` を受けず、付けると 400。棚の画面も `base` を送らず、読んだ改訂と世代だけを送る」と書く
2. **「入れた」を引く所**（N2）: 主体の節は「作った・直した・採った・入れた」を道具と構成の記録の改訂から引けるとし、例に `tools history <T-ID>` を挙げる。「入れた」は構成の改訂なので、道具の改訂には出ない。「入れた」は構成の改訂から引く、と書く（実装の `tools history` は K-ID も受ける）
3. **世代を付けられる口**（N3。`propose` と `import` は PR 2 に着手する前まで）: 「世代を求めない（付ければ照らす）」が `tools import`・`tools propose`・`kits propose` にも掛かるが、`tools import` は操作の口も `baseGeneration` の欄も持たず、`propose` の 2 つはコマンドの表に `--generation` が無い。逆に `kits remove`・`kits value`・改訂なしの `kits add` は `--generation` を受けるのに、表に無い。「付ければ照らす」を操作の口に限り、表に足す
4. **構成の `?at=` の読めない値**（N4）: 「付けると 422」とあるが、読めない値（空・`0`・`x`）は、記録の GET と P-0001 の API の決まりのとおり先に 400。「1 以上の番号を付けると 422（読めない値は 400）」と書く
5. **無い構成に `?at=` を付けたとき**（Codex 15 回目の N1）: 自動テストの列挙は「無い記録は 404」と「構成に `?at=` を付けると 422」を別々に書くので、記録があるかを見る前に構成の `?at=` を断る実装も、1 つずつの試験は通る。「無い K-ID に 1 以上の `?at=` を付けても 404」を自動テストに書く（試験は `TestPins` に既にある）
6. **null の `title`**（Codex 15 回目の N2）: 道具と構成の作成の `title` は、文字列なら空文字でも 422（`invalid`）、`null` は入力の形の誤りで 400（`bad_request`）、と書く

## 対応

- 2026-12-23 実装者（Claude Code）: 6 の実装を PR 1b で直した。REST の記録の作成が `title: null` を省略と同じに扱って道具と構成を作れたので、MCP と同じく 400（`bad_request`）で断る。ほかの種類の `null` の扱いは変えていない（試験は `TestCatalogCreateRecordViaAPI`）。残りは本文の字面だけ
- 2026-12-24 実装者（Claude Code）: 1〜6 の字面を、D133（値の変わらない操作）と一緒に P-0005 の本文に入れた。PR 1b の実装は今の形のままでよい。残りは無い
  - 1: 「操作の口と API とコマンド」の「`base` と `null`」に、7 つの操作はどれも `base` を受けず、棚の画面も送らないと書いた。どの欄の `null` も 400 になることも一緒に書いた（Codex のコードレビュー R-new2-agent-catalog-pr1b-code-review の B2 の直し）
  - 2: 「主体 ID」とコマンドの表の `tools history`（道具と構成の ID を受ける）
  - 3: 「世代をまたいで照らさないもの」と、コマンドの表の `kits add|remove|pin`・`kits value`
  - 4・5: 「版の遅れを読む口」と PR 1b の自動テスト
  - 6: 記録の作成の説明と PR 1b の自動テスト
