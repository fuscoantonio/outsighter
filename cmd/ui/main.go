package main

import (
	"log"

	"outsighter/internal/ui/server"
)

func main() {
	log.Println("Starting UI server...")
	server.Initialize()
}
