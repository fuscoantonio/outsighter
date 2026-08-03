package store

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"

	"outsighter/internal/analysis"
	"outsighter/internal/collector"
)

func testStore(t *testing.T) *Store {
	t.Helper()

	dsn := os.Getenv("EVENTS_DSN")
	if dsn == "" {
		dsn = "postgres://events:events@localhost:5432/events?sslmode=disable"
	}

	ctx := context.Background()
	s, err := New(ctx, dsn)
	if err != nil {
		t.Skipf("no event store available (%v)", err)
	}
	t.Cleanup(s.Close)
	return s
}

func cleanup(t *testing.T, s *Store, collectorName string) {
	t.Helper()
	t.Cleanup(func() {
		ctx := context.Background()
		// Events are reached through their mentions, so collect the ids before
		// deleting the mentions that point at them.
		_, _ = s.pool.Exec(ctx, `
			DELETE FROM event WHERE id IN (
				SELECT event_id FROM event_mention WHERE collector = $1 AND event_id IS NOT NULL
			)`, collectorName)
		_, _ = s.pool.Exec(ctx, `DELETE FROM event_mention WHERE collector = $1`, collectorName)
	})
}

func testExtraction(collectorName, externalID, hash string, events ...analysis.InferredEvent) analysis.EventExtraction {
	return analysis.EventExtraction{
		Document: collector.Document{
			Collector:     collectorName,
			ExternalID:    externalID,
			ContentHash:   hash,
			Kind:          "event",
			Source:        "Test Source",
			SourceURL:     "https://example.invalid/" + externalID,
			ReferenceDate: "2026-07-27T17:13:00+02:00",
		},
		Events: events,
		Model:  "test",
	}
}

func inferred(title, start string) analysis.InferredEvent {
	return analysis.InferredEvent{
		Title:              title,
		StartTime:          start,
		StartTimePrecision: "exact",
		DurationType:       "single_instance",
		Location:           "Sala Fittke",
		Categories:         []string{"music"},
		Tags:               []string{"live"},
		IsFamilyFriendly:   true,
	}
}

// nil points throughout: these tests are about mention/event persistence, not
// geocoding, which Resolver owns and resolver_test.go covers.

func TestSaveCreatesMentionAndEvent(t *testing.T) {
	s := testStore(t)
	ctx := context.Background()

	name := fmt.Sprintf("test_save_%d", time.Now().UnixNano())
	cleanup(t, s, name)

	got, err := s.Save(ctx, testExtraction(name, "1", "sha256:aaa",
		inferred("Concerto", "2026-07-24T21:00:00+02:00")), nil)
	if err != nil {
		t.Fatalf("saving: %v", err)
	}
	if got.Mentions != 1 || got.Events != 1 || got.Skipped != 0 {
		t.Errorf("save = %+v, want 1 mention, 1 event, 0 skipped", got)
	}

	// The offset must survive the round trip as an instant: 21:00+02:00 is
	// 19:00Z, and a store that dropped the offset would report 21:00Z.
	var startUTC time.Time
	err = s.pool.QueryRow(ctx, `
		SELECT e.start_time AT TIME ZONE 'UTC'
		FROM event e
		JOIN event_mention m ON m.event_id = e.id
		WHERE m.collector = $1`, name).Scan(&startUTC)
	if err != nil {
		t.Fatalf("reading start_time: %v", err)
	}
	if startUTC.Hour() != 19 {
		t.Errorf("start_time is %v UTC, want hour 19 - the offset was lost", startUTC)
	}
}

// The broker is at-least-once, so the same extraction can arrive twice. The
// second one must not put a second pin on the map.
func TestSaveIsIdempotentOnRedelivery(t *testing.T) {
	s := testStore(t)
	ctx := context.Background()

	name := fmt.Sprintf("test_redelivery_%d", time.Now().UnixNano())
	cleanup(t, s, name)

	extraction := testExtraction(name, "1", "sha256:aaa",
		inferred("Concerto", "2026-07-24T21:00:00+02:00"))

	if _, err := s.Save(ctx, extraction, nil); err != nil {
		t.Fatalf("first save: %v", err)
	}

	got, err := s.Save(ctx, extraction, nil)
	if err != nil {
		t.Fatalf("redelivery: %v", err)
	}
	if got.Mentions != 0 || got.Events != 0 || got.Skipped != 1 {
		t.Errorf("redelivery = %+v, want 0 mentions, 0 events, 1 skipped", got)
	}

	var mentions, events int
	if err := s.pool.QueryRow(ctx,
		`SELECT count(*) FROM event_mention WHERE collector = $1`, name).Scan(&mentions); err != nil {
		t.Fatalf("counting mentions: %v", err)
	}
	if err := s.pool.QueryRow(ctx, `
		SELECT count(*) FROM event WHERE id IN (
			SELECT event_id FROM event_mention WHERE collector = $1
		)`, name).Scan(&events); err != nil {
		t.Fatalf("counting events: %v", err)
	}
	if mentions != 1 || events != 1 {
		t.Errorf("after redelivery: %d mentions, %d events, want 1 and 1", mentions, events)
	}
}

