package service

import (
	"database/sql"
	"errors"
	"time"

	"golang.org/x/crypto/bcrypt"

	"panda-land/internal/store"
	"panda-land/internal/tokens"
)

var (
	ErrBadCredentials  = errors.New("bad_credentials")
	ErrNoAdminPassword = errors.New("no users yet: set PANDA_ADMIN_PASSWORD to create the first admin, e.g. PANDA_ADMIN_PASSWORD='a-long-secret' go run .")
)

// dummyHash is compared when the username is unknown, so a wrong username
// takes as long as a wrong password and nobody can guess usernames by timing.
var dummyHash, _ = bcrypt.GenerateFromPassword([]byte("not-a-real-password"), bcrypt.DefaultCost)

// Login is the answer to a successful login.
type Login struct {
	Token     string
	User      tokens.User
	ExpiresAt string // "HH:MM" in Casablanca time
}

// EnsureFirstAdmin creates the user "admin" when there are no users yet.
// adminPassword comes from the environment variable PANDA_ADMIN_PASSWORD.
func EnsureFirstAdmin(conn *sql.DB, adminPassword string) error {
	count, err := store.CountUsers(conn)
	if err != nil {
		return err
	}
	if count > 0 {
		return nil
	}
	if adminPassword == "" {
		return ErrNoAdminPassword
	}
	hash, err := hashPassword(adminPassword)
	if err != nil {
		return err
	}
	_, err = store.InsertUser(conn, "admin", hash, "admin")
	return err
}

// LogIn checks the username and password and gives a new token.
// An unknown user and a wrong password give the same error.
func LogIn(conn *sql.DB, tokenStore *tokens.Store, username, password string, now time.Time) (Login, error) {
	if username == "" || password == "" {
		return Login{}, ErrBadRequest
	}

	id, hash, role, found, err := store.UserByUsername(conn, username)
	if err != nil {
		return Login{}, err
	}
	if !found {
		passwordMatches(string(dummyHash), password) // same time as a real check
		return Login{}, ErrBadCredentials
	}
	if !passwordMatches(hash, password) {
		return Login{}, ErrBadCredentials
	}

	user := tokens.User{ID: id, Username: username, Role: role}
	token, expiresAt, err := tokenStore.Create(user, now)
	if err != nil {
		return Login{}, err
	}
	return Login{Token: token, User: user, ExpiresAt: expiresAt.In(casablanca).Format("15:04")}, nil
}

// hashPassword returns the bcrypt hash of a password.
func hashPassword(password string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(hash), err
}

// passwordMatches tells if the password is the one the hash was made from.
func passwordMatches(hash, password string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) == nil
}
