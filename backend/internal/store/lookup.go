package store

import "database/sql"

// Card is one card as the cashier sees it.
// Children and LastTransactions are filled by separate queries.
type Card struct {
	ID               int64
	Number           int64
	UID              string
	Type             int64
	Status           string
	ParentName       string
	ParentPhone      *string // nil when no phone was given
	Balance          int64
	FirstTopupDone   bool
	Children         []string
	LastTransactions []Transaction
}

// Transaction is one ledger row, with the name of the device or staff member that made it.
type Transaction struct {
	Points     int64
	MoneyMAD   int64
	Type       string
	DeviceName string // empty when the row was made by a staff member
	StaffName  string // empty when the row was made by a device
	CreatedAt  string // UTC, "YYYY-MM-DD HH:MM:SS"
	LocalTime  string // "DD/MM/YYYY HH:MM" in Casablanca time, filled by the service
}

// cardSelect reads a card with its balance and whether it ever had a top-up.
const cardSelect = `
	SELECT c.id, c.number, c.uid, c.type, c.status, c.parent_name, c.parent_phone,
	       (SELECT COALESCE(SUM(points), 0) FROM ledger WHERE card_id = c.id),
	       EXISTS (SELECT 1 FROM ledger WHERE card_id = c.id AND type = 'topup')
	FROM cards c`

// FindCardsByUID returns the card with this uid (0 or 1 card), blocked included.
func FindCardsByUID(conn *sql.DB, uid string) ([]Card, error) {
	return queryCards(conn, cardSelect+` WHERE c.uid = ?`, uid)
}

// FindCardsByPhone returns every card with this parent phone, blocked included.
func FindCardsByPhone(conn *sql.DB, phone string) ([]Card, error) {
	return queryCards(conn, cardSelect+` WHERE c.parent_phone = ? ORDER BY c.id`, phone)
}

// queryCards runs a card query and reads every row into a Card.
func queryCards(conn *sql.DB, query string, arg string) ([]Card, error) {
	rows, err := conn.Query(query, arg)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var cards []Card
	for rows.Next() {
		var c Card
		err := rows.Scan(&c.ID, &c.Number, &c.UID, &c.Type, &c.Status, &c.ParentName, &c.ParentPhone,
			&c.Balance, &c.FirstTopupDone)
		if err != nil {
			return nil, err
		}
		cards = append(cards, c)
	}
	return cards, rows.Err()
}

// ChildNames returns the names of the card's children.
func ChildNames(conn *sql.DB, cardID int64) ([]string, error) {
	rows, err := conn.Query(`SELECT name FROM children WHERE card_id = ? ORDER BY id`, cardID)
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

// LastTransactions returns the card's newest ledger rows, newest first.
func LastTransactions(conn *sql.DB, cardID int64, limit int) ([]Transaction, error) {
	rows, err := conn.Query(`
		SELECT l.points, l.money_mad, l.type, COALESCE(d.name, ''), COALESCE(u.username, ''), l.created_at
		FROM ledger l
		LEFT JOIN devices d ON d.id = l.device_id
		LEFT JOIN users u   ON u.id = l.user_id
		WHERE l.card_id = ?
		ORDER BY l.id DESC
		LIMIT ?`, cardID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := []Transaction{}
	for rows.Next() {
		var t Transaction
		if err := rows.Scan(&t.Points, &t.MoneyMAD, &t.Type, &t.DeviceName, &t.StaffName, &t.CreatedAt); err != nil {
			return nil, err
		}
		list = append(list, t)
	}
	return list, rows.Err()
}
