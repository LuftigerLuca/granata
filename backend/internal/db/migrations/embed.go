// Package migrations embeds the SQL migration files.
package migrations

import "embed"

// FS contains the goose SQL migrations, in the root of the file system.
//
//go:embed *.sql
var FS embed.FS
