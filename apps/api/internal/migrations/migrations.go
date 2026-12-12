package migrations

import "embed"

// FS holds the SQL files. The binary carries its own migrations.
//
//go:embed *.sql
var FS embed.FS

// Dir is the folder inside FS.
const Dir = "."
