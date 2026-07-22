package analyzer

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"vita/event"

	"google.golang.org/genai"
)

type GeminiAnalyzer struct {
	client *genai.Client
	ctx    context.Context
	config *genai.GenerateContentConfig
}

func newGeminiAnalyzer(ctx context.Context, apiKey string, options AnalyzerOptions) (*GeminiAnalyzer, error) {
	client, err := genai.NewClient(ctx, &genai.ClientConfig{
		APIKey: apiKey,
	})

	if err != nil {
		return nil, fmt.Errorf("failed to create client: %v", err)
	}

	config := &genai.GenerateContentConfig{
		ResponseMIMEType: "application/json",
		SystemInstruction: &genai.Content{
			Parts: []*genai.Part{{Text: options.Instructions}},
		},
		ResponseSchema: mapToGenaiSchema(options.Schema),
	}

	return &GeminiAnalyzer{client: client, ctx: ctx, config: config}, nil
}

func (analyzer *GeminiAnalyzer) Extract(text string, source string, referenceDate string, model string) ([]event.InferredEvent, error) {
	prompt := fmt.Sprintf(`Source of text: %s\n
	Global Reference Date: %s (Use this as the baseline to resolve relative dates like "today" or "tomorrow". If the text contains its own inline timestamps, prioritize those).
	Text to analyze: "%s"\n
	`, source, referenceDate, text)

	resp, err := analyzer.client.Models.GenerateContent(analyzer.ctx, model, genai.Text(prompt), analyzer.config)
	if err != nil {
		return nil, fmt.Errorf("API call failed: %v", err)
	}

	var extractedEvents []event.InferredEvent

	if resp != nil {
		err := json.Unmarshal([]byte(resp.Text()), &extractedEvents)
		if err != nil {
			return nil, fmt.Errorf("failed to unmarshal JSON: %v", err)
		}

		return extractedEvents, nil
	}

	return nil, fmt.Errorf("empty response from model")
}

func mapToGenaiSchema(schema FieldDefinition) *genai.Schema {
	genaiSchema := &genai.Schema{
		Type:        parseType(schema.Type),
		Description: schema.Description,
	}

	if schema.Type == "array" && schema.Items != nil {
		genaiSchema.Items = mapToGenaiSchema(*schema.Items)
	}

	if schema.Type == "object" && schema.Properties != nil {
		genaiSchema.Properties = make(map[string]*genai.Schema)
		for key, propField := range schema.Properties {
			genaiSchema.Properties[key] = mapToGenaiSchema(propField)
		}
	}

	return genaiSchema
}

func parseType(t string) genai.Type {
	switch strings.ToLower(t) {
	case "string":
		return genai.TypeString
	case "integer", "int":
		return genai.TypeInteger
	case "number", "float":
		return genai.TypeNumber
	case "boolean", "bool":
		return genai.TypeBoolean
	case "array", "list":
		return genai.TypeArray
	case "object", "map", "struct":
		return genai.TypeObject
	default:
		return genai.TypeUnspecified
	}
}
