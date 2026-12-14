package weather

import (
	"testing"
)

func TestCurrentWeather_NoCoords(t *testing.T) {
	// Settings singleton has zero-value coords (no config file loaded),
	// so Current() should short-circuit with Status == "Error".
	resp := Service().Current()
	if resp.Status != "Error" {
		t.Errorf("expected Status=Error with no coords, got %q", resp.Status)
	}
	if resp.Temperature != 0 {
		t.Errorf("expected Temperature=0, got %f", resp.Temperature)
	}
}

func TestDecideRainSkip(t *testing.T) {
	cases := []struct {
		name      string
		precip    float64
		intensity float64
		fresh     bool
		threshold float64
		wantSkip  bool
	}{
		{"dry and fresh", 0.0, 0.0, true, 0.05, false},
		{"raining now", 0.0, 0.05, true, 0.05, true},
		{"drizzle below rate cutoff", 0.0, 0.01, true, 0.05, false},
		{"recent rain above threshold", 0.08, 0.0, true, 0.05, true},
		{"recent rain below threshold", 0.02, 0.0, true, 0.05, false},
		{"exactly at threshold", 0.05, 0.0, true, 0.05, true},
		{"stale data never skips (fail open)", 9.9, 9.9, false, 0.05, false},
		{"threshold zero forces skip when fresh", 0.0, 0.0, true, 0.0, true},
	}
	for _, c := range cases {
		got, _ := decideRainSkip(c.precip, c.intensity, c.fresh, c.threshold)
		if got != c.wantSkip {
			t.Errorf("%s: decideRainSkip(%v, %v, fresh=%v, %v) = %v, want %v",
				c.name, c.precip, c.intensity, c.fresh, c.threshold, got, c.wantSkip)
		}
	}
}
