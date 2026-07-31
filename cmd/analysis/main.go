package main

import (
	"context"
	"encoding/json"
	"flag"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"vita/internal/analysis"
	"vita/internal/bus"
	"vita/internal/collector"
	"vita/internal/collector/store"
)

const durableName = "analysis"

func main() {
	var (
		model   = flag.String("model", "gemini-3.1-flash-lite", "model to extract with")
		verbose = flag.Bool("v", false, "print each extracted event")
	)
	flag.Parse()

	cfg, err := analysis.LoadConfig()
	if err != nil {
		log.Fatal(err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	analyzer, err := analysis.NewAnalyzer(ctx, analysis.AnalyzerTypeGemini, cfg.GeminiAPIKey)
	if err != nil {
		log.Fatalf("cannot build analyzer: %v", err)
	}

	documents, err := store.New(ctx, cfg.CollectionDSN)
	if err != nil {
		log.Fatal(err)
	}
	defer documents.Close()

	broker, err := bus.Connect(ctx, cfg.NatsURL)
	if err != nil {
		log.Fatal(err)
	}
	defer broker.Close()

	if err := broker.EnsureStream(ctx, bus.StreamDocuments, bus.SubjectDocumentsRaw); err != nil {
		log.Fatal(err)
	}
	if err := broker.EnsureStream(ctx, bus.StreamExtractions, bus.SubjectEventsExtracted); err != nil {
		log.Fatal(err)
	}

	worker := &worker{
		analyzer:  analyzer,
		documents: documents,
		broker:    broker,
		model:     *model,
		verbose:   *verbose,
	}

	drain, err := broker.Consume(ctx, bus.StreamDocuments, durableName, worker.handle)
	if err != nil {
		log.Fatal(err)
	}
	defer drain()

	log.Printf("analysis ready: draining %s with %s", bus.SubjectDocumentsRaw, *model)

	<-ctx.Done()
	log.Print("shutting down, finishing in-flight work")
}

type worker struct {
	analyzer  analysis.Analyzer
	documents *store.Store
	broker    *bus.Bus
	model     string
	verbose   bool
}

func (w *worker) handle(ctx context.Context, data []byte) error {
	var doc collector.Document
	if err := json.Unmarshal(data, &doc); err != nil {
		log.Printf("undecodable document, dropping: %v", err)
		return nil
	}

	started := time.Now()
	events, err := w.analyzer.ExtractEvents(ctx, analysis.EventExtractionRequest{
		Text:          doc.Text,
		Source:        doc.Source,
		ReferenceDate: doc.ReferenceDate,
		Area:          doc.Scope.Label,
		Timezone:      doc.Scope.Timezone,
		Model:         w.model,
	})
	if err != nil {
		log.Printf("%s: extraction failed: %v", doc.ExternalID, err)
		return err
	}

	extraction := analysis.EventExtraction{
		Document:  doc,
		Events:    events,
		Model:     w.model,
		LatencyMS: time.Since(started).Milliseconds(),
	}

	id := doc.Collector + "/" + doc.ExternalID + "/" + doc.ContentHash
	if err := w.broker.Publish(ctx, bus.SubjectEventsExtracted, id, extraction); err != nil {
		return err
	}

	if err := w.documents.MarkAnalyzed(ctx, doc.Collector, doc.ExternalID, doc.ContentHash); err != nil {
		log.Printf("%s: %v", doc.ExternalID, err)
	}

	switch {
	case len(events) == 0:
		log.Printf("%s (%s): no event in %dms", doc.ExternalID, doc.Kind, extraction.LatencyMS)
	default:
		log.Printf("%s (%s): %d event(s) in %dms", doc.ExternalID, doc.Kind, len(events), extraction.LatencyMS)
		if w.verbose {
			for _, e := range events {
				log.Printf("    %s | %s | %s", e.Title, orDash(e.StartTime), orDash(e.Location))
			}
		}
	}

	return nil
}

func orDash(s string) string {
	if s == "" {
		return "-"
	}
	return s
}
