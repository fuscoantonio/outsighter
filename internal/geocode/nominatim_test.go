package geocode

import (
	"context"
	"os"
	"testing"
)

// Calls the real Nominatim API and is skipped unless explicitly requested: it
// costs a real round trip against a shared public service and must not run
// automatically on every `go test ./...`, which would be a poor use of a
// rate-limited free resource other people depend on too.
func TestNominatimGeocoderAgainstRealAPI(t *testing.T) {
	if os.Getenv("GEOCODE_LIVE_TEST") == "" {
		t.Skip("set GEOCODE_LIVE_TEST=1 to run against the real Nominatim API")
	}

	geocoder := NewNominatimGeocoder(PublicNominatimURL, "geocode-integration-test/1.0 (local verification run)", 1)

	result, err := geocoder.Geocode(context.Background(), "Piazza dell'Unita d'Italia, Trieste", Bias{})
	if err != nil {
		t.Fatalf("geocoding: %v", err)
	}

	// A wide tolerance on purpose: this checks "is this obviously Trieste,"
	// not exact precision, since the point is proving the response shape
	// parses correctly, not testing Nominatim's own accuracy.
	if result.Point.Latitude < 45.5 || result.Point.Latitude > 45.8 {
		t.Errorf("latitude %v is not in Trieste", result.Point.Latitude)
	}
	if result.Point.Longitude < 13.6 || result.Point.Longitude > 13.9 {
		t.Errorf("longitude %v is not in Trieste", result.Point.Longitude)
	}
	if result.Provider != "nominatim" {
		t.Errorf("provider = %q, want nominatim", result.Provider)
	}
	if result.ResolvedName == "" {
		t.Error("resolved name is empty")
	}
	t.Logf("resolved to %q at (%v, %v)", result.ResolvedName, result.Point.Longitude, result.Point.Latitude)
}
