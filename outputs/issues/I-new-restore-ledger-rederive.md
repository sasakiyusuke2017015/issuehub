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
- `backups restore` はサーバを止めたまま導出の表を作り直して dump の `derived` と照らす。前の版のバックアップを新しい版で戻すと、台帳の表の外の行があれば検査で、無くても前の版の読みの導出との違いで止まり、`restore-failed` の印が残ってサーバを起こせない。台帳を直す書き込みはサーバが要るので、この状態からは直せない（Codex の計画レビュー R-new29-extract-issueflow-plan-review の B1）
- P-0004 で決めること:
  - バックアップに、作った issuehub の版を書く（`manifest.json`）。戻すときは、その版と台帳の読みが同じ版のバイナリで戻す
  - 新しい版で戻して止まったときの経路: DB と storage の volume を作り直し、`restore-failed` の印を外してから、前の版のバイナリで `backups restore` を流し直す → 前の版のサーバを起こす → P-0001 の「前の版で保存した台帳」の適用の手順（凍結を控えて凍結 → 新しい版の `projects check` → 誤りがあれば凍結を解いて前の版で台帳の全文を直し、検査し直す → 止めて `projects rederive` → 新しい版を起こし、自分で掛けた凍結だけを解く）で新しい版に移す
  - 戻したプロジェクトがバックアップの時点で凍結していたら、直す間だけ解き、新しい版を起こした後にもとの凍結に戻す
