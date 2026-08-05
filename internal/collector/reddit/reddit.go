package reddit

import (
	"context"
	"encoding/xml"
	"fmt"
	"net/http"
	"strings"
	"time"

	"outsighter/internal/collector"
)

const (
	defaultBaseURL   = "https://www.reddit.com"
	defaultListing   = "new"
	defaultUserAgent = "outsighter/1.0 (+https://outsighter.it)"
	defaultTimeout   = 20 * time.Second
)

type Collector struct {
	options map[string]string
	client  *http.Client
}

func New(options map[string]string) *Collector {
	return &Collector{
		options: options,
		client:  &http.Client{Timeout: defaultTimeout},
	}
}

type feed struct {
	Entries []entry `xml:"entry"`
}

type entry struct {
	ID      string `xml:"id"`
	Title   string `xml:"title"`
	Updated string `xml:"updated"`
	Content string `xml:"content"`
	Link    struct {
		Href string `xml:"href,attr"`
	} `xml:"link"`
	Author struct {
		Name string `xml:"name"`
	} `xml:"author"`
}

func (c *Collector) Collect(ctx context.Context, params collector.Params, emit collector.Emit) error {
	subreddit := strings.TrimSpace(c.options["subreddit"])
	if subreddit == "" {
		return fmt.Errorf("reddit: subreddit is required")
	}

	parsed, err := c.fetch(ctx, subreddit)
	if err != nil {
		return err
	}

	for _, item := range parsed.Entries {
		posted, err := time.Parse(time.RFC3339, item.Updated)
		if err != nil {
			continue
		}
		if !params.Since.IsZero() && posted.Before(params.Since) {
			continue
		}

		text := buildText(item)
		if strings.TrimSpace(text) == "" {
			continue
		}

		document := collector.Document{
			ExternalID:    externalID(subreddit, item.ID),
			ContentHash:   sourceHash(item),
			Kind:          "post",
			SourceURL:     item.Link.Href,
			ReferenceDate: posted.Format(time.RFC3339),
			Text:          text,
			Scope:         params.Scope,
		}
		if err := emit(document); err != nil {
			return err
		}
	}

	return nil
}

func (c *Collector) fetch(ctx context.Context, subreddit string) (feed, error) {
	base := strings.TrimRight(firstNonEmpty(c.options["base_url"], defaultBaseURL), "/")
	listing := firstNonEmpty(c.options["listing"], defaultListing)
	url := fmt.Sprintf("%s/r/%s/%s/.rss", base, subreddit, listing)

	request, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return feed{}, fmt.Errorf("reddit: building request for %s: %w", subreddit, err)
	}
	request.Header.Set("User-Agent", firstNonEmpty(c.options["user_agent"], defaultUserAgent))

	response, err := c.client.Do(request)
	if err != nil {
		return feed{}, fmt.Errorf("reddit: fetching %s: %w", url, err)
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		return feed{}, fmt.Errorf("reddit: %s answered %d", url, response.StatusCode)
	}

	var parsed feed
	if err := xml.NewDecoder(response.Body).Decode(&parsed); err != nil {
		return feed{}, fmt.Errorf("reddit: decoding %s: %w", url, err)
	}
	return parsed, nil
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return value
		}
	}
	return ""
}
