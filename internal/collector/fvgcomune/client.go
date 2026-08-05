package fvgcomune

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// The FVG comune portals expose a small JSON API under /core/:
//
//	/core/events/{istat}/{lang}/              curated event calendar
//	/core/news/{istat}/{lang}/                press releases and notices
//	/core/categories/{istat}/{lang}/          category index (the id vocabulary)
//	/core/categories/{istat}/{lang}/{cat_id}/ articles filtered by category
//
// Only the categories module accepts an id segment; events and news 404 on it.
// Confirmed against Trieste (032006) and Gorizia (031007).

type client struct {
	baseURL string
	istat   string
	lang    string
	http    *http.Client
	delay   time.Duration
}

func newClient(baseURL, istat, lang string, timeout, delay time.Duration) *client {
	return &client{
		baseURL: strings.TrimRight(baseURL, "/"),
		istat:   istat,
		lang:    lang,
		http:    &http.Client{Timeout: timeout},
		delay:   delay,
	}
}

// categoryRef is the id vocabulary entry repeated throughout the API.
type categoryRef struct {
	ID    int    `json:"id"`
	Title string `json:"title"`
	Slug  string `json:"slug"`
}

// eventArticle comes from the events module, which carries real structured
// dates and a venue string alongside the prose.
type eventArticle struct {
	ID             int    `json:"id"`
	Title          string `json:"title"`
	Intro          string `json:"intro"`
	Description    string `json:"description"`
	EventLocation  string `json:"event_location"`
	StartEventDate string `json:"start_event_date"`
	EndEventDate   string `json:"end_event_date"`
	PublishedDate  string `json:"published_date"`
	Date           string `json:"date"`
	FullURL        string `json:"full_url"`
}

// contentArticle comes from the news and categories modules. It has no
// location field at all and no usable event dates - both live in the prose.
type contentArticle struct {
	ID            int           `json:"id"`
	Title         string        `json:"title"`
	Intro         string        `json:"intro"`
	Description   string        `json:"description"`
	PageType      string        `json:"page_type"`
	PublishedDate string        `json:"published_date"`
	FullURL       string        `json:"full_url"`
	Categories    []categoryRef `json:"categories"`
}

type eventsResponse struct {
	Articles []eventArticle `json:"articles"`
}

type newsResponse struct {
	Articles []contentArticle `json:"articles"`
}

type categoryIndexResponse struct {
	Categories []categoryRef    `json:"categories"`
	Items      []contentArticle `json:"items"`
}

type categoryDetailResponse struct {
	ID       int              `json:"id"`
	Name     string           `json:"name"`
	Articles []contentArticle `json:"articles"`
}

func (c *client) moduleURL(module string, segments ...string) string {
	url := fmt.Sprintf("%s/core/%s/%s/%s/", c.baseURL, module, c.istat, c.lang)
	for _, s := range segments {
		url += s + "/"
	}
	return url
}

func (c *client) getJSON(ctx context.Context, url string, into any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return fmt.Errorf("GET %s: %w", url, err)
	}

	resp, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("GET %s: %w", url, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("GET %s: unexpected status %d", url, resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("GET %s: reading body: %w", url, err)
	}

	if err := json.Unmarshal(body, into); err != nil {
		return fmt.Errorf("GET %s: decoding json: %w", url, err)
	}

	// Space out requests so a full category walk stays polite.
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(c.delay):
	}
	return nil
}

func (c *client) fetchEvents(ctx context.Context) ([]eventArticle, error) {
	var resp eventsResponse
	if err := c.getJSON(ctx, c.moduleURL("events"), &resp); err != nil {
		return nil, err
	}
	return resp.Articles, nil
}

func (c *client) fetchNews(ctx context.Context) ([]contentArticle, error) {
	var resp newsResponse
	if err := c.getJSON(ctx, c.moduleURL("news"), &resp); err != nil {
		return nil, err
	}
	return resp.Articles, nil
}

// fetchCategoryIndex returns the category id vocabulary. The items it also
// carries are all page_type "content"; the richer types only surface per id.
func (c *client) fetchCategoryIndex(ctx context.Context) (categoryIndexResponse, error) {
	var resp categoryIndexResponse
	err := c.getJSON(ctx, c.moduleURL("categories"), &resp)
	return resp, err
}

func (c *client) fetchCategory(ctx context.Context, id int) ([]contentArticle, error) {
	var resp categoryDetailResponse
	url := c.moduleURL("categories", fmt.Sprintf("%d", id))
	if err := c.getJSON(ctx, url, &resp); err != nil {
		return nil, err
	}
	return resp.Articles, nil
}

func (c *client) absoluteURL(path string) string {
	if path == "" {
		return c.baseURL
	}
	if strings.HasPrefix(path, "http") {
		return path
	}
	return c.baseURL + "/" + c.lang + "/" + strings.TrimLeft(path, "/")
}
