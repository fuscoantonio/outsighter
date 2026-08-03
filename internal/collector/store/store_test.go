package store

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"

	"outsighter/internal/collector"
)

// The upsert carries the dedup logic the whole pipeline rests on, and it is
// expressed in SQL rather than Go - so it is only meaningfully testable against
// a real Postgres. Skipped rather than failed when there is none, so `go test
// ./...` stays useful without the stack up.
func testStore(t *testing.T) *Store {
	t.Helper()

	dsn := os.Getenv("COLLECTION_DSN")
	if dsn == "" {
		dsn = "postgres://collection:collection@localhost:5432/collection?sslmode=disable"
	}

	ctx := context.Background()
	s, err := New(ctx, dsn)
	if err != nil {
		t.Skipf("no collection store available (%v)", err)
	}
	t.Cleanup(s.Close)
	return s
}

// Each test owns a collector name of its own, so rows never collide and a
// failure leaves evidence behind instead of being cleaned up by the next run.
func testDoc(collectorName, externalID, hash string) collector.Document {
	return collector.Document{
		Collector:     collectorName,
		ExternalID:    externalID,
		ContentHash:   hash,
		Kind:          "event",
		Source:        "Test Source",
		SourceURL:     "https://example.invalid/" + externalID,
		ReferenceDate: "2026-07-27T17:13:00+02:00",
	}
}

func cleanup(t *testing.T, s *Store, collectorName string) {
	t.Helper()
	t.Cleanup(func() {
		ctx := context.Background()
		_, _ = s.pool.Exec(ctx, `DELETE FROM document WHERE collector = $1`, collectorName)
		_, _ = s.pool.Exec(ctx, `DELETE FROM source_run WHERE collector = $1`, collectorName)
	})
}

func TestSaveLifecycle(t *testing.T) {
	s := testStore(t)
	ctx := context.Background()

	name := fmt.Sprintf("test_lifecycle_%d", time.Now().UnixNano())
	cleanup(t, s, name)

	// First sighting.
	got, err := s.Save(ctx, testDoc(name, "1", "sha256:aaa"))
	if err != nil {
		t.Fatalf("first save: %v", err)
	}
	if !got.New || got.Changed || got.Dispatched {
		t.Errorf("first save = %+v, want New and not yet Dispatched", got)
	}
	if !got.NeedsDispatch() {
		t.Error("a new document should need dispatch")
	}

	// Seen again, unchanged, still undispatched: not new, not edited, but
	// still owed - so a publish lost on the way to the broker gets another try.
	got, err = s.Save(ctx, testDoc(name, "1", "sha256:aaa"))
	if err != nil {
		t.Fatalf("second save: %v", err)
	}
	if got.New || got.Changed {
		t.Errorf("re-seeing unchanged = %+v, want neither New nor Changed", got)
	}
	if !got.NeedsDispatch() {
		t.Error("an undispatched document should still need dispatch")
	}

	// The collector records a successful handoff.
	if err := s.MarkDispatched(ctx, name, "1", "sha256:aaa"); err != nil {
		t.Fatalf("marking dispatched: %v", err)
	}

	// Now re-seeing it unchanged is a no-op.
	got, err = s.Save(ctx, testDoc(name, "1", "sha256:aaa"))
	if err != nil {
		t.Fatalf("save after dispatch: %v", err)
	}
	if got.New || got.Changed || !got.Dispatched {
		t.Errorf("re-seeing a dispatched document = %+v, want not New, not Changed, Dispatched", got)
	}
	if got.NeedsDispatch() {
		t.Error("a dispatched, unchanged document must not be re-published")
	}

	// The source edits it: dispatched_at resets and it flows again.
	got, err = s.Save(ctx, testDoc(name, "1", "sha256:bbb"))
	if err != nil {
		t.Fatalf("save after edit: %v", err)
	}
	if got.New {
		t.Errorf("an edit is not a new document: %+v", got)
	}
	if !got.Changed {
		t.Errorf("save after edit = %+v, want Changed", got)
	}
	if !got.NeedsDispatch() {
		t.Error("an edited document must be dispatched again")
	}
}

