package service

import (
	"context"
	"database/sql"
	"errors"

	"panda-land/internal/store"
)

var (
	ErrNotCashier             = errors.New("not_a_cashier")
	ErrBadType                = errors.New("bad_type")
	ErrChildrenDoNotMatchType = errors.New("children_do_not_match_type")
	ErrCardAlreadyExists      = errors.New("card_already_exists")
)

// NewCard is what the cashier sends to sell a card.
type NewCard struct {
	UID         string
	Number      int64
	Type        int64
	ParentName  string
	ParentPhone string
	Children    []string
	RequestID   string
}

// SellCard checks the rules, then creates the card, its children and the
// card_sale ledger row in one transaction. It returns the new card id.
func SellCard(ctx context.Context, conn *sql.DB, deviceID int64, kind string, c NewCard) (int64, error) {
	if err := checkNewCard(kind, c); err != nil {
		return 0, err
	}

	tx, err := conn.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()

	_, _, exists, err := store.CardByUID(tx, c.UID)
	if err != nil {
		return 0, err
	}
	if exists {
		return 0, ErrCardAlreadyExists
	}

	cardID, err := saveNewCard(tx, deviceID, c)
	if err != nil {
		return 0, err
	}
	if err := tx.Commit(); err != nil {
		return 0, err
	}
	return cardID, nil
}

// checkNewCard applies rules 1 to 4, which need no database.
func checkNewCard(kind string, c NewCard) error {
	if kind != "cashier" {
		return ErrNotCashier
	}
	if c.UID == "" || c.ParentName == "" || c.RequestID == "" {
		return ErrBadRequest
	}
	if c.Type != 1 && c.Type != 2 {
		return ErrBadType
	}
	// Type 1 = 1 child, type 2 = 2 children.
	if int64(len(c.Children)) != c.Type {
		return ErrChildrenDoNotMatchType
	}
	return nil
}

// saveNewCard inserts the card, its children and the sale row. It runs inside tx.
func saveNewCard(tx *sql.Tx, deviceID int64, c NewCard) (int64, error) {
	cardID, err := store.InsertCard(tx, c.UID, c.Number, c.Type, c.ParentName, c.ParentPhone)
	if err != nil {
		return 0, err
	}
	for _, name := range c.Children {
		if err := store.InsertChild(tx, cardID, name); err != nil {
			return 0, err
		}
	}
	price, err := store.SettingInt(tx, "card_price")
	if err != nil {
		return 0, err
	}
	// The card costs money, but gives 0 points.
	if err := store.InsertLedger(tx, cardID, 0, price, "card_sale", deviceID, c.RequestID); err != nil {
		return 0, err
	}
	return cardID, nil
}
