package analysis

import "outsighter/internal/collector"

type EventExtraction struct {
	Document  collector.Document `json:"document"`
	Events    []InferredEvent    `json:"events"`
	Model     string             `json:"model"`
	LatencyMS int64              `json:"latency_ms"`
	Error     string             `json:"error,omitempty"`
}
