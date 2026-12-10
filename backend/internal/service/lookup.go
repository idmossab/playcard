package service

import (
	"database/sql"

	"panda-land/internal/store"
)

// LookupCards finds cards by uid (if given) or else by parent phone,
// and fills in each card's children and last 10 transactions. It only reads.
func LookupCards(conn *sql.DB, cardUID, phone string) ([]store.Card, error) {
	phone = cleanPhone(phone)
	if cardUID == "" && phone == "" {
		return nil, ErrBadRequest
	}

	cards, err := findCards(conn, cardUID, phone)
	if err != nil {
		return nil, err
	}
	if len(cards) == 0 {
		return nil, ErrUnknownCard
	}

	for i := range cards {
		if err := addCardDetails(conn, &cards[i]); err != nil {
			return nil, err
		}
	}
	return cards, nil
}

// findCards searches by uid when it is given, otherwise by phone.
func findCards(conn *sql.DB, cardUID, phone string) ([]store.Card, error) {
	if cardUID != "" {
		return store.FindCardsByUID(conn, cardUID)
	}
	return store.FindCardsByPhone(conn, phone)
}

// addCardDetails fills the card's children and last 10 transactions.
func addCardDetails(conn *sql.DB, card *store.Card) error {
	children, err := store.ChildNames(conn, card.ID)
	if err != nil {
		return err
	}
	transactions, err := store.LastTransactions(conn, card.ID, 10)
	if err != nil {
		return err
	}
	for i := range transactions {
		transactions[i].LocalTime = localDateTime(transactions[i].CreatedAt)
	}
	card.Children = children
	card.LastTransactions = transactions
	return nil
}
