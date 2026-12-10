package service

import (
	"context"
	"database/sql"
	"errors"
	"strconv"
	"time"

	"panda-land/internal/store"
)

var (
	ErrBadPackage   = errors.New("bad_package")
	ErrAfterClosing = errors.New("after_closing")
	ErrZoneFull     = errors.New("zone_full")
)

// sqliteTimeFormat is the format of SQLite's datetime('now'). We store times in UTC.
const sqliteTimeFormat = "2006-01-02 15:04:05"

// ZoneEntry is the answer to a zone entry.
type ZoneEntry struct {
	SessionID int64
	EndsAt    string // "HH:MM" in Casablanca time
	Balance   int64
}

// ZoneEnter opens an active zone session for a card and charges the package.
// With ErrNotEnoughPoints, the returned Balance is the current balance.
func ZoneEnter(ctx context.Context, conn *sql.DB, deviceID int64, kind, cardUID, pkg, requestID string, now time.Time) (ZoneEntry, error) {
	if kind != "zone_door" {
		return ZoneEntry{}, ErrNotZoneDoor
	}
	if cardUID == "" || pkg == "" || requestID == "" {
		return ZoneEntry{}, ErrBadRequest
	}
	if packageHours(pkg) == 0 {
		return ZoneEntry{}, ErrBadPackage
	}

	tx, err := conn.BeginTx(ctx, nil)
	if err != nil {
		return ZoneEntry{}, err
	}
	defer tx.Rollback()

	// Same request_id seen before: answer with the open session, charge nothing.
	prevCard, seen, err := store.CardByRequestID(tx, requestID)
	if err != nil {
		return ZoneEntry{}, err
	}
	if seen {
		return currentEntry(tx, prevCard)
	}

	entry, err := enterZone(tx, deviceID, cardUID, pkg, requestID, now)
	if err != nil {
		return entry, err
	}
	if err := tx.Commit(); err != nil {
		return ZoneEntry{}, err
	}
	return entry, nil
}

// enterZone applies rules 5 to 13 inside tx.
func enterZone(tx *sql.Tx, deviceID int64, cardUID, pkg, requestID string, now time.Time) (ZoneEntry, error) {
	cardID, err := findCardWithoutSession(tx, cardUID)
	if err != nil {
		return ZoneEntry{}, err
	}

	settings, err := store.AllSettingsTx(tx)
	if err != nil {
		return ZoneEntry{}, err
	}
	cardType, err := store.CardTypeByID(tx, cardID)
	if err != nil {
		return ZoneEntry{}, err
	}
	balance, err := store.Balance(tx, cardID)
	if err != nil {
		return ZoneEntry{}, err
	}

	price, err := checkPackageAllowed(now, settings, cardType, balance, pkg)
	if err != nil {
		return ZoneEntry{Balance: balance}, err
	}
	if err := checkZoneHasRoom(tx, settings, cardType); err != nil {
		return ZoneEntry{}, err
	}

	sessionID, endsAt, err := saveZoneEntry(tx, deviceID, cardID, pkg, price, requestID, now)
	if err != nil {
		return ZoneEntry{}, err
	}
	return ZoneEntry{SessionID: sessionID, EndsAt: localClock(endsAt), Balance: balance - price}, nil
}

// findCardWithoutSession returns the card id, or unknown_card / card_blocked / session_already_open.
func findCardWithoutSession(tx *sql.Tx, cardUID string) (int64, error) {
	cardID, err := findActiveCard(tx, cardUID)
	if err != nil {
		return 0, err
	}
	_, _, open, err := store.OpenSession(tx, cardID)
	if err != nil {
		return 0, err
	}
	if open {
		return 0, ErrSessionAlreadyOpen
	}
	return cardID, nil
}

// checkPackageAllowed uses the same rules as POST /api/zone/card and returns the price.
func checkPackageAllowed(now time.Time, settings map[string]string, cardType, balance int64, pkg string) (int64, error) {
	packages, err := zonePackages(now, settings, cardType, balance)
	if err != nil {
		return 0, err // hall_closed
	}
	for _, p := range packages {
		if p.Name != pkg {
			continue
		}
		if p.Reason == "after_closing" {
			return 0, ErrAfterClosing
		}
		if p.Reason == "not_enough_points" {
			return 0, ErrNotEnoughPoints
		}
		return p.Price, nil
	}
	return 0, ErrBadPackage
}

// checkZoneHasRoom counts the children inside and compares with zone_capacity.
func checkZoneHasRoom(tx *sql.Tx, settings map[string]string, cardType int64) error {
	capacity, err := strconv.ParseInt(settings["zone_capacity"], 10, 64)
	if err != nil {
		return err
	}
	inside, err := store.ChildrenInZone(tx)
	if err != nil {
		return err
	}
	// A type 1 card brings 1 child, a type 2 card brings 2.
	return checkCapacity(capacity, inside, cardType)
}

// checkCapacity is the capacity rule: there must be room for every child of the card.
func checkCapacity(capacity, inside, placesNeeded int64) error {
	if inside+placesNeeded > capacity {
		return ErrZoneFull
	}
	return nil
}

// saveZoneEntry inserts the session, its children and the ledger row.
// It returns the session id and ends_at (UTC text).
func saveZoneEntry(tx *sql.Tx, deviceID, cardID int64, pkg string, price int64, requestID string, now time.Time) (int64, string, error) {
	startedAt := now.UTC().Format(sqliteTimeFormat)
	endsAt := now.Add(time.Duration(packageHours(pkg)) * time.Hour).UTC().Format(sqliteTimeFormat)

	sessionID, err := store.InsertActiveSession(tx, cardID, pkg, startedAt, endsAt)
	if err != nil {
		return 0, "", err
	}
	childIDs, err := store.ChildIDs(tx, cardID)
	if err != nil {
		return 0, "", err
	}
	for _, childID := range childIDs {
		if err := store.InsertSessionKid(tx, sessionID, childID); err != nil {
			return 0, "", err
		}
	}
	if err := store.InsertLedger(tx, cardID, -price, 0, "zone", deviceID, requestID); err != nil {
		return 0, "", err
	}
	return sessionID, endsAt, nil
}

// currentEntry answers a repeated request_id: the card's open session (if any) and its balance.
func currentEntry(tx *sql.Tx, cardID int64) (ZoneEntry, error) {
	sessionID, endsAt, _, err := store.OpenSession(tx, cardID)
	if err != nil {
		return ZoneEntry{}, err
	}
	balance, err := store.Balance(tx, cardID)
	if err != nil {
		return ZoneEntry{}, err
	}
	return ZoneEntry{SessionID: sessionID, EndsAt: localClock(endsAt), Balance: balance}, nil
}

// packageHours turns "1h", "2h", "3h" into 1, 2, 3. Anything else gives 0.
func packageHours(pkg string) int {
	switch pkg {
	case "1h":
		return 1
	case "2h":
		return 2
	case "3h":
		return 3
	}
	return 0
}

// localClock turns a UTC "YYYY-MM-DD HH:MM:SS" into "HH:MM" Casablanca time ("" stays "").
func localClock(utc string) string {
	t, err := time.ParseInLocation(sqliteTimeFormat, utc, time.UTC)
	if err != nil {
		return ""
	}
	return t.In(casablanca).Format("15:04")
}
