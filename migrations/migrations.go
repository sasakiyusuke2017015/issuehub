// Package migrations は DB の migration (連番の SQL) をバイナリに埋め込む。
package migrations

import "embed"

// FS は `NNNN_<名前>.sql` のファイル。番号の順に流す。
//
//go:embed *.sql
var FS embed.FS
