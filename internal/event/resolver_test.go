package event

import (
	"context"
	"fmt"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"outsighter/internal/analysis"
	"outsighter/internal/cache"
	"outsighter/internal/collector"
	"outsighter/internal/event/store"
	"outsighter/internal/geocode"

	"github.com/jackc/pgx/v5/pgxpool"
)

func testDSN() string {
	dsn := os.Getenv("EVENTS_DSN")
	if dsn == "" {
		dsn = "postgres://events:events@localhost:5432/events?sslmode=disable"
	}
	return dsn
}

func testStore(t *testing.T) *store.Store {
	t.Helper()

	ctx := context.Background()
	s, err := store.New(ctx, testDSN())
	if err != nil {
		t.Skipf("no event store available (%v)", err)
	}
	t.Cleanup(s.Close)
	return s
}

// testPool is a raw connection used only to verify what Resolver/Store wrote,
// independent of Store's own (unexported) pool - these tests live outside
// package store and have no reason to reach into it.
func testPool(t *testing.T) *pgxpool.Pool {
	t.Helper()

	ctx := context.Background()
	pool, err := pgxpool.New(ctx, testDSN())
	if err != nil {
		t.Skipf("no event store available (%v)", err)
	}
	t.Cleanup(pool.Close)
	return pool
}

func cleanup(t *testing.T, db *pgxpool.Pool, collectorName string) {
	t.Helper()
	t.Cleanup(func() {
		ctx := context.Background()
		// Events are reached through their mentions, so collect the ids before
		// deleting the mentions that point at them.
		_, _ = db.Exec(ctx, `
			DELETE FROM event WHERE id IN (
				SELECT event_id FROM event_mention WHERE collector = $1 AND event_id IS NOT NULL
			)`, collectorName)
		_, _ = db.Exec(ctx, `DELETE FROM event_mention WHERE collector = $1`, collectorName)
	})
}

