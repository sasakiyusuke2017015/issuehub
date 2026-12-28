# Review: 道具の棚（P-0005）の計画レビュー（Claude Code 55 回目・54 回目の指摘 2 件の直し）

| 項目 | 値 |
|---|---|
| レビュー ID | agent-catalog-claude-plan-review-55-5a51ec7e |
| 作成日時 | 2026-12-29 00:13 JST |
| レビュアー | Claude Code |
| ブランチ | `fix/agent-catalog-pr-2a-2` |
| 対象版 | 5a51ec7e59ba9cf8b52d3dbd284e196b2e089e93 |
| 関連 PR | TBD |
| レビュー種別 | 計画 |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0005 | |

## 依頼

```text
P-0005 の計画レビュー 55 回目（54 回目の N1・N2 の直しの差分だけ）をお願いします。数行の直しなので、短く済ませてください。

- worktree: /home/sdt_op/issuehub-agent-catalog（ブランチ fix/agent-catalog-pr-2a-2）
- 対象版: 5a51ec7e59ba9cf8b52d3dbd284e196b2e089e93（= 今の HEAD のはず。最初に、作業ツリーが空であることと一緒に確かめる）
- 差分: git -C "/home/sdt_op/issuehub-agent-catalog" diff 2872a68ddfe0addd100620329a49a827ca966544 5a51ec7e59ba9cf8b52d3dbd284e196b2e089e93

見ること: N1（読む要求より前に UTF-8 を見る・表の理由・中核の関数との分担）と N2（{{new:kit}}・{{new:tool}} のような自分を指す key・起票の表）が、コードの動きと合い、PR 2b の試験の列挙やほかの節と食い違わないか。差分に、頼んでいない決まりの変更が混ざっていないか。

方針・禁止は前と同じ。保存先: /home/sdt_op/issuehub-agent-catalog/outputs/reviews/R-new6-agent-catalog-plan-review.md だけ（R-new5 は Codex の下書きなので触らない）。pnpm issueflow sync → check --draft → outputs/ だけを commit。末尾は Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>。push・codex の起動はしない。

報告: verdict・BLOCKER と NICE の数・指摘ごとの 1〜2 文・commit の 40 桁・確かめられなかったこと。
```

## 判定

| 項目 | 判定 | スコープ / 意味 |
|---|---|---|
| 最終判定 | APPROVE | [BLOCKER] も [NICE-TO-HAVE] も無い。2872a68d からの差と、差がぶつかる所だけを見た |
| Plan 判定 | APPROVE | 対象版 5a51ec7e への Claude Code の計画レビュー 55 回目。Plan を書いた製品と同じ製品なので、別の製品（Codex）の最後の APPROVE の代わりにはならない |
| 実装判定 | N/A | 計画レビュー。PR 2a-2 と PR 2b のコードはまだ無い |
| 記録整理 | PASS | 起票 I-new-catalog-kits-new-placeholder の表は、4 行とも実際の動きと合う |

## 指摘事項

なし。

## 妥当性レビュー

行番号は対象版の `outputs/plans/P-0005-agent-catalog.md` のもの。

### N1（UTF-8 の確かめ）

直っている。

- **分担**（L370）: はじめに `checkUTF8`、残りを中核の関数で見る。54 回目に確かめを通ってずれた名前は UTF-8 でない 4 個だけで、4 個とも `checkUTF8` が断る形なので、足せばずれは残らない
- **順**: 「どれも読む要求より前に行う」は、上の決まり（API に 1 度も触れずに止める）と同じことを言っている。`checkUTF8` は文字列だけを見るので、サーバに聞くものは無い
- **表の理由**（L363）: 今の確かめは書く要求を組むところ（`cmd/issuehub/write.go`）にあるので、「書く要求を送る前に止まるが、読む要求の後になる」は正しい
- **誤りの文**: `checkUTF8` の文には、渡した見出しだけが入り、値は入らない。「秘密らしい名前は写さない」と食い違わない（値の頭を写すのは、要求の全部の欄を見る `checkStrings` のほう）
- **試験**（L713）: UTF-8 でない字で要求が 1 つも届かないことが、もう入っている。リスクの行（L839）とも合う

### N2（自分を指す key）

直っている。実際のサーバとコマンドで流した結果は、起票の 4 行と P-0005 の L362 のどちらとも合う。

| 流したもの | 結果 |
|---|---|
| `kits new '{{new:kit}}' --slug b1` | `入れ先` が自分の ID（`K-0002`）になった |
| 同じ名前で `--slug` 無し | 422 `invalid_slug`。起票の「同じ」（`--slug` を付けないと止まる）のとおり |
| `kits new '{{new:tool}}'`・`'{{new:}}'`（`--slug` 付き） | 422（解決できない置き換え）。何もできない |
| `kits new` に UTF-8 でない字 | 何も送らずに終了コード 2 |
| `tools new` の `範囲` に `{{new:tool}}` | 自分の ID（`T-0003`）になった。`{{id}}` と同じ |
| `tools new` の `範囲` に `{{new:kit}}` | 422。何もできない |

PR 2b の試験（L713）の「取り込みが作成に付ける key」が、この自分を指す key に当たる。

### 頼んでいない決まりの変更

混ざっていない。P-0005 で変わったのは、断る形の表の 2 行・判定の段落・判断ログの 1 行・進捗表の計画の行の参照だけ。ほかの 3 ファイルは、起票の表・R-new4 の対応の節・R-new5（Codex 24 回目の下書き）の文で、設計の決まりは変えていない。

## 過去事例からの教訓

該当なし。

## 検証

- [x] HEAD が対象版と同じで、作業ツリーは空。`core`・`internal`・`cmd`・`migrations` は、54 回目の対象版と差が無い
- [x] 差分の全部を読み、UTF-8 と置き換えの話をするほかの所（L713・L839・判断ログ）と照らした
- [x] 使い捨ての写しで、上の表の `kits new` と `tools new` を実際のサーバに流した
- [ ] 取り込みのコマンドはまだ無いので、`--from` の確かめが読む要求より前に働くことは、本文を読んだだけ

## フォローアップ

- [ ] 別の製品（Codex）の計画レビューの APPROVE を取る

verdict: APPROVE
