package analysis

import "vita/internal/config"

const (
	defaultWorkers           = 4
	defaultRequestsPerMinute = 15
)

type Config struct {
	GeminiAPIKey      string
	NatsURL           string
	Workers           int
	RequestsPerMinute int
}

func LoadConfig() (Config, error) {
	env := &config.Env{}

	geminiAPIKey := env.Require("GEMINI_API_KEY")

	workers := env.DefaultInt("ANALYSIS_WORKERS", defaultWorkers)
	requestsPerMinute := env.DefaultInt("ANALYSIS_REQUESTS_PER_MINUTE", defaultRequestsPerMinute)

	natsHost := env.Default("NATS_HOST", "localhost")
	natsPort := env.Default("NATS_PORT", config.DefaultNatsPort)

	if err := env.Err(); err != nil {
		return Config{}, err
	}

	return Config{
		GeminiAPIKey:      geminiAPIKey,
		NatsURL:           config.NatsURL(natsHost, natsPort),
		Workers:           workers,
		RequestsPerMinute: requestsPerMinute,
	}, nil
}
