package store

import "database/sql"

// AllSettings returns every setting as key -> value (values are text).
func AllSettings(conn *sql.DB) (map[string]string, error) {
	rows, err := conn.Query(`SELECT key, value FROM settings`)
	if err != nil {
		return nil, err
	}
	return scanSettings(rows)
}

// AllSettingsTx is AllSettings, inside a transaction.
func AllSettingsTx(tx *sql.Tx) (map[string]string, error) {
	rows, err := tx.Query(`SELECT key, value FROM settings`)
	if err != nil {
		return nil, err
	}
	return scanSettings(rows)
}

// scanSettings reads key/value rows into a map, then closes the rows.
func scanSettings(rows *sql.Rows) (map[string]string, error) {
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
