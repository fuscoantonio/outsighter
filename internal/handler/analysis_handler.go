package handler

import (
	"context"
	"log"
	"net/http"
	"os"
	"vita/internal/service/analysis"

	"github.com/gin-gonic/gin"
)

type AnalyzeRequest struct {
	Text          string `json:"text" binding:"required"`
	Source        string `json:"source" binding:"required"`
	ReferenceDate string `json:"referenceDate" binding:"required"`
}

var geminiAnalyzer analysis.Analyzer

func init() {
	var err error
	geminiAnalyzer, err = analysis.NewAnalyzer(context.Background(), analysis.AnalyzerTypeGemini, os.Getenv("GEMINI_API_KEY"))

	if err != nil {
		log.Printf("Failed to initialize analyzer: %v", err)
	}
}

func AnalyzeText(c *gin.Context) {
	var req AnalyzeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Bad request: text, source, and referenceDate are required"})
		return
	}

	log.Printf("Received analysis request from source: %s", req.Source)

	events, err := geminiAnalyzer.Extract(req.Text, req.Source, req.ReferenceDate, "gemini-3.1-flash-lite")
	if err != nil {
		log.Printf("Error extracting event: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Internal server error during analysis"})
		return
	}

	if len(events) != 0 {
		log.Printf("Detected %d events:", len(events))
		for _, e := range events {
			log.Printf(" - Title: %s | Start: %s | Location: %s", e.Title, e.StartTime, e.Location)
		}
	} else {
		log.Println("No event detected in the text.")
	}

	c.JSON(http.StatusOK, gin.H{
		"message":     "Analysis completed successfully",
		"eventsCount": len(events),
	})
}
