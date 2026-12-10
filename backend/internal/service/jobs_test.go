package service

import (
	"fmt"
	"testing"
	"time"
)

// TestShouldClose: with hours 10:00-20:00 the hall is closed at 20:01 and 09:00, open at 15:00.
func TestShouldClose(t *testing.T) {
	cases := []struct {
		hour, minute int
		want         bool
	}{
		{20, 1, true},
		{15, 0, false},
		{9, 0, true},
	}
	for _, c := range cases {
		got, err := shouldClose(wednesdayAt(c.hour, c.minute), testSettings)
		if err != nil {
			t.Fatal(err)
		}
		if got != c.want {
			t.Errorf("at %02d:%02d: shouldClose = %v, want %v", c.hour, c.minute, got, c.want)
		}
	}
}

// TestAfterClosing: the backup waits for closing time, not for the morning before opening.
func TestAfterClosing(t *testing.T) {
	for _, c := range []struct {
		hour int
		want bool
	}{{9, false}, {15, false}, {20, true}} {
		got, err := afterClosing(wednesdayAt(c.hour, 0), testSettings)
		if err != nil {
			t.Fatal(err)
		}
		if got != c.want {
			t.Errorf("at %02d:00: afterClosing = %v, want %v", c.hour, got, c.want)
		}
	}
}

// TestBackupFileName: the date in the name is the Casablanca date.
func TestBackupFileName(t *testing.T) {
	now := time.Date(2026, 12, 10, 23, 30, 0, 0, casablanca)
	if got := backupFileName(now); got != "panda-2026-12-10.db" {
		t.Errorf("got %q, want panda-2026-12-10.db", got)
	}
}

// TestOldBackups: with 32 backups (not in order), the 2 oldest must be deleted.
func TestOldBackups(t *testing.T) {
	names := []string{}
	for day := 32; day >= 1; day-- { // newest first, to check the sorting
		date := time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC).AddDate(0, 0, day-1)
		names = append(names, fmt.Sprintf("panda-%s.db", date.Format("2006-01-02")))
	}

	got := oldBackups(names, 30)
	if len(got) != 2 || got[0] != "panda-2026-11-01.db" || got[1] != "panda-2026-11-02.db" {
		t.Errorf("got %v, want [panda-2026-11-01.db panda-2026-11-02.db]", got)
	}
	if oldBackups(names[:30], 30) != nil {
		t.Error("with 30 backups, nothing should be deleted")
	}
}
