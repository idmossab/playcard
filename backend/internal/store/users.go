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

// User is a staff member as the admin sees it (no password, no hash).
type User struct {
	ID       int64
	Username string
	Role     string
}

// InsertUser adds a staff user and returns its id. passwordHash is the bcrypt hash, never the password.
func InsertUser(conn *sql.DB, username, passwordHash, role string) (int64, error) {
	res, err := conn.Exec(
		`INSERT INTO users (username, password_hash, role) VALUES (?, ?, ?)`, username, passwordHash, role,
	)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

// ListUsers returns every staff user, oldest first.
func ListUsers(conn *sql.DB) ([]User, error) {
	rows, err := conn.Query(`SELECT id, username, role FROM users ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	users := []User{}
	for rows.Next() {
		var u User
		if err := rows.Scan(&u.ID, &u.Username, &u.Role); err != nil {
			return nil, err
		}
		users = append(users, u)
	}
	return users, rows.Err()
}

// SetPasswordHash saves a new bcrypt hash for the user.
func SetPasswordHash(conn *sql.DB, userID int64, passwordHash string) error {
	_, err := conn.Exec(`UPDATE users SET password_hash = ? WHERE id = ?`, passwordHash, userID)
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
