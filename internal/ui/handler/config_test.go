package handler

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

// The frontend reads these keys by name, so they are part of the contract
// rather than an implementation detail of the struct.
func TestConfigResponse(t *testing.T) {
	gin.SetMode(gin.TestMode)

	router := gin.New()
	router.GET("/api/config", NewConfig(Config{
		Map: MapConfig{Bounds: []float64{13.72, 45.60, 13.85, 45.70}},
	}).Get)

	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/api/config", nil))

	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", recorder.Code)
	}

	var body struct {
		Map struct {
			Bounds []float64 `json:"bounds"`
		} `json:"map"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &body); err != nil {
		t.Fatalf("decoding response: %v", err)
	}

	if len(body.Map.Bounds) != 4 {
		t.Fatalf("bounds = %v, want four numbers", body.Map.Bounds)
	}
	if body.Map.Bounds[0] != 13.72 || body.Map.Bounds[3] != 45.70 {
		t.Errorf("bounds = %v", body.Map.Bounds)
	}
}
