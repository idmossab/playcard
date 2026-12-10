package store

import "database/sql"

// BackupInto writes a full copy of the database to a new file at path.
// The file must not exist yet.
func BackupInto(conn *sql.DB, path string) error {
	_, err := conn.Exec(`VACUUM INTO ?`, path)
	return err
}
