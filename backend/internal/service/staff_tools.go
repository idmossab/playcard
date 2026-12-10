package service

import (
	"context"
	"database/sql"

	"panda-land/internal/store"
)

// SetCardStatus blocks ("blocked") or unblocks ("active") the card with this printed number.
// The points stay on the card. Nothing is written to the ledger.
func SetCardStatus(ctx context.Context, conn *sql.DB, number int64, status string) error {
	if number <= 0 {
		return ErrBadRequest
	}

	tx, err := conn.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	card, found, err := store.CardByNumber(tx, number)
	if err != nil {
		return err
	}
	if !found {
		return ErrUnknownCard
	}
	if card.Status == status {
		return nil // already done: nothing to change
	}
	if err := store.SetCardStatus(tx, card.ID, status); err != nil {
		return err
	}
	return tx.Commit()
}

// CloseSession closes the card's "waiting" or "active" zone session by hand:
// every child goes "out" and the session is "finished". No refund, no ledger row.
// It returns the status the session had: "active" or "waiting".
func CloseSession(ctx context.Context, conn *sql.DB, number int64) (string, error) {
	if number <= 0 {
		return "", ErrBadRequest
	}

	tx, err := conn.BeginTx(ctx, nil)
	if err != nil {
		return "", err
	}
	defer tx.Rollback()

	session, err := openSessionByNumber(tx, number)
	if err != nil {
		return "", err
	}
	if err := store.SetAllKidsOut(tx, session.ID); err != nil {
		return "", err
	}
	if err := store.FinishSession(tx, session.ID); err != nil {
		return "", err
	}
	if err := tx.Commit(); err != nil {
		return "", err
	}
	return session.Status, nil
}

// openSessionByNumber returns the open session of the card with this printed number,
// or ErrUnknownCard / ErrNoOpenSession.
func openSessionByNumber(tx *sql.Tx, number int64) (store.Session, error) {
	card, found, err := store.CardByNumber(tx, number)
	if err != nil {
		return store.Session{}, err
	}
	if !found {
		return store.Session{}, ErrUnknownCard
	}
	session, open, err := store.OpenSession(tx, card.ID)
	if err != nil {
		return store.Session{}, err
	}
	if !open {
		return store.Session{}, ErrNoOpenSession
	}
	return session, nil
}
