package migrations

import "embed"

//go:embed *.sql
var FS embed.FS

const Database = "collection"

var Extensions = []string{}