func cleanupGeocodeCache(t *testing.T, db *pgxpool.Pool, query string) {
	t.Helper()
	t.Cleanup(func() {
		_, _ = db.Exec(context.Background(),
			`DELETE FROM geocode_cache WHERE query = $1`, strings.ToLower(query))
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

// fakeGeocoder counts calls, so tests can assert the cache actually prevents a
// second live lookup for the same query. delay simulates a slow live provider,
// for proving nothing holds a transaction open across it.
type fakeGeocoder struct {
	mu     sync.Mutex
	calls  int
	delay  time.Duration
	result geocode.Result
	err    error
}

func (f *fakeGeocoder) Geocode(ctx context.Context, _ string, _ geocode.Bias) (geocode.Result, error) {
	f.mu.Lock()
	f.calls++
	f.mu.Unlock()

	if f.delay > 0 {
		select {
		case <-time.After(f.delay):
		case <-ctx.Done():
			return geocode.Result{}, ctx.Err()
		}
	}
	return f.result, f.err
}

func (f *fakeGeocoder) callCount() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.calls
}

func testEvent(location string) analysis.InferredEvent {
	return analysis.InferredEvent{
		Title: "Concerto", StartTime: "2026-07-24T21:00:00+02:00",
		StartTimePrecision: "exact", DurationType: "single_instance",
		Location: location, IsFamilyFriendly: true,
	}
}

// A cache hit must not call the live geocoder a second time - that is the
// entire point of geocode_cache existing.
func TestResolverCachesAfterFirstLookup(t *testing.T) {
	fake := &fakeGeocoder{result: geocode.Result{
		Point:        geocode.Point{Longitude: 13.7768, Latitude: 45.6495},
		ResolvedName: "Sala Fittke, Trieste",
		Provider:     "nominatim",
	}}
	resolver := NewResolver(testStore(t), fake, nil)
	db := testPool(t)
	ctx := context.Background()

	name := fmt.Sprintf("test_geocode_%d", time.Now().UnixNano())
	location := fmt.Sprintf("Sala Fittke %d", time.Now().UnixNano())
	cleanup(t, db, name)
	cleanupGeocodeCache(t, db, location)

	event := testEvent(location)

	if _, err := resolver.Save(ctx, testExtraction(name, "1", "sha256:aaa", event)); err != nil {
		t.Fatalf("first save: %v", err)
	}
	if _, err := resolver.Save(ctx, testExtraction(name, "2", "sha256:bbb", event)); err != nil {
		t.Fatalf("second save: %v", err)
	}

	if fake.callCount() != 1 {
		t.Errorf("geocoder called %d times, want 1 - the second lookup should have hit the cache", fake.callCount())
	}

	var longitude, latitude float64
	err := db.QueryRow(ctx, `
		SELECT ST_X(e.geom::geometry), ST_Y(e.geom::geometry)
		FROM event e JOIN event_mention m ON m.event_id = e.id
		WHERE m.collector = $1 AND m.external_id = '1'`, name,
	).Scan(&longitude, &latitude)
	if err != nil {
		t.Fatalf("reading geom: %v", err)
	}
	if longitude != 13.7768 || latitude != 45.6495 {
		t.Errorf("geom = (%v, %v), want (13.7768, 45.6495)", longitude, latitude)
	}
}

// No location text means nothing worth geocoding - the geocoder must not be
// called, and the event must not be given a fabricated position.
func TestResolverSkipsGeocodingWhenLocationEmpty(t *testing.T) {
	fake := &fakeGeocoder{}
	resolver := NewResolver(testStore(t), fake, nil)
	db := testPool(t)
	ctx := context.Background()

	name := fmt.Sprintf("test_nolocation_%d", time.Now().UnixNano())
	cleanup(t, db, name)

	if _, err := resolver.Save(ctx, testExtraction(name, "1", "sha256:aaa", testEvent(""))); err != nil {
		t.Fatalf("saving: %v", err)
	}

	if fake.callCount() != 0 {
		t.Errorf("geocoder called %d times, want 0 - there was no location to geocode", fake.callCount())
	}

	var geomIsNull bool
	err := db.QueryRow(ctx, `
		SELECT e.geom IS NULL
		FROM event e JOIN event_mention m ON m.event_id = e.id
		WHERE m.collector = $1`, name,
	).Scan(&geomIsNull)
	if err != nil {
		t.Fatalf("reading geom: %v", err)
	}
	if !geomIsNull {
		t.Error("geom is set, want NULL - no location text means no coordinates, not a guess")
	}
}

// A geocoder failure (timeout, rate limit, provider outage) must not lose the
// event - it stays ungeocoded rather than aborting the whole extraction.
func TestResolverDegradesGracefullyOnGeocoderError(t *testing.T) {
	fake := &fakeGeocoder{err: fmt.Errorf("nominatim: connection refused")}
	resolver := NewResolver(testStore(t), fake, nil)
	db := testPool(t)
	ctx := context.Background()

	name := fmt.Sprintf("test_geocode_err_%d", time.Now().UnixNano())
	location := fmt.Sprintf("Unreachable Venue %d", time.Now().UnixNano())
	cleanup(t, db, name)
	cleanupGeocodeCache(t, db, location)

	got, err := resolver.Save(ctx, testExtraction(name, "1", "sha256:aaa", testEvent(location)))
	if err != nil {
		t.Fatalf("saving: %v", err)
	}
	if got.Mentions != 1 || got.Events != 1 {
		t.Errorf("save = %+v, want the event saved despite the geocoder failing", got)
	}
}

// This is the regression test for the bug Antonio caught: geocoding used to
// run inside Store.Save's transaction, so a slow live lookup held every lock
// that transaction had accumulated for however long the network call took.
// Proof it is fixed: while a deliberately slow geocode call is in flight,
// there must be no transaction open against this database at all - not "open
// and fast," none - because Resolver resolves locations entirely before ever
// calling Store.Save, which is the only thing that opens one.
func TestResolverDoesNotHoldTransactionOpenDuringGeocoding(t *testing.T) {
	slow := &fakeGeocoder{
		delay: 800 * time.Millisecond,
		result: geocode.Result{
			Point:    geocode.Point{Longitude: 13.7768, Latitude: 45.6495},
			Provider: "nominatim",
		},
	}
	resolver := NewResolver(testStore(t), slow, nil)
	db := testPool(t)
	ctx := context.Background()

	name := fmt.Sprintf("test_txscope_%d", time.Now().UnixNano())
	location := fmt.Sprintf("Slow Venue %d", time.Now().UnixNano())
	cleanup(t, db, name)
	cleanupGeocodeCache(t, db, location)

	done := make(chan error, 1)
	go func() {
		_, err := resolver.Save(ctx, testExtraction(name, "1", "sha256:aaa", testEvent(location)))
		done <- err
	}()

	// Give Save time to be inside the geocode call - well before its 800ms
	// delay elapses, so this check lands while it is still in flight.
	time.Sleep(300 * time.Millisecond)

	var openTransactions int
	err := db.QueryRow(ctx, `
		SELECT count(*) FROM pg_stat_activity
		WHERE datname = current_database()
		  AND state = 'idle in transaction'
		  AND pid != pg_backend_pid()`,
	).Scan(&openTransactions)
	if err != nil {
		t.Fatalf("checking pg_stat_activity: %v", err)
	}
	if openTransactions != 0 {
		t.Errorf("found %d idle-in-transaction backend(s) while a geocode call was in flight - "+
			"the transaction must not open until after geocoding resolves", openTransactions)
	}

	if err := <-done; err != nil {
		t.Fatalf("saving: %v", err)
	}
}

// With several workers running, the same venue can be looked up concurrently
// by different extractions. singleflight must collapse those into one call -
// otherwise a rate-limited geocoder gets N identical requests for a venue it
// only needs to resolve once.
func TestResolverCollapsesConcurrentLookupsOfSameVenue(t *testing.T) {
	slow := &fakeGeocoder{
		delay: 300 * time.Millisecond,
		result: geocode.Result{
			Point:    geocode.Point{Longitude: 13.7768, Latitude: 45.6495},
			Provider: "nominatim",
		},
	}
	resolver := NewResolver(testStore(t), slow, nil)
	db := testPool(t)
	ctx := context.Background()

	name := fmt.Sprintf("test_singleflight_%d", time.Now().UnixNano())
	location := fmt.Sprintf("Contested Venue %d", time.Now().UnixNano())
	cleanup(t, db, name)
	cleanupGeocodeCache(t, db, location)

	const concurrent = 6
	var group sync.WaitGroup
	for i := range concurrent {
		group.Add(1)
		go func() {
			defer group.Done()
			extraction := testExtraction(name, fmt.Sprint(i), fmt.Sprintf("sha256:%d", i), testEvent(location))
			if _, err := resolver.Save(ctx, extraction); err != nil {
				t.Errorf("save %d: %v", i, err)
			}
		}()
	}
	group.Wait()

	if got := slow.callCount(); got != 1 {
		t.Errorf("geocoder called %d times for %d concurrent lookups of one venue, want 1", got, concurrent)
	}
}

// The in-process cache must answer without consulting the database at all.
// Proven by deleting the durable cache row between lookups: if the second
// lookup still resolves, it came from memory.
func TestResolverMemoryCacheAvoidsDatabase(t *testing.T) {
	fake := &fakeGeocoder{result: geocode.Result{
		Point:    geocode.Point{Longitude: 13.7768, Latitude: 45.6495},
		Provider: "nominatim",
	}}
	points, err := cache.NewMemory[string, geocode.Point](128)
	if err != nil {
		t.Fatalf("building cache: %v", err)
	}
	resolver := NewResolver(testStore(t), fake, points)
	db := testPool(t)
	ctx := context.Background()

	name := fmt.Sprintf("test_memcache_%d", time.Now().UnixNano())
	location := fmt.Sprintf("Hot Venue %d", time.Now().UnixNano())
	cleanup(t, db, name)
	cleanupGeocodeCache(t, db, location)

	if _, err := resolver.Save(ctx, testExtraction(name, "1", "sha256:aaa", testEvent(location))); err != nil {
		t.Fatalf("first save: %v", err)
	}

	// Remove the durable answer. Only the in-process cache can serve it now.
	if _, err := db.Exec(ctx, `DELETE FROM geocode_cache WHERE query = $1`, strings.ToLower(location)); err != nil {
		t.Fatalf("clearing durable cache: %v", err)
	}

	if _, err := resolver.Save(ctx, testExtraction(name, "2", "sha256:bbb", testEvent(location))); err != nil {
		t.Fatalf("second save: %v", err)
	}

	if got := fake.callCount(); got != 1 {
		t.Errorf("geocoder called %d times, want 1 - the second lookup should have come from memory", got)
	}

	var longitude float64
	if err := db.QueryRow(ctx, `
		SELECT ST_X(e.geom::geometry)
		FROM event e JOIN event_mention m ON m.event_id = e.id
		WHERE m.collector = $1 AND m.external_id = '2'`, name).Scan(&longitude); err != nil {
		t.Fatalf("reading geom: %v", err)
	}
	if longitude != 13.7768 {
		t.Errorf("second event geom = %v, want 13.7768 - memory cache did not supply the point", longitude)
	}
}
