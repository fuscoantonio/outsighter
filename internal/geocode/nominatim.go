package geocode

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"golang.org/x/time/rate"
)

const PublicNominatimURL = "https://nominatim.openstreetmap.org/search"

type NominatimGeocoder struct {
	baseURL    string
	httpClient *http.Client
	userAgent  string
	limiter    *rate.Limiter
}

func NewNominatimGeocoder(baseURL, userAgent string, requestsPerSecond int) *NominatimGeocoder {
	if requestsPerSecond < 1 {
		requestsPerSecond = 1
	}

	return &NominatimGeocoder{
		baseURL:    baseURL,
		httpClient: &http.Client{Timeout: 10 * time.Second},
		userAgent:  userAgent,
		limiter:    rate.NewLimiter(rate.Limit(requestsPerSecond), requestsPerSecond),
	}
}

type nominatimResult struct {
	Lat         string `json:"lat"`
	Lon         string `json:"lon"`
	DisplayName string `json:"display_name"`
}

func (g *NominatimGeocoder) Geocode(ctx context.Context, query string, bias Bias) (Result, error) {
	if err := g.limiter.Wait(ctx); err != nil {
		return Result{}, fmt.Errorf("waiting for rate limit: %w", err)
	}

	fullQuery := query
	if bias.Label != "" {
		fullQuery = query + ", " + bias.Label
	}

	params := url.Values{
		"q":      {fullQuery},
		"format": {"jsonv2"},
		"limit":  {"1"},
	}
	if len(bias.BBox) == 4 {
		params.Set("viewbox", fmt.Sprintf("%f,%f,%f,%f", bias.BBox[0], bias.BBox[3], bias.BBox[2], bias.BBox[1]))
		params.Set("bounded", "1")
	}

	request, err := http.NewRequestWithContext(ctx, http.MethodGet, g.baseURL+"?"+params.Encode(), nil)
	if err != nil {
		return Result{}, fmt.Errorf("building request: %w", err)
	}
	request.Header.Set("User-Agent", g.userAgent)

	response, err := g.httpClient.Do(request)
	if err != nil {
		return Result{}, fmt.Errorf("calling nominatim: %w", err)
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(response.Body)
		return Result{}, fmt.Errorf("nominatim returned %d: %s", response.StatusCode, body)
	}

	var results []nominatimResult
	if err := json.NewDecoder(response.Body).Decode(&results); err != nil {
		return Result{}, fmt.Errorf("decoding nominatim response: %w", err)
	}
	if len(results) == 0 {
		return Result{}, ErrNotFound
	}

	latitude, err := strconv.ParseFloat(results[0].Lat, 64)
	if err != nil {
		return Result{}, fmt.Errorf("parsing latitude %q: %w", results[0].Lat, err)
	}
	longitude, err := strconv.ParseFloat(results[0].Lon, 64)
	if err != nil {
		return Result{}, fmt.Errorf("parsing longitude %q: %w", results[0].Lon, err)
	}

	return Result{
		Point:        Point{Longitude: longitude, Latitude: latitude},
		ResolvedName: results[0].DisplayName,
		Provider:     "nominatim",
	}, nil
}
