package fvgcomune

import (
	"context"
	"fmt"
	"log"
	"strings"
	"time"

	"vita/internal/collector"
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
}

func New(options map[string]string) *FvgComuneCollector {
	return &FvgComuneCollector{
		options: options,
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

	api := newClient(baseURL, istat, lang, reqTimeout, delay)
	run := &sourceRun{
		collector: c,
		since:     params.Since,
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

	text := buildEventText(a)
	refDate := firstNonEmpty(normalizeDate(a.PublishedDate), normalizeDate(a.Date), normalizeDate(a.StartEventDate))
	if text == "" || refDate == "" {
		return nil
	}

	// A multi-day event that opened before the cutoff may still be running, so
	// judge events by when they end rather than when they were posted.
	freshness := firstNonEmpty(normalizeDate(a.EndEventDate), normalizeDate(a.StartEventDate), refDate)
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
		refDate := normalizeDate(a.PublishedDate)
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
		})
		if err != nil {
			return err
		}
	}
	return nil
}

func (c *FvgComuneCollector) keeps(pageType string) bool {
	val := c.options["page_types"]
	if val == "" {
		val = "press_release,notice,content"
	}
	keep := ParsePageTypes(val)
	return len(keep) == 0 || keep[pageType]
}

// withinWindow reports whether an ISO8601 stamp is at or after the cutoff.
// Items with an unparseable date are kept rather than silently dropped.
func (r *sourceRun) withinWindow(stamp string) bool {
	if r.since.IsZero() || stamp == "" {
		return true
	}
	t, err := time.Parse("2006-01-02T15:04:05", stamp)
	if err != nil {
		return true
	}
	return !t.Before(r.since)
}
