// Package store holds the SQL. Every function runs inside the caller's transaction.
package store

import (
	"database/sql"
	"errors"
)

// CardByUID returns the card's id and status. found is false if no card has this uid.
func CardByUID(tx *sql.Tx, uid string) (id int64, status string, found bool, err error) {
	err = tx.QueryRow(`SELECT id, status FROM cards WHERE uid = ?`, uid).Scan(&id, &status)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, "", false, nil
	}
	return id, status, err == nil, err
}

// Balance is the sum of all the card's ledger points.
func Balance(tx *sql.Tx, cardID int64) (int64, error) {
	var b int64
	err := tx.QueryRow(`SELECT COALESCE(SUM(points), 0) FROM ledger WHERE card_id = ?`, cardID).Scan(&b)
	return b, err
}

// CardByRequestID returns the card of the ledger row with this request_id, if there is one.
func CardByRequestID(tx *sql.Tx, requestID string) (cardID int64, found bool, err error) {
	err = tx.QueryRow(`SELECT card_id FROM ledger WHERE request_id = ?`, requestID).Scan(&cardID)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, false, nil
	}
	return cardID, err == nil, err
}

// InsertLedger adds one row made by a device (money_mad = 0).
func InsertLedger(tx *sql.Tx, cardID, points int64, typ string, deviceID int64, requestID string) error {
	_, err := tx.Exec(
		`INSERT INTO ledger (card_id, points, money_mad, type, device_id, request_id) VALUES (?, ?, 0, ?, ?, ?)`,
		cardID, points, typ, deviceID, requestID,
	)
	return err
}
