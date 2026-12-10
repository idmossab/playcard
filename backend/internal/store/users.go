package store

import (
	"database/sql"
	"errors"
)

// CountUsers returns how many staff users exist.
func CountUsers(conn *sql.DB) (int64, error) {
	var n int64
	err := conn.QueryRow(`SELECT COUNT(*) FROM users`).Scan(&n)
	return n, err
}

// InsertUser adds a staff user. passwordHash is the bcrypt hash, never the password.
func InsertUser(conn *sql.DB, username, passwordHash, role string) error {
	_, err := conn.Exec(
		`INSERT INTO users (username, password_hash, role) VALUES (?, ?, ?)`, username, passwordHash, role,
	)
	return err
}

// UserByUsername returns a user's id, bcrypt hash and role.
func UserByUsername(conn *sql.DB, username string) (id int64, passwordHash, role string, found bool, err error) {
	err = conn.QueryRow(
		`SELECT id, password_hash, role FROM users WHERE username = ?`, username,
	).Scan(&id, &passwordHash, &role)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, "", "", false, nil
	}
	return id, passwordHash, role, err == nil, err
}
