package collector

import (
	"vita/internal/collector/migrations"
	"vita/internal/config"
)

type Config struct {
	CollectionDSN string
	NatsURL       string
}

func LoadConfig() (Config, error) {
	env := &config.Env{}

	databaseHost := env.Default("COLLECTION_DATABASE_HOST", "localhost")
	databaseUser := env.Default("COLLECTION_DATABASE_USER", migrations.Database)
	databasePassword := env.Default("COLLECTION_DATABASE_PASSWORD", migrations.Database)

	databasePort := env.Default("COLLECTION_DATABASE_PORT", config.DefaultPostgresPort)
	databaseSSLMode := env.Default("COLLECTION_DATABASE_SSLMODE", config.DefaultPostgresSSLMode)
	databaseName := env.Default("COLLECTION_DATABASE_NAME", migrations.Database)

	natsHost := env.Default("NATS_HOST", "localhost")
	natsPort := env.Default("NATS_PORT", config.DefaultNatsPort)

	if err := env.Err(); err != nil {
		return Config{}, err
	}

	return Config{
		CollectionDSN: config.PostgresDSN(databaseHost, databasePort, databaseUser, databasePassword, databaseName, databaseSSLMode),
		NatsURL:       config.NatsURL(natsHost, natsPort),
	}, nil
}
