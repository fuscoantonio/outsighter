package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

type Env struct {
	missing []string
	invalid []string
}

func (e *Env) Require(key string) string {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		e.missing = append(e.missing, key)
	}
	return value
}

func (e *Env) RequireInt(key string) int {
	raw := e.Require(key)
	if raw == "" {
		return 0
	}
	return e.parseInt(key, raw, 0)
}

func (e *Env) RequireFloats(key string) []float64 {
	raw := e.Require(key)
	if raw == "" {
		return nil
	}

	parts := strings.Split(raw, ",")
	values := make([]float64, 0, len(parts))
	for _, part := range parts {
		value, err := strconv.ParseFloat(strings.TrimSpace(part), 64)
		if err != nil {
			e.invalid = append(e.invalid, fmt.Sprintf("%s=%q is not a comma-separated list of numbers", key, raw))
			return nil
		}
		values = append(values, value)
	}
	return values
}

func (e *Env) Default(key, fallback string) string {
	if value := strings.TrimSpace(os.Getenv(key)); value != "" {
		return value
	}
	return fallback
}

func (e *Env) DefaultInt(key string, fallback int) int {
	raw := strings.TrimSpace(os.Getenv(key))
	if raw == "" {
		return fallback
	}
	return e.parseInt(key, raw, fallback)
}

func (e *Env) DefaultBool(key string, fallback bool) bool {
	raw := strings.TrimSpace(os.Getenv(key))
	if raw == "" {
		return fallback
	}

	value, err := strconv.ParseBool(raw)
	if err != nil {
		e.invalid = append(e.invalid, fmt.Sprintf("%s=%q is not a boolean", key, raw))
		return fallback
	}
	return value
}

func (e *Env) DefaultDuration(key string, fallback time.Duration) time.Duration {
	raw := strings.TrimSpace(os.Getenv(key))
	if raw == "" {
		return fallback
	}

	value, err := time.ParseDuration(raw)
	if err != nil {
		e.invalid = append(e.invalid, fmt.Sprintf("%s=%q is not a duration", key, raw))
		return fallback
	}
	return value
}

func (e *Env) parseInt(key, raw string, onError int) int {
	value, err := strconv.Atoi(raw)
	if err != nil {
		e.invalid = append(e.invalid, fmt.Sprintf("%s=%q is not a number", key, raw))
		return onError
	}
	return value
}

func (e *Env) Err() error {
	var problems []string

	switch len(e.missing) {
	case 0:
	case 1:
		problems = append(problems, fmt.Sprintf("%s is not set", e.missing[0]))
	default:
		problems = append(problems, fmt.Sprintf("%s are not set", strings.Join(e.missing, ", ")))
	}

	problems = append(problems, e.invalid...)

	if len(problems) == 0 {
		return nil
	}
	return fmt.Errorf("%s", strings.Join(problems, "; "))
}
