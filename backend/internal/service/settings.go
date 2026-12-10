package service

import (
	"context"
	"database/sql"
	"errors"
	"sort"
	"strconv"
	"strings"
	"time"

	"panda-land/internal/store"
)

var (
	ErrUnknownSetting = errors.New("unknown_setting")
	ErrBadValue       = errors.New("bad_value")
)

// GetSettings returns every setting as key -> value.
func GetSettings(conn *sql.DB) (map[string]string, error) {
	return store.AllSettings(conn)
}

// UpdateSettings saves one or more settings in one transaction: if one is bad, nothing is saved.
// With ErrUnknownSetting or ErrBadValue, badKey says which key is wrong.
// It returns every setting after the change.
func UpdateSettings(ctx context.Context, conn *sql.DB, changes map[string]string) (settings map[string]string, badKey string, err error) {
	if len(changes) == 0 {
		return nil, "", ErrBadRequest
	}

	tx, err := conn.BeginTx(ctx, nil)
	if err != nil {
		return nil, "", err
	}
	defer tx.Rollback()

	current, err := store.AllSettingsTx(tx)
	if err != nil {
		return nil, "", err
	}

	// Sorted keys, so the same bad request always names the same key.
	keys := []string{}
	for key := range changes {
		keys = append(keys, key)
	}
	sort.Strings(keys)

	for _, key := range keys {
		if _, exists := current[key]; !exists {
			return nil, key, ErrUnknownSetting
		}
		if !settingValueOK(key, changes[key]) {
			return nil, key, ErrBadValue
		}
		if err := store.SetSetting(tx, key, changes[key]); err != nil {
			return nil, "", err
		}
	}
	if err := tx.Commit(); err != nil {
		return nil, "", err
	}

	settings, err = store.AllSettings(conn)
	return settings, "", err
}

// settingValueOK is the value rule. "hours_..." keys need "HH:MM-HH:MM" with opening
// before closing; every other key needs a whole number >= 0.
// It uses no database, so it is easy to test.
func settingValueOK(key, value string) bool {
	if strings.HasPrefix(key, "hours_") {
		return openingHoursOK(value)
	}
	n, err := strconv.ParseInt(value, 10, 64)
	return err == nil && n >= 0
}

// openingHoursOK checks "10:00-20:00": two valid times, the first one before the second.
func openingHoursOK(value string) bool {
	from, to, found := strings.Cut(value, "-")
	if !found {
		return false
	}
	opening, err := time.Parse("15:04", from)
	if err != nil {
		return false
	}
	closing, err := time.Parse("15:04", to)
	if err != nil {
		return false
	}
	return opening.Before(closing)
}
