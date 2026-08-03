package config

import (
	"outsighter/internal/config"
	"outsighter/internal/event/migrations"
)

const defaultPort = "8080"

type Config struct {
	EventsDSN string
	Port      string
}

func LoadConfig() (Config, error) {
	env := &config.Env{}

	databaseHost := env.Default("EVENTS_DATABASE_HOST", "localhost")
	databaseUser := env.Default("EVENTS_DATABASE_USER", migrations.Database)
	databasePassword := env.Default("EVENTS_DATABASE_PASSWORD", migrations.Database)
	databasePort := env.Default("EVENTS_DATABASE_PORT", config.DefaultPostgresPort)
	databaseSSLMode := env.Default("EVENTS_DATABASE_SSLMODE", config.DefaultPostgresSSLMode)
	databaseName := env.Default("EVENTS_DATABASE_NAME", migrations.Database)

	port := env.Default("UI_SERVER_PORT", defaultPort)

	if err := env.Err(); err != nil {
		return Config{}, err
	}

	return Config{
		EventsDSN: config.PostgresDSN(
			databaseHost, databasePort, databaseUser, databasePassword,
			databaseName, databaseSSLMode,
		),
		Port: port,
	}, nil
}
