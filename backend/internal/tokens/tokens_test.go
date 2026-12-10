package tokens

import (
	"testing"
	"time"
)

// TestTokenStore: a new token is found, an expired one is not, a removed one is not.
func TestTokenStore(t *testing.T) {
	s := NewStore()
	now := time.Date(2026, 12, 10, 9, 0, 0, 0, time.UTC)
	admin := User{ID: 1, Username: "admin", Role: "admin"}

	token, _, err := s.Create(admin, now)
	if err != nil {
		t.Fatal(err)
	}
	if len(token) != 64 {
		t.Errorf("token length = %d, want 64 hex characters", len(token))
	}

	if user, ok := s.Find(token, now.Add(time.Hour)); !ok || user != admin {
		t.Errorf("new token: got (%+v, %v), want (%+v, true)", user, ok, admin)
	}
	if _, ok := s.Find(token, now.Add(12*time.Hour)); ok {
		t.Error("expired token (after 12 hours) was found")
	}

	token2, _, _ := s.Create(admin, now)
	s.Remove(token2)
	if _, ok := s.Find(token2, now); ok {
		t.Error("removed token was found")
	}
}
