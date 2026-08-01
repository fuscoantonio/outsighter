package config

import "fmt"

const DefaultNatsPort = "4222"

func NatsURL(host, port string) string {
	return fmt.Sprintf("nats://%s:%s", host, port)
}
