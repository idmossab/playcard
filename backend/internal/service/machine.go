// Package service holds the business rules. It knows nothing about HTTP.
package service

import (
	"context"
	"database/sql"
	"errors"

	"panda-land/internal/store"
)

var (
	ErrNotMachine      = errors.New("not_a_machine")
	ErrBadRequest      = errors.New("bad_request")
	ErrUnknownCard     = errors.New("unknown_card")
	ErrCardBlocked     = errors.New("card_blocked")
	ErrNotEnoughPoints = errors.New("not_enough_points")
	ErrNoPrice         = errors.New("machine has no price")
)

// MachineTap charges one game on a card and returns the new balance.
// With ErrNotEnoughPoints the returned balance is the current one.
func MachineTap(ctx context.Context, conn *sql.DB, deviceID int64, kind string, price *int64, cardUID, requestID string) (int64, error) {
	if kind != "machine" {
		return 0, ErrNotMachine
	}
	if cardUID == "" || requestID == "" {
		return 0, ErrBadRequest
	}
	if price == nil {
		return 0, ErrNoPrice
	}

	tx, err := conn.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()

	// Same request_id seen before: answer with the balance, charge nothing.
	if prevCard, found, err := store.CardByRequestID(tx, requestID); err != nil || found {
		if err != nil {
			return 0, err
		}
		return store.Balance(tx, prevCard)
	}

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

	balance, err := store.Balance(tx, cardID)
	if err != nil {
		return 0, err
	}
	if balance < *price {
		return balance, ErrNotEnoughPoints
	}

	if err := store.InsertLedger(tx, cardID, -*price, 0, "machine", deviceID, requestID); err != nil {
		return 0, err
	}
	if err := tx.Commit(); err != nil {
		return 0, err
	}
	return balance - *price, nil
}
