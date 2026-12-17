# I-new-restore-ledger-rederive: バックアップからの復元の手順で、projects check と projects rederive を流す

| 項目 | 値 |
|---|---|
| 優先度 | P2 |
| 状態 | 未着手 |
| 作成日時 | 2026-12-17 23:55 JST |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 派生元 | R-new28-extract-issueflow-plan-review | Claude Code の計画レビュー（計画 v32）の NICE-TO-HAVE N3 のうち、P-0004 への申し送り |

## 経緯

- P-0001 の「検証台帳の行」は、検証台帳の行の読みを変える（フェンスの中の行と、台帳の表の外の行を読まない）。前の版で保存したデータは、新しい版の検査に落ちる行を持ちうるうえ、誤りが 0 件でも `ledger_rows` が前の版の読みのまま残りうる
- P-0001 は、新しい版を入れる前に `issuehub projects check` で見つけて直し、サーバを止めて `issuehub projects rederive` で導出の表を作り直すと決めた（論点 21 = a）
- バックアップからの復元（[P-0004](../plans/P-0004-issuehub-deploy-backup.md)）で前の版のデータを戻すと、同じ状態になる。P-0004 の復元の手順は、まだこの 2 つのコマンドを流さない

## 直し方の方向

- P-0004 の復元の手順に、サーバを起こす前の `projects check`（誤りがあれば直してから）と `projects rederive` を足す
