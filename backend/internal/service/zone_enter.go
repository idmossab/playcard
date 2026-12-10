package service

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"panda-land/internal/store"
)

var (
	ErrBadPackage   = errors.New("bad_package")
	ErrAfterClosing = errors.New("after_closing")
)

// sqliteTimeFormat is the format of SQLite's datetime('now'). We store times in UTC.
const sqliteTimeFormat = "2006-01-02 15:04:05"

// ZoneEntry is the answer to a zone entry.
type ZoneEntry struct {
	Status    string // "active" (inside now) or "waiting" (on the waiting list)
	SessionID int64
	EndsAt    string // "HH:MM" in Casablanca time
	Balance   int64
	Position  int // place in the waiting list (1 = first)
}

// zoneVisit groups what we know about the card that wants to enter.
type zoneVisit struct {
	DeviceID  int64
	CardID    int64
	CardType  int64
	Balance   int64
	Settings  map[string]string
	RequestID string
	Now       time.Time
}

// ZoneEnter lets a card enter the zone, or puts it on the waiting list.
// With ErrNotEnoughPoints, the returned Balance is the current balance.
// With ErrNotYourTurn, the returned Position is the place in the waiting list.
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

// enterZone finds the card, then lets a waiting card take its turn,
// or lets a new card enter (or wait). It runs inside tx.
func enterZone(tx *sql.Tx, deviceID int64, cardUID, pkg, requestID string, now time.Time) (ZoneEntry, error) {
	cardID, err := findActiveCard(tx, cardUID)
	if err != nil {
		return ZoneEntry{}, err
	}
	session, open, err := store.OpenSession(tx, cardID)
	if err != nil {
		return ZoneEntry{}, err
	}
	if open && session.Status == "active" {
		return ZoneEntry{}, ErrSessionAlreadyOpen
	}

	visit, err := loadZoneVisit(tx, deviceID, cardID, requestID, now)
	if err != nil {
		return ZoneEntry{}, err
	}
	if open {
		return enterFromWaitingList(tx, visit, session)
	}
	return enterNewCard(tx, visit, pkg)
}

// loadZoneVisit reads the settings, the card type and the balance.
func loadZoneVisit(tx *sql.Tx, deviceID, cardID int64, requestID string, now time.Time) (zoneVisit, error) {
	settings, err := store.AllSettingsTx(tx)
	if err != nil {
		return zoneVisit{}, err
	}
	cardType, err := store.CardTypeByID(tx, cardID)
	if err != nil {
		return zoneVisit{}, err
	}
	balance, err := store.Balance(tx, cardID)
	if err != nil {
		return zoneVisit{}, err
	}
	return zoneVisit{
		DeviceID: deviceID, CardID: cardID, CardType: cardType, Balance: balance,
		Settings: settings, RequestID: requestID, Now: now,
	}, nil
}

// enterNewCard is for a card with no open session. If it is not its turn
// (zone full, or people already waiting), it goes to the end of the waiting list.
func enterNewCard(tx *sql.Tx, v zoneVisit, pkg string) (ZoneEntry, error) {
	price, err := checkPackageAllowed(v.Now, v.Settings, v.CardType, v.Balance, pkg)
	if err != nil {
		return ZoneEntry{Balance: v.Balance}, err
	}

	waiting, freePlaces, err := zoneQueue(tx, v.Settings)
	if err != nil {
		return ZoneEntry{}, err
	}
	position := len(waiting) + 1 // a new card is always last in line
	if !isYourTurn(position, freePlaces, v.CardType) {
		if err := store.InsertWaitingSession(tx, v.CardID, pkg); err != nil {
			return ZoneEntry{}, err
		}
		return ZoneEntry{Status: "waiting", Position: position}, nil
	}
	return startSession(tx, v, 0, pkg, price)
}

