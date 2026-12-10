package service

import (
	"testing"
	"time"
)

// TestKidColor checks the TV colors with warning 5 minutes and grace 10 minutes.
func TestKidColor(t *testing.T) {
	warning := 5 * time.Minute
	grace := 10 * time.Minute

	cases := []struct {
		name      string
		state     string
		remaining time.Duration
		want      string
	}{
		{"20 min left", "inside", 20 * time.Minute, "green"},
		{"exactly 5 min left", "inside", 5 * time.Minute, "orange"},
		{"1 min left", "inside", 1 * time.Minute, "orange"},
		{"just over", "inside", 0, "red"},
		{"9 min over", "inside", -9 * time.Minute, "red"},
		{"10 min over", "inside", -10 * time.Minute, "red_blink"},
		{"temp_out, 20 min left", "temp_out", 20 * time.Minute, "out"},
	}
	for _, c := range cases {
		if got := kidColor(c.state, c.remaining, warning, grace); got != c.want {
			t.Errorf("%s: got %q, want %q", c.name, got, c.want)
		}
	}
}
