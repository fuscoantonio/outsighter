package server

import (
	"log"
	"os"

	"github.com/gin-gonic/gin"
)

var Router *gin.Engine

func Initialize() {
	Router = gin.Default()

	SetupAnalysisRoutes(Router)

	port := ":" + os.Getenv("SERVER_PORT")
	if err := Router.Run(port); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}
