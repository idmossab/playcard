package store

import (
	"database/sql"
	"errors"
)

// CardByNumber returns the card with this printed number, blocked included.
// Only ID, Number, UID, Type, Status, ParentName and ParentPhone are filled.
func CardByNumber(tx *sql.Tx, number int64) (c Card, found bool, err error) {
	err = tx.QueryRow(
		`SELECT id, number, uid, type, status, parent_name, parent_phone FROM cards WHERE number = ?`, number,
	).Scan(&c.ID, &c.Number, &c.UID, &c.Type, &c.Status, &c.ParentName, &c.ParentPhone)
	if errors.Is(err, sql.ErrNoRows) {
		return Card{}, false, nil
	}
	return c, err == nil, err
}

// ChildNamesTx returns the names of the card's children, inside a transaction.
func ChildNamesTx(tx *sql.Tx, cardID int64) ([]string, error) {
	rows, err := tx.Query(`SELECT name FROM children WHERE card_id = ? ORDER BY id`, cardID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	names := []string{}
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return nil, err
		}
		names = append(names, name)
	}
	return names, rows.Err()
}

// SetCardStatus sets the card's status: "active" or "blocked".
func SetCardStatus(tx *sql.Tx, cardID int64, status string) error {
	_, err := tx.Exec(`UPDATE cards SET status = ? WHERE id = ?`, status, cardID)
	return err
}

// RequestUse is what a request_id was already used for: one ledger row and its card.
type RequestUse struct {
	Type       string // ledger type, e.g. "card_sale"
	MoneyMAD   int64
	CardID     int64
	CardUID    string
	CardNumber int64
}

// RequestUseByID finds the ledger row with this request_id, with its card.
func RequestUseByID(tx *sql.Tx, requestID string) (use RequestUse, found bool, err error) {
	err = tx.QueryRow(
		`SELECT l.type, l.money_mad, c.id, c.uid, c.number
		 FROM ledger l JOIN cards c ON c.id = l.card_id
		 WHERE l.request_id = ?`, requestID,
	).Scan(&use.Type, &use.MoneyMAD, &use.CardID, &use.CardUID, &use.CardNumber)
	if errors.Is(err, sql.ErrNoRows) {
		return RequestUse{}, false, nil
	}
	return use, err == nil, err
}
