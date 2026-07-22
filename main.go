package main

import (
	"log"
	"os"
	"vita/api"

	"github.com/gin-gonic/gin"
)

func main() {
	router := gin.Default()

	router.POST("/events/analyze", api.AnalyzeText)

	port := ":" + os.Getenv("SERVER_PORT")
	log.Printf("Server listening on port %s", port)
	if err := router.Run(port); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}
