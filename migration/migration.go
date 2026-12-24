// Package migration embeds the SQL migrations so the binary carries them.
// Files follow golang-migrate naming: NNNNNN_name.up.sql and NNNNNN_name.down.sql.
package migration

import "embed"

//go:embed *.sql
var FS embed.FS
