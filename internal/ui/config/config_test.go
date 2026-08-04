package config

import "testing"

func TestLoadConfigMapBounds(t *testing.T) {
	t.Run("reads the bounds", func(t *testing.T) {
		t.Setenv("MAP_BOUNDS", "13.72,45.60,13.85,45.70")

		cfg, err := LoadConfig()
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(cfg.Map.Bounds) != 4 || cfg.Map.Bounds[0] != 13.72 || cfg.Map.Bounds[3] != 45.70 {
			t.Errorf("bounds = %v", cfg.Map.Bounds)
		}
	})

	rejected := []struct{ name, bounds string }{
		{"missing", ""},
		{"too few values", "13.72,45.60,13.85"},
		{"too many values", "13.72,45.60,13.85,45.70,1"},
		{"not numeric", "13.72,45.60,13.85,north"},
	}

	for _, testCase := range rejected {
		t.Run(testCase.name, func(t *testing.T) {
			t.Setenv("MAP_BOUNDS", testCase.bounds)

			if _, err := LoadConfig(); err == nil {
				t.Error("expected an error, got none")
			}
		})
	}
}
