package fvgcomune

import (
	"context"
	"fmt"
	"log"
	"strings"
	"time"

	"outsighter/internal/collector"
)

func ParsePageTypes(raw string) map[string]bool {
	keep := make(map[string]bool)
	for _, t := range strings.Split(raw, ",") {
		if t = strings.TrimSpace(t); t != "" {
			keep[t] = true
		}
	}
	return keep
}

type FvgComuneCollector struct {
	options map[string]string

	// Parsed once here rather than by keeps() on every article: page_types is
	// fixed for the collector's whole lifetime, and emitContent calls keeps()
	// once per article, which is the same class of mistake as re-querying an
	// unchanging value on every loop iteration instead of once up front.
	keepPageTypes map[string]bool
}

func New(options map[string]string) *FvgComuneCollector {
	pageTypes := options["page_types"]
	if pageTypes == "" {
		pageTypes = "press_release,notice,content"
	}

	return &FvgComuneCollector{
		options:       options,
		keepPageTypes: ParsePageTypes(pageTypes),
	}
}

func (c *FvgComuneCollector) Collect(ctx context.Context, params collector.Params, emit collector.Emit) error {
	istat := c.options["istat"]
	if istat == "" {
		return fmt.Errorf("missing istat option")
	}

	lang := c.options["lang"]
	if lang == "" {
		lang = "it"
	}

	baseURL := c.options["base_url"]
	reqTimeout := 30 * time.Second
	if t, ok := c.options["request_timeout"]; ok {
		if parsed, err := time.ParseDuration(t); err == nil {
			reqTimeout = parsed
		}
	}
	delay := 150 * time.Millisecond
	if t, ok := c.options["delay"]; ok {
		if parsed, err := time.ParseDuration(t); err == nil {
			delay = parsed
		}
	}

	location, err := params.Scope.Location()
	if err != nil {
		log.Printf("fvgcomune: %v, falling back to UTC", err)
	}

	api := newClient(baseURL, istat, lang, reqTimeout, delay)
	run := &sourceRun{
		collector: c,
		since:     params.Since,
		location:  location,
		scope:     params.Scope,
		api:       api,
		seen:      make(map[int]bool),
		emit:      emit,
	}

	events, err := api.fetchEvents(ctx)
	if err != nil {
		return fmt.Errorf("events feed: %w", err)
	}
	for _, a := range events {
		if err := run.emitEvent(a); err != nil {
			return err
		}
	}

	index, err := api.fetchCategoryIndex(ctx)
	if err != nil {
		return fmt.Errorf("category index: %w", err)
	}

	for _, cat := range index.Categories {
		if err := ctx.Err(); err != nil {
			return err
		}
		articles, err := api.fetchCategory(ctx, cat.ID)
		if err != nil {
			log.Printf("fvgcomune: category %d (%s): %v", cat.ID, cat.Title, err)
			continue
		}
		if err := run.emitContent(articles); err != nil {
			return err
		}
	}

	news, err := api.fetchNews(ctx)
	if err != nil {
		log.Printf("fvgcomune: news feed: %v", err)
	} else if err := run.emitContent(news); err != nil {
		return err
	}

	return nil
}

type sourceRun struct {
	collector *FvgComuneCollector
	since     time.Time
	location  *time.Location
	scope     collector.Scope
	api       *client
	seen      map[int]bool
	emit      collector.Emit
}

func (r *sourceRun) externalID(articleID int) string {
	return fmt.Sprintf("%s:%d", r.collector.options["istat"], articleID)
}

func (r *sourceRun) emitEvent(a eventArticle) error {
	if r.seen[a.ID] {
		return nil
	}

	text := buildEventText(a, r.location)
	refDate := firstNonEmpty(
		normalizeDate(a.PublishedDate, r.location),
		normalizeDate(a.Date, r.location),
		normalizeDate(a.StartEventDate, r.location),
	)
	if text == "" || refDate == "" {
		return nil
	}

	freshness := firstNonEmpty(
		normalizeDate(a.EndEventDate, r.location),
		normalizeDate(a.StartEventDate, r.location),
		refDate,
	)
	if !r.withinWindow(freshness) {
		return nil
	}

	r.seen[a.ID] = true

	return r.emit(collector.Document{
		ExternalID:    r.externalID(a.ID),
		ContentHash:   eventSourceHash(a),
		Kind:          "event",
		SourceURL:     r.api.absoluteURL(a.FullURL),
		ReferenceDate: refDate,
		Text:          text,
		Scope:         r.scope,
	})
}

func (r *sourceRun) emitContent(articles []contentArticle) error {
	for _, a := range articles {
		if r.seen[a.ID] {
			continue
		}
		// Articles reached through the flat feeds carry no page_type; the
		// filter only applies to the ones that declare it.
		if a.PageType != "" && !r.collector.keeps(a.PageType) {
			continue
		}

		text := buildContentText(a)
		refDate := normalizeDate(a.PublishedDate, r.location)
		if text == "" || refDate == "" {
			continue
		}
		if !r.withinWindow(refDate) {
			continue
		}

		r.seen[a.ID] = true

		kind := a.PageType
		if kind == "" {
			kind = "news"
		}

		err := r.emit(collector.Document{
			ExternalID:    r.externalID(a.ID),
			ContentHash:   contentSourceHash(a),
			Kind:          kind,
			SourceURL:     r.api.absoluteURL(a.FullURL),
			ReferenceDate: refDate,
			Text:          text,
			Scope:         r.scope,
		})
		if err != nil {
			return err
		}
	}
	return nil
}

func (c *FvgComuneCollector) keeps(pageType string) bool {
	return len(c.keepPageTypes) == 0 || c.keepPageTypes[pageType]
}

// withinWindow reports whether a normalized stamp is at or after the cutoff.
// Items with an unparseable date are kept rather than silently dropped.
//
// The stamp carries an offset by now, so this compares instants rather than
// wall clocks and the cutoff means the same thing regardless of the zone the
// process runs in.
func (r *sourceRun) withinWindow(stamp string) bool {
	if r.since.IsZero() || stamp == "" {
		return true
	}
	t, err := time.Parse(time.RFC3339, stamp)
	if err != nil {
		return true
	}
	return !t.Before(r.since)
}
