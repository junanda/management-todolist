// Package db embeds the SQL migrations and runs them at startup so the API
// binary is self-sufficient (no external migration CLI needed for deploys).
package db

import "embed"

//go:embed migrations/*.sql
var migrationsFS embed.FS
