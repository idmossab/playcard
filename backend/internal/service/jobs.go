package service

import (
	"database/sql"
	"errors"
	"os"
	"path/filepath"
	"sort"
	"time"

	"panda-land/internal/store"
)

// backupsToKeep is how many daily backup files stay in the backup folder.
const backupsToKeep = 30

// CloseSessionsIfHallClosed finishes every active or waiting zone session when the hall
// is closed. All kids go "out". No refund, no ledger row. It returns how many were closed.
func CloseSessionsIfHallClosed(conn *sql.DB, now time.Time) (int64, error) {
	settings, err := store.AllSettings(conn)
	if err != nil {
		return 0, err
	}
	closed, err := shouldClose(now, settings)
	if err != nil || !closed {
		return 0, err
	}

	tx, err := conn.Begin()
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()

	count, err := store.CloseAllOpenSessions(tx)
	if err != nil {
		return 0, err
	}
	return count, tx.Commit()
}

// DailyBackup copies the database to dir/panda-YYYY-MM-DD.db once a day, after closing
// time, then deletes the oldest backups. It returns the new file, or "" if nothing was done.
func DailyBackup(conn *sql.DB, now time.Time, dir string) (string, error) {
	settings, err := store.AllSettings(conn)
	if err != nil {
		return "", err
	}
	after, err := afterClosing(now, settings)
	if err != nil || !after {
		return "", err
	}

	path := filepath.Join(dir, backupFileName(now))
	if _, err := os.Stat(path); err == nil {
		return "", nil // today's backup is already done
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	if err := store.BackupInto(conn, path); err != nil {
		return "", err
	}
	return path, deleteOldBackups(dir)
}

// deleteOldBackups keeps only the newest backup files in dir.
func deleteOldBackups(dir string) error {
	paths, err := filepath.Glob(filepath.Join(dir, "panda-*.db"))
	if err != nil {
		return err
	}
	for _, path := range oldBackups(paths, backupsToKeep) {
		if err := os.Remove(path); err != nil {
			return err
		}
	}
	return nil
}

// shouldClose says if the hall is closed at this time (before opening, or from closing time on).
// It uses no database, so it is easy to test.
func shouldClose(now time.Time, settings map[string]string) (bool, error) {
	_, err := closingTimeIfOpen(now, settings)
	if errors.Is(err, ErrHallClosed) {
		return true, nil
	}
	return false, err
}

// afterClosing says if today's closing time has passed.
// Not "before opening": after midnight the date changes, and a backup made at 00:01
// would take tonight's file name, so tonight's backup would be skipped.
func afterClosing(now time.Time, settings map[string]string) (bool, error) {
	now = now.In(casablanca)
	_, closing, err := todayHours(now, settings)
	if err != nil {
		return false, err
	}
	return !now.Before(closing), nil
}

// backupFileName gives the backup file name for the day of now, in Casablanca time.
func backupFileName(now time.Time) string {
	return "panda-" + now.In(casablanca).Format("2006-01-02") + ".db"
}

// oldBackups returns the files to delete so that only the `keep` newest stay.
// The date is in the name, so sorting the names sorts from oldest to newest.
func oldBackups(names []string, keep int) []string {
	if len(names) <= keep {
		return nil
	}
	sorted := append([]string{}, names...) // a copy, so the caller's list is not changed
	sort.Strings(sorted)
	return sorted[:len(sorted)-keep]
}
