package store

import "database/sql"

// HasOpenSession tells if the card has a session that is "waiting" or "active".
func HasOpenSession(conn *sql.DB, cardID int64) (bool, error) {
	var n int64
	err := conn.QueryRow(
		`SELECT COUNT(*) FROM sessions WHERE card_id = ? AND status IN ('waiting', 'active')`, cardID,
	).Scan(&n)
	return n > 0, err
}

// AllSettings returns every setting as key -> value (values are text).
func AllSettings(conn *sql.DB) (map[string]string, error) {
	rows, err := conn.Query(`SELECT key, value FROM settings`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	settings := map[string]string{}
	for rows.Next() {
		var key, value string
		if err := rows.Scan(&key, &value); err != nil {
			return nil, err
		}
		settings[key] = value
	}
	return settings, rows.Err()
}
