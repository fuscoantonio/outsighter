package analyzer

import (
	"vita/event"
)

type AnalyzerType string

const (
	AnalyzerTypeGemini AnalyzerType = "gemini"
)

type Analyzer interface {
	Extract(text string, source string, referenceDate string, model string) ([]event.InferredEvent, error)
}

type FieldDefinition struct {
	Type        string
	Description string
	Items       *FieldDefinition           // Used ONLY if Type is array
	Properties  map[string]FieldDefinition // Used ONLY if Type is object
}

type AnalyzerOptions struct {
	Instructions string
	Schema       FieldDefinition
}
