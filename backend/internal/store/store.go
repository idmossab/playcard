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

// InsertLedger adds one row made by a device.
func InsertLedger(tx *sql.Tx, cardID, points, moneyMAD int64, typ string, deviceID int64, requestID string) error {
	_, err := tx.Exec(
		`INSERT INTO ledger (card_id, points, money_mad, type, device_id, request_id) VALUES (?, ?, ?, ?, ?, ?)`,
		cardID, points, moneyMAD, typ, deviceID, requestID,
	)
	return err
}

// HasTopup tells if the card already has at least one "topup" row in the ledger.
func HasTopup(tx *sql.Tx, cardID int64) (bool, error) {
	var n int64
	err := tx.QueryRow(`SELECT COUNT(*) FROM ledger WHERE card_id = ? AND type = 'topup'`, cardID).Scan(&n)
	return n > 0, err
}

// InsertLedgerByUser adds one row made by a staff user (device_id stays NULL).
func InsertLedgerByUser(tx *sql.Tx, cardID, points, moneyMAD int64, typ string, userID int64, requestID string) error {
	_, err := tx.Exec(
		`INSERT INTO ledger (card_id, points, money_mad, type, user_id, request_id) VALUES (?, ?, ?, ?, ?, ?)`,
		cardID, points, moneyMAD, typ, userID, requestID,
	)
	return err
}

// InsertCard adds a new active card and returns its id. An empty phone is stored as NULL.
func InsertCard(tx *sql.Tx, uid string, number, typ int64, parentName, parentPhone string) (int64, error) {
	res, err := tx.Exec(
		`INSERT INTO cards (uid, number, type, parent_name, parent_phone) VALUES (?, ?, ?, ?, NULLIF(?, ''))`,
		uid, number, typ, parentName, parentPhone,
	)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

// InsertChild adds one child to a card.
func InsertChild(tx *sql.Tx, cardID int64, name string) error {
	_, err := tx.Exec(`INSERT INTO children (card_id, name) VALUES (?, ?)`, cardID, name)
	return err
}

// SettingInt reads a number from the settings table (values are stored as text).
func SettingInt(tx *sql.Tx, key string) (int64, error) {
	var v int64
	err := tx.QueryRow(`SELECT CAST(value AS INTEGER) FROM settings WHERE key = ?`, key).Scan(&v)
	return v, err
}

// PointsByRequestID returns the points of the ledger row with this request_id, or 0 if there is none.
func PointsByRequestID(tx *sql.Tx, requestID string) (int64, error) {
	var points int64
	err := tx.QueryRow(`SELECT points FROM ledger WHERE request_id = ?`, requestID).Scan(&points)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, nil
	}
	return points, err
}
