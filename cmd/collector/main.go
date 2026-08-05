package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"outsighter/internal/bus"
	"outsighter/internal/collector"
	collectorConfig "outsighter/internal/collector/config"
	"outsighter/internal/collector/fvgcomune"
	"outsighter/internal/collector/reddit"
	collectorStore "outsighter/internal/collector/store"

	"github.com/goccy/go-yaml"
)

type sourceConfig struct {
	Name         string            `yaml:"name"`
	Collector    string            `yaml:"collector"`
	Interval     string            `yaml:"interval"`
	Scope        collector.Scope   `yaml:"scope"`
	BackfillDays int               `yaml:"backfill_days"`
	Params       map[string]string `yaml:"params"`
}

type sourcesFile struct {
	Sources []sourceConfig `yaml:"sources"`
}

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	cfg, err := collectorConfig.LoadConfig()
	if err != nil {
		log.Fatal(err)
	}

	sources, err := loadSources(cfg)
	if err != nil {
		log.Fatal(err)
	}
	if len(sources) == 0 {
		log.Fatalf("no sources configured")
	}

	intervals, err := parseIntervals(sources)
	if err != nil {
		log.Fatal(err)
	}

	store, err := collectorStore.New(ctx, cfg.CollectionDSN)
	if err != nil {
		log.Fatal(err)
	}
	defer store.Close()

	broker, err := bus.Connect(ctx, cfg.NatsURL)
	if err != nil {
		log.Fatal(err)
	}
	defer broker.Close()

	if err := broker.EnsureStream(ctx, bus.StreamDocuments, bus.SubjectDocumentsRaw); err != nil {
		log.Fatal(err)
	}

	registry := initCollectors(sources)

	lastRuns, err := store.LastRuns(ctx)
	if err != nil {
		log.Fatal(err)
	}

	if undispatched, err := store.Undispatched(ctx); err == nil && undispatched > 0 {
		log.Printf("starting with %d document(s) recorded but not handed to the broker", undispatched)
	}

	log.Printf("collector ready: %d source(s), checking every %s", len(sources), cfg.CheckInterval)

	for {
		for _, source := range sources {
			if err := ctx.Err(); err != nil {
				log.Print("shutting down")
				return
			}
			runIfDue(ctx, source, registry, store, broker, lastRuns, intervals)
		}

		select {
		case <-ctx.Done():
			log.Print("shutting down")
			return
		case <-time.After(cfg.CheckInterval):
		}
	}
}

func runIfDue(
	ctx context.Context,
	source sourceConfig,
	registry map[string]collector.Collector,
	store *collectorStore.Store,
	broker *bus.Bus,
	lastRuns map[string]time.Time,
	intervals map[string]time.Duration,
) {
	interval := intervals[source.Name]
	lastRun, hasRun := lastRuns[source.Name]

	now := time.Now()
	if hasRun && now.Sub(lastRun) < interval {
		return
	}

	cutoff := lastRun
	if !hasRun {
		cutoff = now.AddDate(0, 0, -source.BackfillDays)
		log.Printf("%s: first run, collecting back to %s (%d days)",
			source.Name, cutoff.Format(time.DateOnly), source.BackfillDays)
	}

	collectr, found := registry[source.Name]
	if !found {
		log.Printf("%s: no collector registered as %q", source.Name, source.Collector)
		return
	}

	var collected, published int

	collectErr := collectr.Collect(ctx, collector.Params{Since: cutoff, Scope: source.Scope}, func(document collector.Document) error {
		collected++

		document.Collector = source.Collector
		document.Source = source.Name
		if document.Text == "" {
			return nil
		}

		saved, err := store.Save(ctx, document)
		if err != nil {
			return err
		}
		if !saved.NeedsDispatch() {
			return nil
		}

		id := fmt.Sprintf("%s/%s/%s", document.Collector, document.ExternalID, document.ContentHash)
		if err := broker.Publish(ctx, bus.SubjectDocumentsRaw, id, document); err != nil {
			return err
		}
		published++

		if err := store.MarkDispatched(ctx, document.Collector, document.ExternalID, document.ContentHash); err != nil {
			log.Printf("%s: %v", source.Name, err)
		}

		if saved.Changed {
			log.Printf("%s: %s was edited at the source, re-analyzing", source.Name, document.ExternalID)
		}
		return nil
	})

	if err := store.RecordRun(ctx, source.Name, source.Collector, now, collected, collectErr); err != nil {
		log.Printf("%s: %v", source.Name, err)
	}

	if collectErr != nil {
		log.Printf("%s - %s: collect failed: %v", source.Collector, source.Name, collectErr)
		return
	}

	lastRuns[source.Name] = now

	log.Printf("%s - %s: %d collected, %d published, since %s",
		source.Collector, source.Name, collected, published, cutoff.Format(time.RFC3339))
}

var collectorFactories = map[string]func(options map[string]string) collector.Collector{
	"fvgcomune": func(options map[string]string) collector.Collector { return fvgcomune.New(options) },
	"reddit":    func(options map[string]string) collector.Collector { return reddit.New(options) },
}

func initCollectors(sources []sourceConfig) map[string]collector.Collector {
	collectors := make(map[string]collector.Collector)

	for _, source := range sources {
		factory, ok := collectorFactories[source.Collector]
		if !ok {
			log.Printf("%s: unknown collector %q", source.Name, source.Collector)
			continue
		}
		collectors[source.Name] = factory(source.Params)
	}

	return collectors
}

func parseIntervals(sources []sourceConfig) (map[string]time.Duration, error) {
	intervals := make(map[string]time.Duration, len(sources))
	for _, source := range sources {
		interval, err := time.ParseDuration(source.Interval)
		if err != nil {
			return nil, fmt.Errorf("%s: invalid interval %q: %w", source.Name, source.Interval, err)
		}
		intervals[source.Name] = interval
	}
	return intervals, nil
}

func loadSources(cfg collectorConfig.Config) ([]sourceConfig, error) {
	var file sourcesFile
	if err := yaml.Unmarshal(cfg.Sources, &file); err != nil {
		return nil, fmt.Errorf("parsing sources: %w", err)
	}

	for i := range file.Sources {
		if file.Sources[i].BackfillDays <= 0 {
			file.Sources[i].BackfillDays = cfg.DefaultBackfillDays
		}
	}

	return file.Sources, nil
}
