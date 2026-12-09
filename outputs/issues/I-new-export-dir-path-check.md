# I-new-export-dir-path-check: 管理のコマンドの書き出し（export --dir）も、書き出し先の経路の symlink と通常のファイルでない書き先を拒む

| 項目 | 値 |
|---|---|
| 優先度 | P3 |
| 状態 | 未着手 |
| 作成日時 | 2026-12-09 22:20 JST |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 派生元 | R-new16-extract-issueflow-code-review | P-0001 の PR 3 の Codex のコードレビュー v7 の B42 の同種の洗い出し（パスを組み立てて開く所）で見つけた。B42 の手元の置き場の直しの外 |

[internal/store/export.go](../../internal/store/export.go) の `ExportDir`（サーバの管理のコマンドが記録の置き場の形で書き出す）は、書き出し先が空か無いことを最初に確かめた後、`os.MkdirAll` と `os.WriteFile` で書く。
どちらも symlink を辿るので、確かめた後に書き出し先の中へ symlink を置かれると、書き出し先の外か別のファイルに書く。

- 書き出し先は管理者が指定する空のディレクトリで、手元の置き場（records checkout・push・reviews kit）と違い、利用者が編集しながら使う場所ではない。記録のパスはサーバの ID と slug（`^[A-Za-z0-9]+(?:-[A-Za-z0-9]+)*$`）から組み立てるので、`..` で外へは出ない
- 直すなら、手元の置き場と同じく `os.OpenRoot` で開いて各要素を symlink を辿らずに確かめ、一時ファイルから rename で書く（`cmd/issuehub/files.go` の `checkPath` と `writeFileIn` の形）
