package event

import (
	"outsighter/internal/config"
	"outsighter/internal/event/migrations"
	"outsighter/internal/geocode"
)

const (
	defaultWorkers                   = 4
	defaultGeocoderRequestsPerSecond = 1
)

type Config struct {
	EventsDSN                 string
	NatsURL                   string
	Workers                   int
	GeocoderBaseURL           string
	GeocoderUserAgent         string
	GeocoderRequestsPerSecond int
}

func LoadConfig() (Config, error) {
	env := &config.Env{}

	databaseHost := env.Default("EVENTS_DATABASE_HOST", "localhost")
	databaseUser := env.Default("EVENTS_DATABASE_USER", migrations.Database)
	databasePassword := env.Default("EVENTS_DATABASE_PASSWORD", migrations.Database)
	databasePort := env.Default("EVENTS_DATABASE_PORT", config.DefaultPostgresPort)
	databaseSSLMode := env.Default("EVENTS_DATABASE_SSLMODE", config.DefaultPostgresSSLMode)
	databaseName := env.Default("EVENTS_DATABASE_NAME", migrations.Database)

	natsHost := env.Default("NATS_HOST", "localhost")
	natsPort := env.Default("NATS_PORT", config.DefaultNatsPort)

	workers := env.DefaultInt("EVENT_WORKERS", defaultWorkers)

	geocoderUserAgent := env.Default("GEOCODER_USER_AGENT", "Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/151.0.0.0 Safari/537.36")
	geocoderBaseURL := env.Default("GEOCODER_BASE_URL", geocode.PublicNominatimURL)
	geocoderRequestsPerSecond := env.DefaultInt("GEOCODER_REQUESTS_PER_SECOND", defaultGeocoderRequestsPerSecond)

	if err := env.Err(); err != nil {
		return Config{}, err
	}

	return Config{
		EventsDSN:                 config.PostgresDSN(databaseHost, databasePort, databaseUser, databasePassword, databaseName, databaseSSLMode),
		NatsURL:                   config.NatsURL(natsHost, natsPort),
		Workers:                   workers,
		GeocoderBaseURL:           geocoderBaseURL,
		GeocoderUserAgent:         geocoderUserAgent,
		GeocoderRequestsPerSecond: geocoderRequestsPerSecond,
	}, nil
}
