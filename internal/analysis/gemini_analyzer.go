package analysis

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"golang.org/x/time/rate"
	"google.golang.org/genai"
)

type GeminiAnalyzer struct {
	client  *genai.Client
	config  *genai.GenerateContentConfig
	limiter *rate.Limiter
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

	analyzer := &GeminiAnalyzer{client: client, config: config}

	if options.RequestsPerMinute > 0 {
		// Burst of one: workers queue on the limiter rather than firing a
		// clump of calls that the quota rejects.
		analyzer.limiter = rate.NewLimiter(rate.Limit(float64(options.RequestsPerMinute)/60.0), 1)
	}

	return analyzer, nil
}

func (analyzer *GeminiAnalyzer) ExtractEvents(ctx context.Context, req EventExtractionRequest) ([]InferredEvent, error) {
	if analyzer.limiter != nil {
		if err := analyzer.limiter.Wait(ctx); err != nil {
			return nil, fmt.Errorf("waiting for model rate limit: %w", err)
		}
	}

	var b strings.Builder

	fmt.Fprintf(&b, "Source of text: %s\n", req.Source)
	if req.Area != "" {
		// Framed as disambiguation rather than as a location, so the model
		// resolves "Via Qualcosa" to the right city without inventing a
		// location for text that names none.
		fmt.Fprintf(&b, "Area covered by this source: %s (use it to disambiguate place names mentioned in the text; do NOT use it as the location of an event that names no place)\n", req.Area)
	}
	if req.Timezone != "" {
		fmt.Fprintf(&b, "Timezone of this source: %s (times in the text are local to this zone)\n", req.Timezone)
	}
	fmt.Fprintf(&b, "Global Reference Date: %s (Use this as the baseline to resolve relative dates like \"today\" or \"tomorrow\". It carries the local UTC offset - emit start_time and end_time with that same offset. If the text contains its own inline timestamps, prioritize those).\n", req.ReferenceDate)
	fmt.Fprintf(&b, "Text to analyze: %q\n", req.Text)

	resp, err := analyzer.client.Models.GenerateContent(ctx, req.Model, genai.Text(b.String()), analyzer.config)
	if err != nil {
		return nil, fmt.Errorf("API call failed: %v", err)
	}

	var extractedEvents []InferredEvent

	if resp != nil {
		err := json.Unmarshal([]byte(resp.Text()), &extractedEvents)
		if err != nil {
			return nil, fmt.Errorf("failed to unmarshal JSON: %v", err)
		}

		return extractedEvents, nil
	}

	return nil, fmt.Errorf("empty response from model")
}

func mapToGenaiSchema(schema InferredEventField) *genai.Schema {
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