// enterFromWaitingList is for a card that is already waiting. It enters only
// when it is its turn, with the package it chose when it started waiting.
func enterFromWaitingList(tx *sql.Tx, v zoneVisit, session store.Session) (ZoneEntry, error) {
	waiting, freePlaces, err := zoneQueue(tx, v.Settings)
	if err != nil {
		return ZoneEntry{}, err
	}
	position := positionIn(waiting, session.ID)
	if !isYourTurn(position, freePlaces, v.CardType) {
		return ZoneEntry{Position: position}, ErrNotYourTurn
	}

	// Check again: time has passed since the card started waiting.
	price, err := checkPackageAllowed(v.Now, v.Settings, v.CardType, v.Balance, session.Package)
	if err != nil {
		return ZoneEntry{Balance: v.Balance}, err
	}
	return startSession(tx, v, session.ID, session.Package, price)
}

// startSession makes the session active, puts the children inside and charges the package.
// waitingSessionID is 0 for a new session, or the id of the waiting session to activate.
func startSession(tx *sql.Tx, v zoneVisit, waitingSessionID int64, pkg string, price int64) (ZoneEntry, error) {
	startedAt := v.Now.UTC().Format(sqliteTimeFormat)
	endsAt := v.Now.Add(time.Duration(packageHours(pkg)) * time.Hour).UTC().Format(sqliteTimeFormat)

	sessionID := waitingSessionID
	if waitingSessionID == 0 {
		id, err := store.InsertActiveSession(tx, v.CardID, pkg, startedAt, endsAt)
		if err != nil {
			return ZoneEntry{}, err
		}
		sessionID = id
	} else {
		if err := store.ActivateSession(tx, sessionID, startedAt, endsAt); err != nil {
			return ZoneEntry{}, err
		}
	}

	if err := addKidsAndCharge(tx, v, sessionID, price); err != nil {
		return ZoneEntry{}, err
	}
	return ZoneEntry{Status: "active", SessionID: sessionID, EndsAt: localClock(endsAt), Balance: v.Balance - price}, nil
}

// addKidsAndCharge puts every child of the card inside the session and adds the ledger row.
func addKidsAndCharge(tx *sql.Tx, v zoneVisit, sessionID, price int64) error {
	childIDs, err := store.ChildIDs(tx, v.CardID)
	if err != nil {
		return err
	}
	for _, childID := range childIDs {
		if err := store.InsertSessionKid(tx, sessionID, childID); err != nil {
			return err
		}
	}
	return store.InsertLedger(tx, v.CardID, -price, 0, "zone", v.DeviceID, v.RequestID)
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

// currentEntry answers a repeated request_id: the card's open session (if any) and its balance.
func currentEntry(tx *sql.Tx, cardID int64) (ZoneEntry, error) {
	session, open, err := store.OpenSession(tx, cardID)
	if err != nil {
		return ZoneEntry{}, err
	}
	balance, err := store.Balance(tx, cardID)
	if err != nil {
		return ZoneEntry{}, err
	}
	status := "finished" // the session was already closed by an exit
	if open {
		status = session.Status
	}
	return ZoneEntry{Status: status, SessionID: session.ID, EndsAt: localClock(session.EndsAt), Balance: balance}, nil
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

// LocalDateTime shows a time as "10/12/2026 21:36" in Casablanca time.
// Pages show the server's times as they are: a browser may have older time zone data.
func LocalDateTime(t time.Time) string {
	return t.In(casablanca).Format("02/01/2006 15:04")
}

// localDateTime turns a UTC "YYYY-MM-DD HH:MM:SS" into "10/12/2026 21:36" Casablanca time ("" if bad).
func localDateTime(utc string) string {
	t, err := time.ParseInLocation(sqliteTimeFormat, utc, time.UTC)
	if err != nil {
		return ""
	}
	return LocalDateTime(t)
}

// localClock turns a UTC "YYYY-MM-DD HH:MM:SS" into "HH:MM" Casablanca time ("" stays "").
func localClock(utc string) string {
	t, err := time.ParseInLocation(sqliteTimeFormat, utc, time.UTC)
	if err != nil {
		return ""
	}
	return t.In(casablanca).Format("15:04")
}
