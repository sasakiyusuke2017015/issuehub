# I-new-migrate-lock-before-apply: P-0004 の migrate が「動いている」のロックを migration を当てる前に試さず、サーバが動いたまま migration が当たりうる

| 項目 | 値 |
|---|---|
| 優先度 | P2 |
| 状態 | 未着手 |
| 作成日時 | 2026-12-22 20:05 JST |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 派生元 | R-new2-issuehub-deploy-backup-review | Claude Code の途中の計画レビュー 2 回目（P-0004）の NICE-TO-HAVE N1 |

- P-0004 の「版を上げる手順と起動の前の確かめ」では、`migrate` は導出の作り直しの前だけに排他のロックを試す。手順の 3 で止め損ねて `serve` が動いていると、migration は前の版のサーバが動いたまま当たり、控えが同じならロックを一度も見ずに終了コード 0 で終わる
- 直し方の方向: 未適用の migration があるか控えが違うときは、migration を当てる前に排他のロックを試す。自動テストの「`serve` が動いている間に `migrate`」に「未適用の migration があっても当てない」を足す
- 2026-12-22: P-0004 が Codex の計画レビュー 1 回目（R-new3-issuehub-deploy-backup-review）の B2 の取り込みで、この直し方を本文に入れた（「版を上げる手順と起動の前の確かめ」の「「動いている」のロック」と、実装計画の 11）。この起票は役目を終えた
