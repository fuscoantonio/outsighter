package server

import (
	"vita/internal/handler"

	"github.com/gin-gonic/gin"
)

func SetupAnalysisRoutes(router *gin.Engine) {
	router.POST("/events/analyze", handler.AnalyzeText)
}