// An edited document is a different content_hash, so it legitimately produces a
// second mention - the version that is now stale stays for provenance.
func TestSaveTreatsEditedDocumentAsNewMention(t *testing.T) {
	s := testStore(t)
	ctx := context.Background()

	name := fmt.Sprintf("test_edit_%d", time.Now().UnixNano())
	cleanup(t, s, name)

	if _, err := s.Save(ctx, testExtraction(name, "1", "sha256:aaa",
		inferred("Concerto", "2026-07-24T21:00:00+02:00")), nil); err != nil {
		t.Fatalf("first save: %v", err)
	}

	got, err := s.Save(ctx, testExtraction(name, "1", "sha256:bbb",
		inferred("Concerto rinviato", "2026-07-25T21:00:00+02:00")), nil)
	if err != nil {
		t.Fatalf("save after edit: %v", err)
	}
	if got.Mentions != 1 {
		t.Errorf("edited document = %+v, want a new mention", got)
	}
}

// One document can describe several happenings, and each is its own mention.
func TestSaveHandlesMultipleEventsPerDocument(t *testing.T) {
	s := testStore(t)
	ctx := context.Background()

	name := fmt.Sprintf("test_multi_%d", time.Now().UnixNano())
	cleanup(t, s, name)

	got, err := s.Save(ctx, testExtraction(name, "1", "sha256:aaa",
		inferred("Concerto", "2026-07-24T21:00:00+02:00"),
		inferred("Mostra", "2026-07-25T10:00:00+02:00")), nil)
	if err != nil {
		t.Fatalf("saving: %v", err)
	}
	if got.Mentions != 2 || got.Events != 2 {
		t.Errorf("save = %+v, want 2 mentions and 2 events - a document can describe several happenings", got)
	}

	// And redelivering that same document still changes nothing, which is the
	// property the event_index column had to preserve.
	again, err := s.Save(ctx, testExtraction(name, "1", "sha256:aaa",
		inferred("Concerto", "2026-07-24T21:00:00+02:00"),
		inferred("Mostra", "2026-07-25T10:00:00+02:00")), nil)
	if err != nil {
		t.Fatalf("redelivering: %v", err)
	}
	if again.Mentions != 0 || again.Skipped != 2 {
		t.Errorf("redelivery = %+v, want both skipped", again)
	}
}

func TestSaveWithNoEvents(t *testing.T) {
	s := testStore(t)
	ctx := context.Background()

	name := fmt.Sprintf("test_empty_%d", time.Now().UnixNano())
	cleanup(t, s, name)

	got, err := s.Save(ctx, testExtraction(name, "1", "sha256:aaa"), nil)
	if err != nil {
		t.Fatalf("saving: %v", err)
	}
	if got.Mentions != 0 || got.Events != 0 {
		t.Errorf("empty extraction = %+v, want nothing written", got)
	}
}

// points shorter than extraction.Events must degrade to ungeocoded rather than
// panic - the two are independently constructed by the caller (Resolver builds
// points from extraction.Events itself, but nothing in Store's own contract
// enforces that a caller always will).
func TestSaveToleratesPointsShorterThanEvents(t *testing.T) {
	s := testStore(t)
	ctx := context.Background()

	name := fmt.Sprintf("test_shortpoints_%d", time.Now().UnixNano())
	cleanup(t, s, name)

	got, err := s.Save(ctx, testExtraction(name, "1", "sha256:aaa",
		inferred("Concerto", "2026-07-24T21:00:00+02:00"),
		inferred("Mostra", "2026-07-25T10:00:00+02:00")), nil)
	if err != nil {
		t.Fatalf("saving with nil points: %v", err)
	}
	if got.Mentions != 2 || got.Events != 2 {
		t.Errorf("save = %+v, want both events saved despite no points provided", got)
	}
}
