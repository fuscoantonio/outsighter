package server

import (
	"log"
	"os"

	"github.com/gin-gonic/gin"
)

func Initialize() {
	router := gin.Default()

	SetupAnalysisRoutes(router)

	port := ":" + os.Getenv("SERVER_PORT")
	if err := router.Run(port); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}
