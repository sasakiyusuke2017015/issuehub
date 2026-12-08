# Review: 課題の記録を issuehub の DB だけで持つ Plan（計画レビュー・Claude Code の途中のレビュー 3 回目）

| 項目 | 値 |
|---|---|
| レビュー ID | extract-issueflow-claude-review-v33b-3-ce78b813 |
| 作成日時 | 2026-12-08 16:24 JST |
| レビュアー | Claude Code（code-reviewer。同じ製品の途中のレビューで、最後の APPROVE に数えない） |
| レビュー種別 | 計画 |
| ブランチ | `feature/extract-issueflow-pr3` |
| 対象版 | ce78b8130d107dfefa845bcffd7f27ab65836ee8 |
| 関連 PR | TBD |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0001 | Claude Code の途中のレビュー 2 回目の指摘を直した版 |

## 依頼

2 回目の対応で足した「世代」（`projects.generation`）と `drop --confirm` が、Plan のほかの所と食い違わないかを見る。世代を持たせる先の漏れ（Review の対象版・版の API・export と manifest・MCP・操作の口・`records push`・`status`・backups と restore-snapshot・`prVersion`）、復元したプロジェクトの世代、409 の code の名前、migration 0002 の列挙。

## 判定

| 項目 | 判定 | スコープ / 意味 |
|---|---|---|
| 最終判定 | NEEDS WORK | BLOCKER 2 件 |
| Plan 判定 | NEEDS WORK | 世代が、版を指す所の一部（`kit.json`・`base` の送り方・MCP・`backups restore`）に行き渡っていない |
| 実装判定 | N/A | 計画レビューのため |
| 記録整理 | OK | 2 回目の対応は判断ログと R-new5 の `## 対応` のとおりに反映されている |

## 指摘事項

| 重大度 | Plan 内位置 | 指摘 | 推奨修正 |
|---|---|---|---|
| [BLOCKER] B1 | 243・295・330・367・407・425・429・441 | 世代の運び方が決まっていない。295 は今も「`base`（読んだときの版の番号）」で、世代の無い `base` の扱いが無い。`kit.json`（425）に世代が無いのに 429 は `kit.json` の版を `base` にする。MCP の案内（441）の `get_record`・プロジェクトの GET・`records get` が世代を返すとは書かれていない（PR 2 の `internal/store/read.go:91,103,298` も `version` だけ）。必須にすると push が組めず、任意にすると 2 回目の B1 の穴が残る | `base` を版と世代の組と定め、世代の無い `base` は 422。プロジェクトの GET・記録の GET・`get_record`・`kit.json`・`state.json` が世代を返す・控えると書く。PR 3 の自動テストに足す |
| [BLOCKER] B2 | 486〜497・387〜394・243 | 復元したプロジェクトの世代の決まりが無い。`backups restore` は dump の世代と版をそのまま戻すので、版だけが巻き戻り、復元の前に `checkout` した人の大きい `base` が、後の書き込みで同じ番号に届くと通る。`restore-snapshot` も manifest に世代が無く、引き継ぐ余地がある | `backups restore` は戻した全プロジェクトに新しい世代を振る。`restore-snapshot` も新しい世代で作る。今の版より大きい `base` は 409。PR 3 の自動テストと検証 1d の期待に足す |
| [NICE-TO-HAVE] N1 | 337〜338・257・243 | 409 の code の一覧が無く、`generation_mismatch`（全部を取り出し直す）と記録の衝突（その記録だけ読み直す）を見分けられない。`generation_mismatch` には対象の記録が無いのに、409 の `details` は記録の今の改訂とある | 409 の code を並べ、`generation_mismatch` の `details` を今の世代と版にする。MCP も同じ code |
| [NICE-TO-HAVE] N2 | 367 | 棚の自動の更新は `version` と `prVersion` だけを比べ、取り込み直しで番号が重なると読み直さない | プロジェクトの GET に `generation` を足し、変わったら読み直す。`generation_mismatch` を受けたら読み直して知らせる |
| [NICE-TO-HAVE] N3 | 243・263・301 | メモリのモデルを読み直すのは書き込みのロックの中だけで、読む口がメモリから返すと、次の書き込みまで消したプロジェクトの中身を返す | 読む口も世代を DB と照らすか、メモリのモデルは書き込みの検査にだけ使うかを書く |
| [NICE-TO-HAVE] N4 | 578・1243 | migration 0002 の中身が `projects.generation` だけに読める（`api_tokens`・`users` と権限・`records.review_open`・履歴なしの上限）。今ある行への既定値も無い | 0002 の中身を並べ、今ある行には `gen_random_uuid()` で振ると書く |
| [NICE-TO-HAVE] N5 | 386・414 | `manifest.json` と `snapshot_pulls` は版の番号だけで、取り込み直しの前後の写しを見分けられない。`changesets list` のカーソルも版の番号（`read.go:433`） | manifest に世代を入れ、カーソルに世代を含めて違えば 400 |

## 検証

- `git diff c68bd13 ce78b81 -- outputs/plans` で 2 回目の反映を読んだ。`--confirm` は手順のすべての `drop` に付いている
- 版を指す所を Plan の中で探し、世代が書かれているのは 243 と 584 だけであることを確かめた
- PR 2 のコード: `projects` に `generation` は無い。どの表も `projects` から `ON DELETE CASCADE` で辿れる。`import.go:80-121` は版を `p.Version + 1` から振る。応答は `version` だけ。誤りの code は snake_case。ETag は使っていない。メモリのモデルを使うのは今は `cmd/issuehub/dev.go` だけ
- CI の DB は `postgres:16`（`gen_random_uuid()` が使える）

NEEDS WORK

## 対応

取り込む側（Claude Code）の対応。すべて反映した（見送りなし）。

- B1: 「記録の持ち方」の「世代」に、運ぶ所（版を返す所はすべて世代も返す: プロジェクトの GET の `generation`・記録の GET と一覧・版の一覧・`get_record`・`records get --json`・`manifest.json`・`kit.json`・`state.json`・`board.json`）と照らし方（`base` を付けて `baseGeneration` が無ければ 422 `generation_required`、違えば 409 `generation_mismatch`）を書いた。文書の書き込みの 3・操作の口・`kit.json` と `records push`・`state.json`・MCP の案内を合わせた。PR 3 の自動テストに「消す前の `kit.json` で push すると 409・`baseGeneration` の無い `base` は 422」を足した
- B2: `backups restore` は「復元済み」の印を書く前に戻した全プロジェクトに新しい世代を振り、`restore-snapshot` も新しい世代で作る。今の版より大きい `base` は 409（`base_ahead`）。検証 1d の復元の後の行は、`generation` のほかは同じで `generation` は変わること、前の世代の `base` を付けた書き込みが 409 `generation_mismatch` になることを見る
- N1: API の決まりに 409 の `code`（`base_conflict`・`generation_mismatch`・`base_ahead`・`duplicate_id`）を並べ、`details` の中身を書き分けた。MCP も同じ `code`
- N2: 棚の自動の更新は `generation` も見て、`generation_mismatch` を受けたら読み直して知らせる
- N3: 読む口も要求ごとに DB の世代と版（1 行）と照らし、違えば読み直す
- N4: PR 3 の migration（0002）の中身を並べた（`projects.generation` は今ある行に `gen_random_uuid()` で振る）
- N5: `manifest.json` に世代を入れ、一覧の `cursor` も世代を含んで違えば 400
