package service

import (
	"database/sql"
	"errors"
	"strings"
	"unicode/utf8"

	"panda-land/internal/store"
	"panda-land/internal/tokens"
)

var (
	ErrBadRole       = errors.New("bad_role")
	ErrUsernameTaken = errors.New("username_taken")
	ErrUnknownUser   = errors.New("unknown_user")
)

// passwordOK is the password rule: at least 8 characters.
// bcrypt only reads the first 72 bytes, so longer passwords are refused too.
func passwordOK(password string) bool {
	return utf8.RuneCountInString(password) >= 8 && len(password) <= 72
}

// CreateUser adds a staff user (role "cashier" or "admin").
func CreateUser(conn *sql.DB, username, password, role string) (store.User, error) {
	username = strings.TrimSpace(username)
	if username == "" || !passwordOK(password) {
		return store.User{}, ErrBadRequest
	}
	if role != "cashier" && role != "admin" {
		return store.User{}, ErrBadRole
	}

	_, _, _, taken, err := store.UserByUsername(conn, username)
	if err != nil {
		return store.User{}, err
	}
	if taken {
		return store.User{}, ErrUsernameTaken
	}

	hash, err := hashPassword(password)
	if err != nil {
		return store.User{}, err
	}
	id, err := store.InsertUser(conn, username, hash, role)
	if err != nil {
		return store.User{}, err
	}
	return store.User{ID: id, Username: username, Role: role}, nil
}

// ListUsers returns every staff user, without passwords or hashes.
func ListUsers(conn *sql.DB) ([]store.User, error) {
	return store.ListUsers(conn)
}

// ResetPassword lets an admin give another user a new password.
// All that user's tokens are removed: they must log in again.
func ResetPassword(conn *sql.DB, tokenStore *tokens.Store, username, newPassword string) error {
	userID, _, _, found, err := store.UserByUsername(conn, username)
	if err != nil {
		return err
	}
	if !found {
		return ErrUnknownUser
	}
	if !passwordOK(newPassword) {
		return ErrBadRequest
	}
	return savePassword(conn, tokenStore, userID, newPassword)
}

// ChangeMyPassword lets a logged-in user change their own password.
// The old password must be right. All their tokens are removed: they must log in again.
func ChangeMyPassword(conn *sql.DB, tokenStore *tokens.Store, me tokens.User, oldPassword, newPassword string) error {
	_, hash, _, found, err := store.UserByUsername(conn, me.Username)
	if err != nil {
		return err
	}
	if !found || !passwordMatches(hash, oldPassword) {
		return ErrBadCredentials
	}
	if !passwordOK(newPassword) {
		return ErrBadRequest
	}
	return savePassword(conn, tokenStore, me.ID, newPassword)
}

// savePassword stores the hash of the new password and logs the user out everywhere.
func savePassword(conn *sql.DB, tokenStore *tokens.Store, userID int64, newPassword string) error {
	hash, err := hashPassword(newPassword)
	if err != nil {
		return err
	}
	if err := store.SetPasswordHash(conn, userID, hash); err != nil {
		return err
	}
	tokenStore.RemoveUser(userID)
	return nil
}
