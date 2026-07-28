package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"

	"vita/internal/collector"
	"vita/internal/collector/fvgcomune"

	"github.com/goccy/go-yaml"
)

const (
	sourcesPath  = "config/sources.yml"
	documentsDir = "data/documents"
)

type sourceConfig struct {
	Name      string            `yaml:"name"`
	Collector string            `yaml:"collector"`
	Interval  string            `yaml:"interval"`
	Params    map[string]string `yaml:"params"`
}

type sourcesFile struct {
	Sources []sourceConfig `yaml:"sources"`
}

// TODO: remove, use database
var lastRuns = map[string]time.Time{
	"Comune di Trieste": time.Now().Add(-7 * 24 * time.Hour),
	"Comune di Gorizia": time.Now().Add(-7 * 24 * time.Hour),
}

func main() {
	ctx := context.Background()

	sources, err := loadSources(sourcesPath)
	if err != nil {
		log.Fatal(err)
	}

	collectorsRegistry := initCollectors(sources)

	for {
		now := time.Now()

		for _, source := range sources {
			interval, err := time.ParseDuration(source.Interval)
			if err != nil {
				log.Printf("%s: invalid interval %q: %v", source.Name, source.Interval, err)
				continue
			}

			lastRun := lastRuns[source.Name]
			if now.Sub(lastRun) < interval {
				log.Printf("%s: not due, last ran %s ago (interval %s)",
					source.Name, now.Sub(lastRun).Round(time.Second), interval)
				continue
			}

			collectr, ok := collectorsRegistry[source.Name]
			if !ok {
				log.Printf("%s: no collector registered as %q", source.Name, source.Collector)
				continue
			}

			params := collector.Params{
				Since: lastRun,
			}

			var collected, stored int
			err = collectr.Collect(ctx, params, func(document collector.Document) error {
				collected++
				if err := storeDocument(document, source, source.Collector); err != nil {
					return err
				}
				if document.Text == "" {
					return nil
				}
				stored++

				return publishForAnalysis(document, source)
			})
			if err != nil {
				log.Printf("%s - %s: collect failed: %v", source.Collector, source.Name, err)
				continue
			}

			lastRuns[source.Name] = now

			log.Printf("%s - %s: %d collected, %d new, since %s",
				source.Collector, source.Name, collected, stored, lastRun.Format(time.RFC3339))
		}

		// TODO: make variable
		time.Sleep(1 * time.Minute)
	}
}

var collectorFactories = map[string]func(options map[string]string) collector.Collector{
	"fvgcomune": func(options map[string]string) collector.Collector { return fvgcomune.New(options) },
}

func initCollectors(sources []sourceConfig) map[string]collector.Collector {
	collectors := make(map[string]collector.Collector)

	for _, source := range sources {
		if factory, ok := collectorFactories[source.Collector]; ok {
			collectors[source.Name] = factory(source.Params)
		}
	}

	return collectors
}

func loadSources(path string) ([]sourceConfig, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("reading sources: %w", err)
	}

	var file sourcesFile
	if err := yaml.Unmarshal(data, &file); err != nil {
		return nil, fmt.Errorf("parsing sources: %w", err)
	}
	return file.Sources, nil
}

func alreadyCollected(document collector.Document) bool {
	return false
}

func storeDocument(document collector.Document, source sourceConfig, collectorName string) error {
	document.Collector = collectorName
	document.Source = source.Name

	if alreadyCollected(document) {
		return nil
	}

	// TODO: replace with db persistence
	payload, err := json.MarshalIndent(document, "", "  ")
	if err != nil {
		return fmt.Errorf("encoding %s: %w", document.ExternalID, err)
	}

	if err := os.MkdirAll(documentsDir, 0o755); err != nil {
		return fmt.Errorf("creating %s: %w", documentsDir, err)
	}

	name := fmt.Sprintf("doc_%s.json", strings.ReplaceAll(document.ContentHash, ":", "-"))
	path := filepath.Join(documentsDir, name)
	if err := os.WriteFile(path, payload, 0o644); err != nil {
		return fmt.Errorf("writing %s: %w", path, err)
	}

	return nil
}

func publishForAnalysis(document collector.Document, source sourceConfig) error {
	return nil
}
