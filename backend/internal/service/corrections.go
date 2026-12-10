package service

import (
	"context"
	"database/sql"
	"errors"

	"panda-land/internal/store"
)

var ErrNegativeBalance = errors.New("negative_balance")

// Correction is what the admin sends to fix a card's points or money.
type Correction struct {
	Number    int64
	Points    int64
	MoneyMAD  int64 // negative = money given back to the customer
	RequestID string
}

// AddCorrection adds a "correction" row to the card's ledger, made by the admin.
// A blocked card can be corrected. The balance can not go below 0.
// It returns the new balance (with ErrNegativeBalance: the current balance).
func AddCorrection(ctx context.Context, conn *sql.DB, userID int64, c Correction) (int64, error) {
	if c.Number <= 0 || c.RequestID == "" || (c.Points == 0 && c.MoneyMAD == 0) {
		return 0, ErrBadRequest
	}

	tx, err := conn.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()

	_, used, err := store.CardByRequestID(tx, c.RequestID)
	if err != nil {
		return 0, err
	}
	if used {
		return 0, ErrRequestIDAlreadyUsed
	}

	card, found, err := store.CardByNumber(tx, c.Number)
	if err != nil {
		return 0, err
	}
	if !found {
		return 0, ErrUnknownCard
	}

	balance, err := store.Balance(tx, card.ID)
	if err != nil {
		return 0, err
	}
	if balance+c.Points < 0 {
		return balance, ErrNegativeBalance
	}

	if err := store.InsertLedgerByUser(tx, card.ID, c.Points, c.MoneyMAD, "correction", userID, c.RequestID); err != nil {
		return 0, err
	}
	if err := tx.Commit(); err != nil {
		return 0, err
	}
	return balance + c.Points, nil
}
