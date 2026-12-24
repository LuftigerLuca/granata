// Package seed embeds the SQL that fills the reference data.
package seed

import _ "embed"

// Maps is the idempotent seed of the map pool and its layers.
//
//go:embed maps.sql
var Maps string
