// Package migrations holds the schema for the collection store, which the
// collector owns.
//
// Embedded rather than read from disk so the binary carries its own schema:
// running a migration needs the binary and a connection string, nothing else
// about where the source tree happens to be.
package migrations

import "embed"

//go:embed *.sql
var FS embed.FS

// Database is the name this schema expects to live in.
const Database = "collection"
