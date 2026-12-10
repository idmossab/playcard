package service

import (
	"errors"
	"testing"
	"time"
)

// testSettings has the same values as db/seed.sql (only what the zone needs).
var testSettings = map[string]string{
	"zone_1p_1h": "30", "zone_1p_2h": "50", "zone_1p_3h": "70",
	"zone_2p_1h": "50", "zone_2p_2h": "90", "zone_2p_3h": "120",
	"hours_mon": "10:00-20:00", "hours_tue": "10:00-20:00", "hours_wed": "10:00-20:00",
	"hours_thu": "10:00-20:00", "hours_fri": "14:00-20:00", "hours_sat": "10:00-20:00",
	"hours_sun": "10:00-20:00",
}

// wednesdayAt returns Wednesday 9 December 2026 at hour:minute, Casablanca time.
func wednesdayAt(hour, minute int) time.Time {
	return time.Date(2026, 12, 9, hour, minute, 0, 0, casablanca)
}

// checkPackage fails the test if a package is not as expected.
func checkPackage(t *testing.T, p ZonePackage, name string, allowed bool, reason string) {
	t.Helper()
	if p.Name != name || p.Allowed != allowed || p.Reason != reason {
		t.Errorf("got %+v, want %s allowed=%v reason=%q", p, name, allowed, reason)
	}
}

// TestZoneAfterClosing: at 18:30, closing 20:00, only 1h ends before closing.
func TestZoneAfterClosing(t *testing.T) {
	packages, err := zonePackages(wednesdayAt(18, 30), testSettings, 1, 1000)
	if err != nil {
		t.Fatal(err)
	}
	checkPackage(t, packages[0], "1h", true, "")
	checkPackage(t, packages[1], "2h", false, "after_closing")
	checkPackage(t, packages[2], "3h", false, "after_closing")
}

// TestZoneNotEnoughPoints: at 12:00, balance 60, type 2 -> 1h (50) ok, 2h (90) and 3h (120) too expensive.
func TestZoneNotEnoughPoints(t *testing.T) {
	packages, err := zonePackages(wednesdayAt(12, 0), testSettings, 2, 60)
	if err != nil {
		t.Fatal(err)
	}
	checkPackage(t, packages[0], "1h", true, "")
	checkPackage(t, packages[1], "2h", false, "not_enough_points")
	checkPackage(t, packages[2], "3h", false, "not_enough_points")
	if packages[0].Price != 50 || packages[1].Price != 90 {
		t.Errorf("prices = %d, %d, want 50, 90", packages[0].Price, packages[1].Price)
	}
}

// TestIsYourTurn checks the strict-order waiting list rule.
func TestIsYourTurn(t *testing.T) {
	cases := []struct {
		name         string
		position     int
		freePlaces   int64
		placesNeeded int64
		want         bool
	}{
		{"first, 2 free, type 2", 1, 2, 2, true},
		{"first, 1 free, type 2", 1, 1, 2, false},
		{"second, 5 free", 2, 5, 1, false},
		{"capacity 40, 39 inside, type 1", 1, 1, 1, true},
		{"capacity 40, 39 inside, type 2", 1, 1, 2, false},
	}
	for _, c := range cases {
		if got := isYourTurn(c.position, c.freePlaces, c.placesNeeded); got != c.want {
			t.Errorf("%s: got %v, want %v", c.name, got, c.want)
		}
	}
}

// TestLocalClock: 20:00 Casablanca, saved as UTC text, is shown again as "20:00".
func TestLocalClock(t *testing.T) {
	saved := wednesdayAt(20, 0).UTC().Format(sqliteTimeFormat)
	if got := localClock(saved); got != "20:00" {
		t.Errorf("localClock(%q) = %q, want %q", saved, got, "20:00")
	}
}

// TestZoneHallClosed: at 09:00 the hall (opens 10:00) is closed, and at 20:00 too.
func TestZoneHallClosed(t *testing.T) {
	for _, now := range []time.Time{wednesdayAt(9, 0), wednesdayAt(20, 0)} {
		_, err := zonePackages(now, testSettings, 1, 100)
		if !errors.Is(err, ErrHallClosed) {
			t.Errorf("at %s: err = %v, want hall_closed", now.Format("15:04"), err)
		}
	}
}

// TestLocalDateTime: a UTC ledger time is shown as day/month/year hour:minute in Casablanca time.
func TestLocalDateTime(t *testing.T) {
	utc := time.Date(2026, 12, 10, 21, 36, 0, 0, time.UTC)
	want := utc.In(casablanca).Format("02/01/2006 15:04")
	if got := localDateTime("2026-12-10 21:36:00"); got != want {
		t.Errorf("got %q, want %q", got, want)
	}
	if got := localDateTime("bad"); got != "" {
		t.Errorf("bad text: got %q, want empty", got)
	}
}
