// Command analyzer reads the documents the collector wrote and extracts events
// from them.
//
// The file directory is a stand-in for the broker: the collector writes
// documents there, this reads them back. Once NATS is in place the source
// becomes a subscription and the sink becomes the event store, but the work in
// between - hand the text to the model, get InferredEvents - stays the same.
package main

import (
	"bufio"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"vita/internal/analysis"
	"vita/internal/collector"
)

const (
	documentsDir = "data/documents"
	eventsDir    = "data/events"
)

// Extraction pairs a document with what the model found in it, so a result can
// be traced back to the text and the source page it came from.
type Extraction struct {
	Document  collector.Document       `json:"document"`
	Events    []analysis.InferredEvent `json:"events"`
	Model     string                   `json:"model"`
	LatencyMS int64                    `json:"latency_ms"`
	Error     string                   `json:"error,omitempty"`
}

func main() {
	var (
		limit   = flag.Int("limit", 10, "documents to analyze (0 means all)")
		model   = flag.String("model", "gemini-3.1-flash-lite", "model to extract with")
		kind    = flag.String("kind", "", "only analyze documents of this kind")
		verbose = flag.Bool("v", false, "print each extracted event")
	)
	flag.Parse()

	apiKey := geminiKey()
	if apiKey == "" {
		log.Fatal("GEMINI_API_KEY is not set (checked the environment and .env)")
	}

	documents, err := loadDocuments(documentsDir, *kind, *limit)
	if err != nil {
		log.Fatal(err)
	}
	if len(documents) == 0 {
		log.Fatalf("no documents in %s - run the collector first", documentsDir)
	}

	ctx := context.Background()
	analyzer, err := analysis.NewAnalyzer(ctx, analysis.AnalyzerTypeGemini, apiKey)
	if err != nil {
		log.Fatalf("cannot build analyzer: %v", err)
	}

	log.Printf("analyzing %d documents with %s", len(documents), *model)

	if err := os.MkdirAll(eventsDir, 0o755); err != nil {
		log.Fatalf("creating %s: %v", eventsDir, err)
	}

	var totalEvents, failed, empty int
	started := time.Now()

	for i, doc := range documents {
		result := analyze(analyzer, doc, *model)

		switch {
		case result.Error != "":
			failed++
			log.Printf("[%d/%d] %s: %s", i+1, len(documents), doc.ExternalID, result.Error)
		case len(result.Events) == 0:
			empty++
			log.Printf("[%d/%d] %s (%s): no event", i+1, len(documents), doc.ExternalID, doc.Kind)
		default:
			totalEvents += len(result.Events)
			log.Printf("[%d/%d] %s (%s): %d event(s) in %dms",
				i+1, len(documents), doc.ExternalID, doc.Kind, len(result.Events), result.LatencyMS)
			if *verbose {
				printEvents(result.Events)
			}
		}

		if err := storeExtraction(result); err != nil {
			log.Printf("  storing %s: %v", doc.ExternalID, err)
		}
	}

	log.Printf("done in %s: %d documents, %d events, %d with nothing, %d failed",
		time.Since(started).Round(time.Second), len(documents), totalEvents, empty, failed)
}

func analyze(analyzer analysis.Analyzer, doc collector.Document, model string) Extraction {
	started := time.Now()

	// ReferenceDate is what lets the model resolve "domani" and "stasera" in the
	// prose; Source gives it the context the prompt asks for.
	events, err := analyzer.Extract(doc.Text, doc.Source, doc.ReferenceDate, model)

	result := Extraction{
		Document:  doc,
		Events:    events,
		Model:     model,
		LatencyMS: time.Since(started).Milliseconds(),
	}
	if err != nil {
		result.Error = err.Error()
	}
	return result
}

func printEvents(events []analysis.InferredEvent) {
	for _, e := range events {
		fmt.Printf("      %s\n", e.Title)
		fmt.Printf("        when:  %s", orDash(e.StartTime))
		if e.EndTime != "" {
			fmt.Printf(" -> %s", e.EndTime)
		}
		fmt.Printf("  (%s, %s)\n", orDash(e.StartTimePrecision), orDash(e.DurationType))
		fmt.Printf("        where: %s\n", orDash(e.Location))
		fmt.Printf("        what:  %s\n", orDash(strings.Join(e.Categories, ", ")))
	}
}

func orDash(s string) string {
	if strings.TrimSpace(s) == "" {
		return "-"
	}
	return s
}

// loadDocuments reads the collector's output. Sorted by name so a rerun with
// the same limit analyzes the same documents.
func loadDocuments(dir, kind string, limit int) ([]collector.Document, error) {
	paths, err := filepath.Glob(filepath.Join(dir, "*.json"))
	if err != nil {
		return nil, err
	}
	sort.Strings(paths)

	var documents []collector.Document
	for _, path := range paths {
		data, err := os.ReadFile(path)
		if err != nil {
			return nil, fmt.Errorf("reading %s: %w", path, err)
		}

		var doc collector.Document
		if err := json.Unmarshal(data, &doc); err != nil {
			return nil, fmt.Errorf("parsing %s: %w", path, err)
		}
		if kind != "" && doc.Kind != kind {
			continue
		}

		documents = append(documents, doc)
		if limit > 0 && len(documents) >= limit {
			break
		}
	}
	return documents, nil
}

// storeExtraction stands in for writing events to the database. Named after the
// document so re-analyzing overwrites rather than accumulating.
func storeExtraction(result Extraction) error {
	payload, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		return err
	}

	name := fmt.Sprintf("events_%s.json", strings.ReplaceAll(result.Document.ExternalID, ":", "-"))
	return os.WriteFile(filepath.Join(eventsDir, name), payload, 0o644)
}

// geminiKey prefers the environment and falls back to .env, so the binary runs
// the same way by hand as it does from make.
func geminiKey() string {
	if key := os.Getenv("GEMINI_API_KEY"); key != "" {
		return key
	}

	f, err := os.Open(".env")
	if err != nil {
		return ""
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		key, value, found := strings.Cut(scanner.Text(), "=")
		if found && strings.TrimSpace(key) == "GEMINI_API_KEY" {
			return strings.Trim(strings.TrimSpace(value), `"'`)
		}
	}
	return ""
}
