package service

import (
	"errors"
	"testing"
)

// TestExtendedEnd: the new end is the old end + 1 hour, and must not be after closing (20:00).
func TestExtendedEnd(t *testing.T) {
	closing := wednesdayAt(20, 0)

	got, err := extendedEnd(wednesdayAt(18, 0), closing)
	if err != nil || !got.Equal(wednesdayAt(19, 0)) {
		t.Errorf("ends 18:00: got (%s, %v), want (19:00, nil)", got.Format("15:04"), err)
	}

	_, err = extendedEnd(wednesdayAt(19, 30), closing)
	if !errors.Is(err, ErrAfterClosing) {
		t.Errorf("ends 19:30: err = %v, want after_closing", err)
	}

	// Time already over (ended 18:55, it is 19:00 now): still old end + 1 hour, not now + 1 hour.
	got, err = extendedEnd(wednesdayAt(18, 55), closing)
	if err != nil || !got.Equal(wednesdayAt(19, 55)) {
		t.Errorf("ends 18:55: got (%s, %v), want (19:55, nil)", got.Format("15:04"), err)
	}
}
