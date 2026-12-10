package service

import (
	"context"
	"database/sql"
	"time"

	"panda-land/internal/store"
)

// Extension is the answer to an extension.
type Extension struct {
	EndsAt  string // "HH:MM" in Casablanca time
	Price   int64
	Balance int64
}

// ExtendSession adds one hour to the card's active zone session and charges it.
// With ErrNotEnoughPoints, the returned Balance is the current balance.
func ExtendSession(ctx context.Context, conn *sql.DB, deviceID int64, kind, cardUID, requestID string, now time.Time) (Extension, error) {
	if kind != "cashier" {
		return Extension{}, ErrNotCashier
	}
	if cardUID == "" || requestID == "" {
		return Extension{}, ErrBadRequest
	}

	tx, err := conn.BeginTx(ctx, nil)
	if err != nil {
		return Extension{}, err
	}
	defer tx.Rollback()

	ext, err := extendSession(tx, deviceID, cardUID, requestID, now)
	if err != nil {
		return ext, err
	}
	if err := tx.Commit(); err != nil {
		return Extension{}, err
	}
	return ext, nil
}

// extendSession applies rules 3 to 12 inside tx.
func extendSession(tx *sql.Tx, deviceID int64, cardUID, requestID string, now time.Time) (Extension, error) {
	settings, err := store.AllSettingsTx(tx)
	if err != nil {
		return Extension{}, err
	}

	// Same request_id seen before: answer with the current end time, charge nothing.
	prevCard, seen, err := store.CardByRequestID(tx, requestID)
	if err != nil {
		return Extension{}, err
	}
	if seen {
		return currentExtension(tx, settings, prevCard)
	}

	cardID, err := findActiveCard(tx, cardUID)
	if err != nil {
		return Extension{}, err
	}
	session, err := findActiveZoneSession(tx, cardID)
	if err != nil {
		return Extension{}, err
	}

	newEnd, err := newEndIfOpen(now, settings, session.EndsAt)
	if err != nil {
		return Extension{}, err
	}

	price, balance, err := extensionPrice(tx, settings, cardID)
	if err != nil {
		return Extension{}, err
	}
	if balance < price {
		return Extension{Balance: balance}, ErrNotEnoughPoints
	}

	newEndText := newEnd.UTC().Format(sqliteTimeFormat)
	if err := store.SetSessionEndsAt(tx, session.ID, newEndText); err != nil {
		return Extension{}, err
	}
	if err := store.InsertLedger(tx, cardID, -price, 0, "extension", deviceID, requestID); err != nil {
		return Extension{}, err
	}
	return Extension{EndsAt: localClock(newEndText), Price: price, Balance: balance - price}, nil
}

// findActiveZoneSession returns the card's "active" session. A "waiting" one does not count.
func findActiveZoneSession(tx *sql.Tx, cardID int64) (store.Session, error) {
	session, open, err := store.OpenSession(tx, cardID)
	if err != nil {
		return store.Session{}, err
	}
	if !open || session.Status != "active" {
		return store.Session{}, ErrNoOpenSession
	}
	return session, nil
}

// newEndIfOpen checks the hall is open, then computes the session's new end time.
// endsAt is the stored UTC text.
func newEndIfOpen(now time.Time, settings map[string]string, endsAt string) (time.Time, error) {
	closing, err := closingTimeIfOpen(now, settings)
	if err != nil {
		return time.Time{}, err // hall_closed
	}
	end, err := time.ParseInLocation(sqliteTimeFormat, endsAt, time.UTC)
	if err != nil {
		return time.Time{}, err
	}
	return extendedEnd(end, closing)
}

// extendedEnd is the extension rule: the new end is the OLD end + 1 hour
// (not now + 1 hour), and it must not be after closing time.
// It uses no database, so it is easy to test.
func extendedEnd(endsAt, closing time.Time) (time.Time, error) {
	newEnd := endsAt.Add(time.Hour)
	if newEnd.After(closing) {
		return time.Time{}, ErrAfterClosing
	}
	return newEnd, nil
}

// extensionPrice returns the price of the 1h package for the card's type, and the balance.
func extensionPrice(tx *sql.Tx, settings map[string]string, cardID int64) (price, balance int64, err error) {
	cardType, err := store.CardTypeByID(tx, cardID)
	if err != nil {
		return 0, 0, err
	}
	price, err = zonePrice(settings, cardType, 1)
	if err != nil {
		return 0, 0, err
	}
	balance, err = store.Balance(tx, cardID)
	return price, balance, err
}

// currentExtension answers a repeated request_id: the session's end time (if still open) and the balance.
func currentExtension(tx *sql.Tx, settings map[string]string, cardID int64) (Extension, error) {
	session, _, err := store.OpenSession(tx, cardID)
	if err != nil {
		return Extension{}, err
	}
	price, balance, err := extensionPrice(tx, settings, cardID)
	if err != nil {
		return Extension{}, err
	}
	return Extension{EndsAt: localClock(session.EndsAt), Price: price, Balance: balance}, nil
}
