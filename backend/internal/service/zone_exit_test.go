package service

import (
	"errors"
	"testing"
)

// TestNextState checks every allowed and refused state change.
func TestNextState(t *testing.T) {
	endsAt := wednesdayAt(15, 0)
	before := wednesdayAt(14, 30)
	after := wednesdayAt(15, 10)

	cases := []struct {
		name      string
		action    string
		state     string
		now       string // "before" or "after" ends_at
		wantState string
		wantErr   error
	}{
		{"temp inside", "temp", "inside", "before", "temp_out", nil},
		{"temp out", "temp", "out", "before", "", ErrBadState},
		{"back in time", "back", "temp_out", "before", "inside", nil},
		{"back too late", "back", "temp_out", "after", "", ErrTimeOver},
		{"back inside", "back", "inside", "before", "", ErrBadState},
		{"final inside", "final", "inside", "before", "out", nil},
		{"final temp_out", "final", "temp_out", "after", "out", nil},
		{"final out", "final", "out", "before", "", ErrBadState},
	}
	for _, c := range cases {
		now := before
		if c.now == "after" {
			now = after
		}
		got, err := nextState(c.action, c.state, now, endsAt)
		if got != c.wantState || !errors.Is(err, c.wantErr) {
			t.Errorf("%s: got (%q, %v), want (%q, %v)", c.name, got, err, c.wantState, c.wantErr)
		}
	}
}
