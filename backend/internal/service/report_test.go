package service

import (
	"testing"
	"time"
)

// TestDayRange: a Casablanca day is 24 hours; 23:59 is inside, 00:00 the next day is outside.
func TestDayRange(t *testing.T) {
	start, end, err := dayRange("2026-12-10")
	if err != nil {
		t.Fatal(err)
	}
	if end.Sub(start) != 24*time.Hour {
		t.Errorf("day length = %s, want 24h", end.Sub(start))
	}

	inside := time.Date(2026, 12, 10, 23, 59, 0, 0, casablanca)
	if inside.Before(start) || !inside.Before(end) {
		t.Error("23:59 on 2026-12-10 should be inside the day")
	}
	outside := time.Date(2026, 12, 11, 0, 0, 0, 0, casablanca)
	if outside.Before(end) {
		t.Error("00:00 on 2026-12-11 should be outside the day")
	}

	if _, _, err := dayRange("abc"); err == nil {
		t.Error(`"abc" should be refused`)
	}
}
