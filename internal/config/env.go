package config

import (
	"fmt"
	"os"
	"strings"
)

type Env struct {
	missing []string
}

func (e *Env) Require(key string) string {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		e.missing = append(e.missing, key)
	}
	return value
}

func (e *Env) Err() error {
	switch len(e.missing) {
	case 0:
		return nil
	case 1:
		return fmt.Errorf("%s is not set", e.missing[0])
	default:
		return fmt.Errorf("%s are not set", strings.Join(e.missing, ", "))
	}
}
