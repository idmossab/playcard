// Package tokens keeps the staff login tokens in memory.
// After a server restart the map is empty, so everyone logs in again.
package tokens

import (
	"crypto/rand"
	"encoding/hex"
	"sync"
	"time"
)

// Lifetime is how long a token works after login.
const Lifetime = 12 * time.Hour

// User is the logged-in staff member a token belongs to.
type User struct {
	ID       int64
	Username string
	Role     string // "admin" or "cashier"
}

// entry is what the store keeps for one token.
type entry struct {
	user      User
	expiresAt time.Time
}

// Store is the token map. Requests run in parallel goroutines,
// so every use of the map takes the lock first.
type Store struct {
	mu     sync.Mutex
	tokens map[string]entry
}

// NewStore returns an empty token store.
func NewStore() *Store {
	return &Store{tokens: map[string]entry{}}
}

// Create makes a new random token for the user, valid for Lifetime from now.
func (s *Store) Create(user User, now time.Time) (token string, expiresAt time.Time, err error) {
	token, err = NewSecret()
	if err != nil {
		return "", time.Time{}, err
	}
	expiresAt = now.Add(Lifetime)

	s.mu.Lock()
	defer s.mu.Unlock()
	s.tokens[token] = entry{user: user, expiresAt: expiresAt}
	return token, expiresAt, nil
}

// Find returns the user of a token. An unknown or expired token is not found
// (an expired one is also removed from the map).
func (s *Store) Find(token string, now time.Time) (User, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	e, ok := s.tokens[token]
	if !ok {
		return User{}, false
	}
	if !now.Before(e.expiresAt) {
		delete(s.tokens, token)
		return User{}, false
	}
	return e.user, true
}

// Remove deletes a token (logout).
func (s *Store) Remove(token string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.tokens, token)
}

// RemoveUser deletes every token of this user (after a password change).
func (s *Store) RemoveUser(userID int64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for token, e := range s.tokens {
		if e.user.ID == userID {
			delete(s.tokens, token) // deleting while ranging over a map is allowed in Go
		}
	}
}

// NewSecret returns 32 random bytes from crypto/rand, as 64 hex characters.
// Used for login tokens and device api keys.
func NewSecret() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}
