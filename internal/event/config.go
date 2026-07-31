package event

import "vita/internal/config"

type Config struct {
	EventsDSN string
	NatsURL   string

	// GeocoderUserAgent identifies this application to Nominatim, per its
	// usage policy - required rather than defaulted, since a missing or
	// generic one is what gets an IP blocked.
	GeocoderUserAgent string
}

func LoadConfig() (Config, error) {
	env := &config.Env{}

	databaseHost := env.Require("EVENTS_DATABASE_HOST")
	databasePort := env.Require("EVENTS_DATABASE_PORT")
	databaseUser := env.Require("EVENTS_DATABASE_USER")
	databasePassword := env.Require("EVENTS_DATABASE_PASSWORD")
	databaseName := env.Require("EVENTS_DATABASE_NAME")
	databaseSSLMode := env.Require("EVENTS_DATABASE_SSLMODE")

	natsHost := env.Require("NATS_HOST")
	natsPort := env.Require("NATS_PORT")

	geocoderUserAgent := env.Require("GEOCODER_USER_AGENT")

	if err := env.Err(); err != nil {
		return Config{}, err
	}

	return Config{
		EventsDSN:         config.PostgresDSN(databaseHost, databasePort, databaseUser, databasePassword, databaseName, databaseSSLMode),
		NatsURL:           config.NatsURL(natsHost, natsPort),
		GeocoderUserAgent: geocoderUserAgent,
	}, nil
}
