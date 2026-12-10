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

// Session is one zone session.
type Session struct {
	ID      int64
	Status  string // "waiting", "active" or "finished"
	Package string // "1h", "2h" or "3h"
	EndsAt  string // UTC "YYYY-MM-DD HH:MM:SS", "" while waiting
}

// OpenSession returns the card's "waiting" or "active" session, if there is one.
func OpenSession(tx *sql.Tx, cardID int64) (s Session, found bool, err error) {
	err = tx.QueryRow(
		`SELECT id, status, package, COALESCE(ends_at, '') FROM sessions
		 WHERE card_id = ? AND status IN ('waiting', 'active')
		 ORDER BY id DESC LIMIT 1`, cardID,
	).Scan(&s.ID, &s.Status, &s.Package, &s.EndsAt)
	if errors.Is(err, sql.ErrNoRows) {
		return Session{}, false, nil
	}
	return s, err == nil, err
}

// WaitingSessionIDs returns the waiting list: the "waiting" sessions, first one first.
func WaitingSessionIDs(tx *sql.Tx) ([]int64, error) {
	rows, err := tx.Query(`SELECT id FROM sessions WHERE status = 'waiting' ORDER BY id`)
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

// InsertWaitingSession puts the card on the waiting list. No times yet.
func InsertWaitingSession(tx *sql.Tx, cardID int64, pkg string) error {
	_, err := tx.Exec(`INSERT INTO sessions (card_id, package, status) VALUES (?, ?, 'waiting')`, cardID, pkg)
	return err
}

// ActivateSession turns a "waiting" session into an "active" one. Times are UTC text.
func ActivateSession(tx *sql.Tx, sessionID int64, startedAt, endsAt string) error {
	_, err := tx.Exec(
		`UPDATE sessions SET status = 'active', started_at = ?, ends_at = ? WHERE id = ?`,
		startedAt, endsAt, sessionID,
	)
	return err
}

// SetSessionEndsAt changes the end time of a session. endsAt is UTC text.
func SetSessionEndsAt(tx *sql.Tx, sessionID int64, endsAt string) error {
	_, err := tx.Exec(`UPDATE sessions SET ends_at = ? WHERE id = ?`, endsAt, sessionID)
	return err
}

// SessionKid is one child in a session, with their state ("inside", "temp_out" or "out").
type SessionKid struct {
	ChildID int64
	Name    string
	State   string
}

// SessionKids returns every child of the session, with their name and state.
func SessionKids(tx *sql.Tx, sessionID int64) ([]SessionKid, error) {
	rows, err := tx.Query(
		`SELECT k.child_id, c.name, k.state FROM session_kids k
		 JOIN children c ON c.id = k.child_id
		 WHERE k.session_id = ?
		 ORDER BY k.child_id`, sessionID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	kids := []SessionKid{}
	for rows.Next() {
		var k SessionKid
		if err := rows.Scan(&k.ChildID, &k.Name, &k.State); err != nil {
			return nil, err
		}
		kids = append(kids, k)
	}
	return kids, rows.Err()
}

// SetKidState changes one child's state in a session.
func SetKidState(tx *sql.Tx, sessionID, childID int64, state string) error {
	_, err := tx.Exec(`UPDATE session_kids SET state = ? WHERE session_id = ? AND child_id = ?`, state, sessionID, childID)
	return err
}

// SetAllKidsOut sets every child of the session to "out".
func SetAllKidsOut(tx *sql.Tx, sessionID int64) error {
	_, err := tx.Exec(`UPDATE session_kids SET state = 'out' WHERE session_id = ?`, sessionID)
	return err
}

// FinishSession sets the session status to "finished".
func FinishSession(tx *sql.Tx, sessionID int64) error {
	_, err := tx.Exec(`UPDATE sessions SET status = 'finished' WHERE id = ?`, sessionID)
	return err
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

// CloseAllOpenSessions sets the kids of every "active" or "waiting" session to "out",
// then sets those sessions to "finished". It returns how many sessions were closed.
func CloseAllOpenSessions(tx *sql.Tx) (int64, error) {
	_, err := tx.Exec(
		`UPDATE session_kids SET state = 'out'
		 WHERE session_id IN (SELECT id FROM sessions WHERE status IN ('active', 'waiting'))`,
	)
	if err != nil {
		return 0, err
	}
	result, err := tx.Exec(`UPDATE sessions SET status = 'finished' WHERE status IN ('active', 'waiting')`)
	if err != nil {
		return 0, err
	}
	return result.RowsAffected()
}
