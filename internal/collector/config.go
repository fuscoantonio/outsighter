package collector

import "vita/internal/config"

type Config struct {
	CollectionDSN string
	NatsURL       string
}

func LoadConfig() (Config, error) {
	env := &config.Env{}

	databaseHost := env.Require("COLLECTION_DATABASE_HOST")
	databasePort := env.Require("COLLECTION_DATABASE_PORT")
	databaseUser := env.Require("COLLECTION_DATABASE_USER")
	databasePassword := env.Require("COLLECTION_DATABASE_PASSWORD")
	databaseName := env.Require("COLLECTION_DATABASE_NAME")
	databaseSSLMode := env.Require("COLLECTION_DATABASE_SSLMODE")

	natsHost := env.Require("NATS_HOST")
	natsPort := env.Require("NATS_PORT")

	if err := env.Err(); err != nil {
		return Config{}, err
	}

	return Config{
		CollectionDSN: config.PostgresDSN(databaseHost, databasePort, databaseUser, databasePassword, databaseName, databaseSSLMode),
		NatsURL:       config.NatsURL(natsHost, natsPort),
	}, nil
}
