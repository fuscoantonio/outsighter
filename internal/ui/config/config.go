package config

import (
	"fmt"

	"outsighter/internal/config"
	"outsighter/internal/event/migrations"
)

const (
	defaultPort  = "8080"
	boundsValues = 4
)

type Config struct {
	EventsDSN string
	Port      string
	Map       Map
}

type Map struct {
	Bounds []float64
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

	mapBounds := env.RequireFloats("MAP_BOUNDS")

	if err := env.Err(); err != nil {
		return Config{}, err
	}
	if len(mapBounds) != boundsValues {
		return Config{}, fmt.Errorf("MAP_BOUNDS needs %d values (minLon,minLat,maxLon,maxLat), got %d", boundsValues, len(mapBounds))
	}

	return Config{
		EventsDSN: config.PostgresDSN(
			databaseHost, databasePort, databaseUser, databasePassword,
			databaseName, databaseSSLMode,
		),
		Port: port,
		Map:  Map{Bounds: mapBounds},
	}, nil
}