// Marking with a stale hash must not satisfy the current version, or an edit
// would silently never reach the broker.
func TestMarkDispatchedIsScopedToContentHash(t *testing.T) {
	s := testStore(t)
	ctx := context.Background()

	name := fmt.Sprintf("test_stale_ack_%d", time.Now().UnixNano())
	cleanup(t, s, name)

	if _, err := s.Save(ctx, testDoc(name, "1", "sha256:aaa")); err != nil {
		t.Fatalf("save: %v", err)
	}
	if _, err := s.Save(ctx, testDoc(name, "1", "sha256:bbb")); err != nil {
		t.Fatalf("save edit: %v", err)
	}

	// Marks the version that is no longer current.
	if err := s.MarkDispatched(ctx, name, "1", "sha256:aaa"); err != nil {
		t.Fatalf("stale mark: %v", err)
	}

	got, err := s.Save(ctx, testDoc(name, "1", "sha256:bbb"))
	if err != nil {
		t.Fatalf("save after stale mark: %v", err)
	}
	if !got.NeedsDispatch() {
		t.Error("a stale mark must not satisfy the current version")
	}
}

func TestLastRunAdvancesOnlyOnSuccess(t *testing.T) {
	s := testStore(t)
	ctx := context.Background()

	name := fmt.Sprintf("test_last_run_%d", time.Now().UnixNano())
	source := "Source " + name
	cleanup(t, s, name)

	// A source that has never run is simply absent from the bulk load - the
	// caller treats a missing entry the same as a zero time.
	lastRuns, err := s.LastRuns(ctx)
	if err != nil {
		t.Fatalf("reading unset last run: %v", err)
	}
	if at, found := lastRuns[source]; found {
		t.Errorf("unset last run present as %v, want absent", at)
	}

	first := time.Now().Truncate(time.Millisecond)
	if err := s.RecordRun(ctx, source, name, first, 7, nil); err != nil {
		t.Fatalf("recording success: %v", err)
	}

	lastRuns, err = s.LastRuns(ctx)
	if err != nil {
		t.Fatalf("reading last run: %v", err)
	}
	if at := lastRuns[source]; !at.Equal(first) {
		t.Errorf("last run = %v, want %v", at, first)
	}

	// A failed run must not advance the cutoff, or the window it failed to
	// collect is skipped forever.
	later := first.Add(time.Hour)
	if err := s.RecordRun(ctx, source, name, later, 0, fmt.Errorf("boom")); err != nil {
		t.Fatalf("recording failure: %v", err)
	}

	lastRuns, err = s.LastRuns(ctx)
	if err != nil {
		t.Fatalf("reading last run after failure: %v", err)
	}
	if at := lastRuns[source]; !at.Equal(first) {
		t.Errorf("last run moved on a failed run: %v, want %v", at, first)
	}
}

// The scheduler loads every source's last run time in one query at startup, so
// this is the case that method actually exists for: several sources, loaded
// together, each getting back its own cutoff.
func TestLastRunsLoadsMultipleSourcesTogether(t *testing.T) {
	s := testStore(t)
	ctx := context.Background()

	name := fmt.Sprintf("test_bulk_%d", time.Now().UnixNano())
	sourceA := "Source A " + name
	sourceB := "Source B " + name
	cleanup(t, s, name)
	t.Cleanup(func() {
		ctx := context.Background()
		_, _ = s.pool.Exec(ctx, `DELETE FROM source_run WHERE source_name IN ($1, $2)`, sourceA, sourceB)
	})

	atA := time.Now().Truncate(time.Millisecond)
	atB := atA.Add(-24 * time.Hour)
	if err := s.RecordRun(ctx, sourceA, name, atA, 3, nil); err != nil {
		t.Fatalf("recording source A: %v", err)
	}
	if err := s.RecordRun(ctx, sourceB, name, atB, 1, nil); err != nil {
		t.Fatalf("recording source B: %v", err)
	}

	lastRuns, err := s.LastRuns(ctx)
	if err != nil {
		t.Fatalf("loading last runs: %v", err)
	}
	if !lastRuns[sourceA].Equal(atA) {
		t.Errorf("source A = %v, want %v", lastRuns[sourceA], atA)
	}
	if !lastRuns[sourceB].Equal(atB) {
		t.Errorf("source B = %v, want %v", lastRuns[sourceB], atB)
	}
}
