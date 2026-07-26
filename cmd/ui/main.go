package main

import (
	"log"

	"vita/internal/ui/server"
)

func main() {
	log.Println("Starting UI server...")
	server.Initialize()
}
