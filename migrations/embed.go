// Package migrations embeds the SQL files into the binary.
package migrations

import (
	"embed"
)

// Files has one folder per database: postgresql/<database>/migrations/V0001__name.sql.
//
//go:embed postgresql
var Files embed.FS
