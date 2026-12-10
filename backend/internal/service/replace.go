package service

import (
	"context"
	"database/sql"
	"errors"

	"panda-land/internal/store"
)

var ErrSessionOpen = errors.New("session_open")

// Replacement is what the cashier sends to replace a lost card.
type Replacement struct {
	OldNumber  int64
	NewCardUID string
	NewNumber  int64
	RequestID  string
}

// ReplaceCard blocks the old card, creates the new one with the same parent and children,
// and moves the points. It returns the new card's balance.
func ReplaceCard(ctx context.Context, conn *sql.DB, deviceID int64, kind string, r Replacement) (int64, error) {
	if kind != "cashier" {
		return 0, ErrNotCashier
	}
	if r.NewCardUID == "" || r.RequestID == "" || r.OldNumber <= 0 || r.NewNumber <= 0 {
		return 0, ErrBadRequest
	}

	tx, err := conn.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()

	oldCard, err := checkReplacement(tx, r)
	if err != nil {
		return 0, err
	}
	balance, err := saveReplacement(tx, deviceID, oldCard, r)
	if err != nil {
		return 0, err
	}
	if err := tx.Commit(); err != nil {
		return 0, err
	}
	return balance, nil
}

// checkReplacement applies rules 3 to 7 and returns the old card.
func checkReplacement(tx *sql.Tx, r Replacement) (store.Card, error) {
	_, used, err := store.CardByRequestID(tx, r.RequestID)
	if err != nil {
		return store.Card{}, err
	}
	if used {
		return store.Card{}, ErrRequestIDAlreadyUsed
	}

	// The old card may already be blocked: that is allowed.
	oldCard, found, err := store.CardByNumber(tx, r.OldNumber)
	if err != nil {
		return store.Card{}, err
	}
	if !found {
		return store.Card{}, ErrUnknownCard
	}

	_, open, err := store.OpenSession(tx, oldCard.ID)
	if err != nil {
		return store.Card{}, err
	}
	if open {
		return store.Card{}, ErrSessionOpen
	}

	_, _, uidUsed, err := store.CardByUID(tx, r.NewCardUID)
	if err != nil {
		return store.Card{}, err
	}
	if uidUsed {
		return store.Card{}, ErrCardAlreadyExists
	}

	_, numberUsed, err := store.CardByNumber(tx, r.NewNumber)
	if err != nil {
		return store.Card{}, err
	}
	if numberUsed {
		return store.Card{}, ErrNumberAlreadyUsed
	}
	return oldCard, nil
}

// saveReplacement applies rules 8 to 11 and returns the new card's balance.
func saveReplacement(tx *sql.Tx, deviceID int64, oldCard store.Card, r Replacement) (int64, error) {
	balance, err := store.Balance(tx, oldCard.ID)
	if err != nil {
		return 0, err
	}
	if err := store.BlockCard(tx, oldCard.ID); err != nil {
		return 0, err
	}
	newCardID, err := copyCard(tx, oldCard, r.NewCardUID, r.NewNumber)
	if err != nil {
		return 0, err
	}
	if err := movePoints(tx, deviceID, oldCard.ID, newCardID, balance, r.RequestID); err != nil {
		return 0, err
	}

	price, err := store.SettingInt(tx, "card_price")
	if err != nil {
		return 0, err
	}
	// The new card costs money, but gives 0 points.
	if err := store.InsertLedger(tx, newCardID, 0, price, "card_sale", deviceID, r.RequestID+"-sale"); err != nil {
		return 0, err
	}
	return balance, nil
}

// copyCard creates the new card with the old card's type, parent and children.
func copyCard(tx *sql.Tx, oldCard store.Card, newUID string, newNumber int64) (int64, error) {
	phone := ""
	if oldCard.ParentPhone != nil {
		phone = *oldCard.ParentPhone
	}
	newCardID, err := store.InsertCard(tx, newUID, newNumber, oldCard.Type, oldCard.ParentName, phone)
	if err != nil {
		return 0, err
	}

	children, err := store.ChildNamesTx(tx, oldCard.ID)
	if err != nil {
		return 0, err
	}
	for _, name := range children {
		if err := store.InsertChild(tx, newCardID, name); err != nil {
			return 0, err
		}
	}
	return newCardID, nil
}

// movePoints takes the balance off the old card and puts it on the new card.
// Nothing is written when the balance is 0 (or less).
func movePoints(tx *sql.Tx, deviceID, oldCardID, newCardID, balance int64, requestID string) error {
	if balance <= 0 {
		return nil
	}
	if err := store.InsertLedger(tx, oldCardID, -balance, 0, "transfer", deviceID, requestID); err != nil {
		return err
	}
	return store.InsertLedger(tx, newCardID, balance, 0, "transfer", deviceID, requestID+"-in")
}
