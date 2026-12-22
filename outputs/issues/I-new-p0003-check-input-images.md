# I-new-p0003-check-input-images: P-0003 の PR 4 の実装計画に、projects check の検査の入力へ画像の対応を入れることが無い

| 項目 | 値 |
|---|---|
| 優先度 | P2 |
| 状態 | 未着手 |
| 作成日時 | 2026-12-22 21:40 JST |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 派生元 | R-new10-issuehub-deploy-backup-review | Codex の計画レビュー 3 回目（P-0004）の BLOCKER B1 |

- 今の `internal/store/check.go` の `checkInput` は、画像の置き場に空の `mappedFiles` を渡す。P-0001 の「検証台帳の行」の「足すもの」は、画像を今の改訂の画像の対応（`revision_images`。PR 4）から作ると決めているが、P-0003 の PR 4 の実装計画はこの入力の更新を挙げていない。このままでは画像のある正しいデータが `projects check` で落ち、P-0004 の復元の後の検査・`projects check --all`・`restore-snapshot` の 5 が通らない
- P-0004 は PR 6 の着手のときにこれを確かめ、入っていなければ PR 6 の最初の項目で足す（P-0004 の実装計画の前置き）
- 直し方の方向: P-0003 の PR 4 の実装計画に「`checkInput` が検査する snapshot の今の改訂の `revision_images` から、書き込みの検査と同じ画像の入力を組む」と、自動テスト「正しい対応なら通り、対応が欠けると所見になる」を足す
