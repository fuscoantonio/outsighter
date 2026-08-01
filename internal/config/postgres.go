package config

import "fmt"

const (
	DefaultPostgresPort    = "5432"
	DefaultPostgresSSLMode = "require"
)

func PostgresDSN(host, port, user, password, database, sslMode string) string {
	return fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=%s", user, password, host, port, database, sslMode)
}
