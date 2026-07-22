package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"vita/analyzer"
)

type AnalyzeRequest struct {
	Text          string `json:"text"`
	Source        string `json:"source"`
	ReferenceDate string `json:"referenceDate"`
}

func main() {
	ctx := context.Background()

	// Initialize the analyzer
	geminiAnalyzer, err := analyzer.NewAnalyzer(ctx, analyzer.AnalyzerTypeGemini, "GEMINI_TOKEN")
	if err != nil {
		log.Fatalf("error creating analyzer: %v", err)
	}

	// Define the /analyze HTTP endpoint
	http.HandleFunc("/analyze", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Method not allowed. Use POST.", http.StatusMethodNotAllowed)
			return
		}

		var req AnalyzeRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "Bad request: invalid JSON payload", http.StatusBadRequest)
			return
		}

		if req.Text == "" || req.Source == "" || req.ReferenceDate == "" {
			http.Error(w, "Bad request: text, source, and referenceDate are required", http.StatusBadRequest)
			return
		}

		log.Printf("Received analysis request from source: %s", req.Source)

		// Call the analyzer
		events, err := geminiAnalyzer.Extract(req.Text, req.Source, req.ReferenceDate, "gemini-3.1-flash-lite")
		if err != nil {
			log.Printf("Error extracting event: %v", err)
			http.Error(w, "Internal server error during analysis", http.StatusInternalServerError)
			return
		}

		// Log the extracted events
		if len(events) != 0 {
			log.Printf("Detected %d events:", len(events))
			for _, e := range events {
				log.Printf(" - Title: %s | Start: %s | Location: %s", e.Title, e.StartTime, e.Location)
			}
		} else {
			log.Println("No event detected in the text.")
		}

		// Return a success response
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"message":     "Analysis completed successfully",
			"eventsCount": len(events),
		})
	})

	port := ":8080"
	log.Printf("Server listening on port %s", port)
	if err := http.ListenAndServe(port, nil); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}
