package main

import (
	"context"
	"encoding/json"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"outsighter/internal/analysis"
	"outsighter/internal/bus"
	"outsighter/internal/cache"
	"outsighter/internal/event"
	eventstore "outsighter/internal/event/store"
	"outsighter/internal/geocode"
)

const durableName = "event"

func main() {
	cfg, err := event.LoadConfig()
	if err != nil {
		log.Fatal(err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	store, err := eventstore.New(ctx, cfg.EventsDSN)
	if err != nil {
		log.Fatal(err)
	}
	defer store.Close()

	if len(os.Args) > 1 && os.Args[1] == "-reresolve" {
		timezone := "UTC"
		if len(os.Args) > 2 {
			timezone = os.Args[2]
		}
		result, err := store.Reresolve(ctx, timezone)
		if err != nil {
			log.Fatal(err)
		}
		log.Printf("rebuilt: %d mention(s) -> %d event(s), %d merged", result.Mentions, result.Events, result.Merged)
		return
	}

	geocoder := geocode.NewNominatimGeocoder(cfg.GeocoderBaseURL, cfg.GeocoderUserAgent, cfg.GeocoderRequestsPerSecond)

	points, err := cache.NewMemory[string, geocode.Point](8192)
	if err != nil {
		log.Fatal(err)
	}

	resolver := event.NewResolver(store, geocoder, points)

	broker, err := bus.Connect(ctx, cfg.NatsURL)
	if err != nil {
		log.Fatal(err)
	}
	defer broker.Close()

	if err := broker.EnsureStream(ctx, bus.StreamExtractions, bus.SubjectEventsExtracted); err != nil {
		log.Fatal(err)
	}

	handle := func(ctx context.Context, data []byte) error {
		var extraction analysis.EventExtraction
		if err := json.Unmarshal(data, &extraction); err != nil {
			log.Printf("undecodable extraction, dropping: %v", err)
			return nil
		}

		result, err := resolver.Save(ctx, extraction)
		if err != nil {
			log.Printf("%s: %v", extraction.Document.ExternalID, err)
			return err
		}

		if result.Mentions > 0 {
			log.Printf("%s: %d mention(s), %d event(s), %d merged, %d already known",
				extraction.Document.ExternalID, result.Mentions, result.Events, result.Merged, result.Skipped)
		}
		return nil
	}

	options := bus.DefaultConsumerOptions()
	options.Workers = cfg.Workers
	options.AckWait = 5 * time.Minute

	drain, err := broker.Consume(ctx, bus.StreamExtractions, durableName, options, handle)
	if err != nil {
		log.Fatal(err)
	}
	defer drain()

	if pending, err := store.UngeocodedEvents(ctx); err == nil && pending > 0 {
		log.Printf("%d event(s) have no coordinates yet", pending)
	}

	log.Printf("event ready: draining %s, %d worker(s)", bus.SubjectEventsExtracted, options.Workers)

	<-ctx.Done()
	log.Print("shutting down, finishing in-flight work")
}
