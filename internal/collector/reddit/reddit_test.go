package reddit

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"outsighter/internal/collector"
)

// testdata/trieste.xml is three entries taken verbatim from r/Trieste.
func serveFeed(t *testing.T) (*httptest.Server, *[]string) {
	t.Helper()

	body, err := os.ReadFile("testdata/trieste.xml")
	if err != nil {
		t.Fatalf("reading the feed: %v", err)
	}

	var paths []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		paths = append(paths, r.URL.Path)
		if r.Header.Get("User-Agent") == "" {
			t.Error("reddit refuses requests without a user agent")
		}
		w.Header().Set("Content-Type", "application/atom+xml")
		_, _ = w.Write(body)
	}))
	t.Cleanup(server.Close)
	return server, &paths
}

func collect(t *testing.T, options map[string]string, params collector.Params) []collector.Document {
	t.Helper()

	var documents []collector.Document
	err := New(options).Collect(context.Background(), params, func(d collector.Document) error {
		documents = append(documents, d)
		return nil
	})
	if err != nil {
		t.Fatalf("collecting: %v", err)
	}
	return documents
}

func TestCollect(t *testing.T) {
	server, paths := serveFeed(t)
	options := map[string]string{"subreddit": "Trieste", "base_url": server.URL}

	documents := collect(t, options, collector.Params{})

	if len(documents) != 3 {
		t.Fatalf("got %d documents, want 3", len(documents))
	}
	if got := (*paths)[0]; got != "/r/Trieste/new/.rss" {
		t.Errorf("requested %q", got)
	}

	first := documents[0]
	if first.Kind != "post" {
		t.Errorf("kind = %q", first.Kind)
	}
	if !strings.HasPrefix(first.ExternalID, "Trieste:") {
		t.Errorf("external id = %q, want it namespaced by subreddit", first.ExternalID)
	}
	if strings.Contains(first.ExternalID, "t3_") {
		t.Errorf("external id = %q, want reddit's type prefix stripped", first.ExternalID)
	}
	if !strings.HasPrefix(first.ContentHash, "sha256:") {
		t.Errorf("content hash = %q", first.ContentHash)
	}
	if !strings.HasPrefix(first.SourceURL, "http") {
		t.Errorf("source url = %q", first.SourceURL)
	}
	if _, err := time.Parse(time.RFC3339, first.ReferenceDate); err != nil {
		t.Errorf("reference date %q is not RFC3339", first.ReferenceDate)
	}
	if strings.Contains(first.Text, "<") {
		t.Errorf("text still carries markup: %q", first.Text)
	}
}

func TestSinceSkipsOlderPosts(t *testing.T) {
	server, _ := serveFeed(t)
	options := map[string]string{"subreddit": "Trieste", "base_url": server.URL}

	all := collect(t, options, collector.Params{})
	newest, err := time.Parse(time.RFC3339, all[0].ReferenceDate)
	if err != nil {
		t.Fatalf("parsing the newest date: %v", err)
	}

	after := collect(t, options, collector.Params{Since: newest.Add(time.Second)})
	if len(after) != 0 {
		t.Errorf("got %d documents past the newest post, want 0", len(after))
	}

	from := collect(t, options, collector.Params{Since: newest})
	if len(from) == 0 {
		t.Error("a cutoff equal to the newest post should still include it")
	}
}

func TestSameContentHashesTheSame(t *testing.T) {
	server, _ := serveFeed(t)
	options := map[string]string{"subreddit": "Trieste", "base_url": server.URL}

	first := collect(t, options, collector.Params{})
	second := collect(t, options, collector.Params{})

	for i := range first {
		if first[i].ContentHash != second[i].ContentHash {
			t.Errorf("%s hashed differently across runs", first[i].ExternalID)
		}
	}
}

func TestSubredditIsRequired(t *testing.T) {
	err := New(map[string]string{}).Collect(
		context.Background(), collector.Params{},
		func(collector.Document) error { return nil },
	)
	if err == nil {
		t.Error("expected an error when no subreddit is configured")
	}
}

func TestRefusesANonOKResponse(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusTooManyRequests)
	}))
	defer server.Close()

	err := New(map[string]string{"subreddit": "Trieste", "base_url": server.URL}).Collect(
		context.Background(), collector.Params{},
		func(collector.Document) error { return nil },
	)
	if err == nil {
		t.Error("expected an error on 429, which reddit returns when rate limited")
	}
}
