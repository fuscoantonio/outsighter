package migrations

import "embed"

//go:embed *.sql
var FS embed.FS

const Database = "events"

var Extensions = []string{"postgis", "pg_trgm"}
