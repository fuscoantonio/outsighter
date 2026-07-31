package config

import "fmt"

func NatsURL(host, port string) string {
	return fmt.Sprintf("nats://%s:%s", host, port)
}
