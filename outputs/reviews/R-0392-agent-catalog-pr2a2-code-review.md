# Review: 道具の棚（P-0005）PR 2a-2「小さい直し」のコードレビュー（Claude Code 2 回目）

| 項目 | 値 |
|---|---|
| レビュー ID | agent-catalog-pr2a2-code-review-2-412f275e |
| 作成日時 | 2026-12-29 02:28 JST |
| レビュアー | Claude Code（2 回目） |
| ブランチ | `fix/agent-catalog-pr-2a-2` |
| 対象版 | 412f275e9dbda3babf7ff53b38cdaf8a1538c29f |
| 関連 PR | TBD |
| レビュー種別 | 実装 |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0005 | PR 2a-2 |

## 依頼

```text
PR 2a-2 のコードレビュー 2 回目（1 回目の N1 の直しの差分だけ）をお願いします。README と OpenAPI の説明の文だけの直しなので、短く済ませてください。

- worktree: /home/sdt_op/issuehub-agent-catalog（ブランチ fix/agent-catalog-pr-2a-2）
- 対象版: 412f275e9dbda3babf7ff53b38cdaf8a1538c29f・HEAD: a2ade4a8ec7feb7651819897d52e9776627ba355（最初に、作業ツリーが空で、対象版からの差が outputs/ だけであることを確かめる）
- 差分: git -C "/home/sdt_op/issuehub-agent-catalog" diff 31b336ca04fd1135ba422a99ae9222916c9e2fb4 412f275e9dbda3babf7ff53b38cdaf8a1538c29f -- . ":(exclude)outputs"

見ること: 直した文（とくに、レビューの案に無い「# の見出しは : の後ろも見る」）が、実際の動きと合うか。README.md と openapi.json のほかに変わったものが無いか。openapi.json が正しい JSON で、それを読む試験（internal/api・cmd/issuehub）が通るか。

方針・禁止は 1 回目と同じ。保存先: /home/sdt_op/issuehub-agent-catalog/outputs/reviews/R-0392-agent-catalog-pr2a2-code-review.md だけ（R-new2 は Codex の下書きなので触らない）。pnpm issueflow sync → check --draft → outputs/ だけを commit。末尾は Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>。push・codex の起動はしない。

報告: verdict・BLOCKER と NICE の数・指摘ごとの 1〜2 文・試験の結果・commit の 40 桁・確かめられなかったこと。
```

## 判定

| 観点 | 結果 | コメント |
|---|---|---|
| 計画判定 | N/A | 計画は見ていない |
| 実装判定 | APPROVE | 1 回目の N1 は (1)(2) とも直った。直した文は動きと合う |
| 記録整理 | OK | 対象版から HEAD（a2ade4a）までの差は `outputs/` だけ |

## 指摘事項

指摘なし。

## Plan レビュー

- N/A

## 実装レビュー

1 回目の対象版（31b336c）からの差は、`outputs/` を除くと [README.md](../../README.md) の 1 行と [internal/api/openapi.json](../../internal/api/openapi.json) の 3 行だけ。コードと試験は変わっていない。

### N1 (1) 候補を作る口の 422 の一覧

直った。`message` の秘密らしい文字列が `check_failed` の一覧に入り、`POST …/proposals` に送ると実際に 422 `check_failed` が返る。

### N1 (2) 断る形の説明

直った。送る字の形を変えて、照らしの関数（`core.SecretProblem`）に 22 例、REST の口（変更のまとまり・候補・起票・メモの予行）に 29 例を渡した。全部、説明のとおりだった。表の `K` は `-----BEGIN X`。

| 送る字 | 結果 | 説明との対応 |
|---|---|---|
| `K`・2 行目の `K`・頭に空白のある `K` | 断る | 行 |
| `# K`・`## K`・`### K`・`###### K` | 断る | 見出し |
| `# x: K`・`# x:K`・2 行目の `# x: K` | 断る | `#` の見出しは `:` の後ろも見る |
| 表のセルの `K`・token の形 | 断る | 表のセル・token の形 |
| `## x: K`・`### x: K` | 通る | `:` の後ろを見るのは `#` 1 つの見出しだけ |
| `- K`・`> K`・行の途中・`x: K` | 通る | 説明に無い形 |

README のかっこ書きが「メッセージの」に限っているのも合っている。メモの題名は本文の `# ` を取った後の字なので、本文が `# x: K` のメモは通る（題名は `x: K` で、鍵の形で始まらない）。本文が `# K` のメモは断る。

## 運用 / インフラ影響

- 無し。説明の文だけ

## 検証

- [x] 作業ツリーが空・HEAD が a2ade4a・対象版と HEAD の差が `outputs/` だけ
- [x] 差分のファイルが README.md と openapi.json だけ・`git diff --check`
- [x] openapi.json が JSON として読める
- [x] 対象版の写しで `go build ./...`・`go vet ./...`
- [x] `go test -count=1 ./internal/api ./cmd/issuehub`（DB あり）: 最上位 165 本が成功・失敗 0・飛ばし 1（`TestServeSigtermChild`。ほかの試験が子プロセスとして使うもの）
- [x] 説明と動きの突き合わせ（上の表）
- [ ] ほかのパッケージの試験は流していない（コードは 1 回目に全部流した版から変わっていない）
- [ ] MCP の口と `notes promote` には、今回の 22 例を送っていない（1 回目に、同じ照らしの関数に着くことを確かめた）

## フォローアップ

- 無し

verdict: APPROVE
