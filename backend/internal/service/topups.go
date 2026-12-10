package service

import (
	"context"
	"database/sql"
	"errors"

	"panda-land/internal/store"
)

var ErrAmountTooSmall = errors.New("amount_too_small")

// TopUp adds amountMAD points to a card, plus a bonus on its first top-up.
// It returns the new balance and the bonus that was given.
func TopUp(ctx context.Context, conn *sql.DB, deviceID int64, kind, cardUID string, amountMAD int64, requestID string) (balance, bonus int64, err error) {
	if kind != "cashier" {
		return 0, 0, ErrNotCashier
	}
	if cardUID == "" || requestID == "" {
		return 0, 0, ErrBadRequest
	}

	tx, err := conn.BeginTx(ctx, nil)
	if err != nil {
		return 0, 0, err
	}
	defer tx.Rollback()

	minTopup, err := store.SettingInt(tx, "min_topup")
	if err != nil {
		return 0, 0, err
	}
	if amountMAD < minTopup {
		return 0, 0, ErrAmountTooSmall
	}

	// Same request_id seen before: answer with the balance, add nothing.
	prevCard, seen, err := store.CardByRequestID(tx, requestID)
	if err != nil {
		return 0, 0, err
	}
	if seen {
		balance, err := store.Balance(tx, prevCard)
		return balance, 0, err
	}

	cardID, err := findActiveCard(tx, cardUID)
	if err != nil {
		return 0, 0, err
	}

	bonus, err = saveTopUp(tx, cardID, amountMAD, deviceID, requestID)
	if err != nil {
		return 0, 0, err
	}
	balance, err = store.Balance(tx, cardID)
	if err != nil {
		return 0, 0, err
	}
	if err := tx.Commit(); err != nil {
		return 0, 0, err
	}
	return balance, bonus, nil
}

// findActiveCard returns the card id, or ErrUnknownCard / ErrCardBlocked.
func findActiveCard(tx *sql.Tx, cardUID string) (int64, error) {
	cardID, status, found, err := store.CardByUID(tx, cardUID)
	if err != nil {
		return 0, err
	}
	if !found {
		return 0, ErrUnknownCard
	}
	if status == "blocked" {
		return 0, ErrCardBlocked
	}
	return cardID, nil
}

// saveTopUp inserts the topup row, and the bonus row if this is the first top-up.
// It returns the bonus points given (0 if none).
func saveTopUp(tx *sql.Tx, cardID, amountMAD, deviceID int64, requestID string) (int64, error) {
	// Check before inserting, or the new row would count as a previous top-up.
	hadTopup, err := store.HasTopup(tx, cardID)
	if err != nil {
		return 0, err
	}
	if err := store.InsertLedger(tx, cardID, amountMAD, amountMAD, "topup", deviceID, requestID); err != nil {
		return 0, err
	}
	if hadTopup {
		return 0, nil
	}

	bonus, err := firstTopUpBonus(tx, amountMAD)
	if err != nil || bonus == 0 {
		return 0, err
	}
	if err := store.InsertLedger(tx, cardID, bonus, 0, "bonus", deviceID, requestID+"-bonus"); err != nil {
		return 0, err
	}
	return bonus, nil
}

// firstTopUpBonus reads the bonus settings and computes the bonus for this amount.
func firstTopUpBonus(tx *sql.Tx, amountMAD int64) (int64, error) {
	min1, err := store.SettingInt(tx, "bonus_min_1")
	if err != nil {
		return 0, err
	}
	pct1, err := store.SettingInt(tx, "bonus_pct_1")
	if err != nil {
		return 0, err
	}
	min2, err := store.SettingInt(tx, "bonus_min_2")
	if err != nil {
		return 0, err
	}
	pct2, err := store.SettingInt(tx, "bonus_pct_2")
	if err != nil {
		return 0, err
	}
	return bonusPoints(amountMAD, min1, pct1, min2, pct2), nil
}

// bonusPoints is the bonus rule: the bigger level wins, fractions are dropped.
func bonusPoints(amount, min1, pct1, min2, pct2 int64) int64 {
	if amount >= min2 {
		return amount * pct2 / 100
	}
	if amount >= min1 {
		return amount * pct1 / 100
	}
	return 0
}
