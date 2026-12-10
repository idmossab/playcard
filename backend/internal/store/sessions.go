package store

import (
	"database/sql"
	"errors"
)

// CardTypeByID returns the card's type (1 or 2).
func CardTypeByID(tx *sql.Tx, cardID int64) (int64, error) {
	var t int64
	err := tx.QueryRow(`SELECT type FROM cards WHERE id = ?`, cardID).Scan(&t)
	return t, err
}

// OpenSession returns the card's "waiting" or "active" session, if there is one.
// endsAt is in UTC, "YYYY-MM-DD HH:MM:SS".
func OpenSession(tx *sql.Tx, cardID int64) (sessionID int64, endsAt string, found bool, err error) {
	err = tx.QueryRow(
		`SELECT id, COALESCE(ends_at, '') FROM sessions
		 WHERE card_id = ? AND status IN ('waiting', 'active')
		 ORDER BY id DESC LIMIT 1`, cardID,
	).Scan(&sessionID, &endsAt)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, "", false, nil
	}
	return sessionID, endsAt, err == nil, err
}

// ChildrenInZone counts the children inside the zone now ("inside" or "temp_out" in an active session).
func ChildrenInZone(tx *sql.Tx) (int64, error) {
	var n int64
	err := tx.QueryRow(
		`SELECT COUNT(*) FROM session_kids k
		 JOIN sessions s ON s.id = k.session_id
		 WHERE s.status = 'active' AND k.state IN ('inside', 'temp_out')`,
	).Scan(&n)
	return n, err
}

// ChildIDs returns the ids of the card's children.
func ChildIDs(tx *sql.Tx, cardID int64) ([]int64, error) {
	rows, err := tx.Query(`SELECT id FROM children WHERE card_id = ? ORDER BY id`, cardID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	ids := []int64{}
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}

// InsertActiveSession adds an "active" session and returns its id. Times are UTC text.
func InsertActiveSession(tx *sql.Tx, cardID int64, pkg, startedAt, endsAt string) (int64, error) {
	res, err := tx.Exec(
		`INSERT INTO sessions (card_id, package, status, started_at, ends_at) VALUES (?, ?, 'active', ?, ?)`,
		cardID, pkg, startedAt, endsAt,
	)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

// InsertSessionKid puts one child in a session, with state "inside".
func InsertSessionKid(tx *sql.Tx, sessionID, childID int64) error {
	_, err := tx.Exec(`INSERT INTO session_kids (session_id, child_id, state) VALUES (?, ?, 'inside')`, sessionID, childID)
	return err
}
