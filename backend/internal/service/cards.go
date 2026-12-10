package service

import (
	"context"
	"database/sql"
	"errors"
	"strings"

	"panda-land/internal/store"
)

var (
	ErrBadType                = errors.New("bad_type")
	ErrChildrenDoNotMatchType = errors.New("children_do_not_match_type")
	ErrCardAlreadyExists      = errors.New("card_already_exists")
	ErrRequestIDAlreadyUsed   = errors.New("request_id_already_used")
	ErrNumberAlreadyUsed      = errors.New("number_already_used")
	ErrEmptyChildName         = errors.New("empty_child_name")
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

// SoldCard is the answer of a sale: the card and the money the cashier collects.
type SoldCard struct {
	ID     int64
	Number int64
	Price  int64 // MAD
}

// SellCard checks the rules, then creates the card, its children and the
// card_sale ledger row in one transaction.
// If the same sale was already done (same request_id, same uid), it returns that sale again:
// the cashier retried because the first answer was lost.
func SellCard(ctx context.Context, conn *sql.DB, userID int64, c NewCard) (SoldCard, error) {
	c = cleanNewCard(c)
	if err := checkNewCard(c); err != nil {
		return SoldCard{}, err
	}

	tx, err := conn.BeginTx(ctx, nil)
	if err != nil {
		return SoldCard{}, err
	}
	defer tx.Rollback()

	use, used, err := store.RequestUseByID(tx, c.RequestID)
	if err != nil {
		return SoldCard{}, err
	}
	if used && isSameSale(use, c.UID) {
		return SoldCard{ID: use.CardID, Number: use.CardNumber, Price: use.MoneyMAD}, nil
	}
	if used {
		return SoldCard{}, ErrRequestIDAlreadyUsed
	}

	_, _, exists, err := store.CardByUID(tx, c.UID)
	if err != nil {
		return SoldCard{}, err
	}
	if exists {
		return SoldCard{}, ErrCardAlreadyExists
	}

	_, numberUsed, err := store.CardByNumber(tx, c.Number)
	if err != nil {
		return SoldCard{}, err
	}
	if numberUsed {
		return SoldCard{}, ErrNumberAlreadyUsed
	}

	cardID, price, err := saveNewCard(tx, userID, c)
	if err != nil {
		return SoldCard{}, err
	}
	if err := tx.Commit(); err != nil {
		return SoldCard{}, err
	}
	return SoldCard{ID: cardID, Number: c.Number, Price: price}, nil
}

// isSameSale says if a used request_id belongs to the sale of this same card (a retry).
func isSameSale(use store.RequestUse, uid string) bool {
	return use.Type == "card_sale" && use.CardUID == uid
}

// checkNewCard applies the rules that need no database.
func checkNewCard(c NewCard) error {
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
	for _, name := range c.Children {
		if name == "" {
			return ErrEmptyChildName
		}
	}
	return nil
}

// cleanNewCard trims the names and removes the spaces from the phone.
func cleanNewCard(c NewCard) NewCard {
	c.ParentName = cleanName(c.ParentName)
	c.ParentPhone = cleanPhone(c.ParentPhone)
	children := []string{}
	for _, name := range c.Children {
		children = append(children, cleanName(name))
	}
	c.Children = children
	return c
}

// cleanName removes spaces at the start and end: "  Ali  " -> "Ali".
func cleanName(s string) string {
	return strings.TrimSpace(s)
}

// cleanPhone removes every space: "06 11 11 11 11" -> "0611111111".
func cleanPhone(s string) string {
	return strings.ReplaceAll(s, " ", "")
}

// saveNewCard inserts the card, its children and the sale row. It runs inside tx.
// It returns the new card id and the card price.
func saveNewCard(tx *sql.Tx, userID int64, c NewCard) (int64, int64, error) {
	cardID, err := store.InsertCard(tx, c.UID, c.Number, c.Type, c.ParentName, c.ParentPhone)
	if err != nil {
		return 0, 0, err
	}
	for _, name := range c.Children {
		if err := store.InsertChild(tx, cardID, name); err != nil {
			return 0, 0, err
		}
	}
	price, err := store.SettingInt(tx, "card_price")
	if err != nil {
		return 0, 0, err
	}
	// The card costs money, but gives 0 points.
	if err := store.InsertLedgerByUser(tx, cardID, 0, price, "card_sale", userID, c.RequestID); err != nil {
		return 0, 0, err
	}
	return cardID, price, nil
}
