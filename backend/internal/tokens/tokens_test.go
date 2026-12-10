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

// TestRemoveUser: every token of the user is removed, the tokens of another user stay.
func TestRemoveUser(t *testing.T) {
	s := NewStore()
	now := time.Date(2026, 12, 10, 9, 0, 0, 0, time.UTC)
	karim := User{ID: 2, Username: "karim", Role: "cashier"}
	admin := User{ID: 1, Username: "admin", Role: "admin"}

	karimPhone, _, _ := s.Create(karim, now)
	karimPC, _, _ := s.Create(karim, now)
	adminToken, _, _ := s.Create(admin, now)

	s.RemoveUser(karim.ID)

	if _, ok := s.Find(karimPhone, now); ok {
		t.Error("karim's first token was not removed")
	}
	if _, ok := s.Find(karimPC, now); ok {
		t.Error("karim's second token was not removed")
	}
	if _, ok := s.Find(adminToken, now); !ok {
		t.Error("admin's token was removed too")
	}
}
