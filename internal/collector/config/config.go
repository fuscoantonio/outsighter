package config

import (
	_ "embed"
	"time"

	"outsighter/internal/collector/migrations"
	"outsighter/internal/config"
)

const defaultCheckInterval = time.Minute

type Config struct {
	CollectionDSN       string
	NatsURL             string
	CheckInterval       time.Duration
	DefaultBackfillDays int
	Sources             []byte
}

//go:embed sources.yml
var embeddedSources []byte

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

	checkInterval := env.DefaultDuration("COLLECTOR_CHECK_INTERVAL", defaultCheckInterval)
	defaultBackfillDays := env.DefaultInt("COLLECTOR_DEFAULT_BACKFILL_DAYS", 30)

	if err := env.Err(); err != nil {
		return Config{}, err
	}

	return Config{
		Sources:             embeddedSources,
		CollectionDSN:       config.PostgresDSN(databaseHost, databasePort, databaseUser, databasePassword, databaseName, databaseSSLMode),
		NatsURL:             config.NatsURL(natsHost, natsPort),
		CheckInterval:       checkInterval,
		DefaultBackfillDays: defaultBackfillDays,
	}, nil
}
