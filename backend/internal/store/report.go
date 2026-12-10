package store

import "database/sql"

// TypeTotal is the sum of the ledger rows of one type.
type TypeTotal struct {
	Type   string
	Points int64
	Money  int64
	Rows   int64
}

// StaffTotal is the money and number of ledger rows of one staff member.
type StaffTotal struct {
	Username string
	Money    int64
	Rows     int64
}

// TotalsByType sums the ledger rows with from <= created_at < to (UTC text), one line per type.
func TotalsByType(conn *sql.DB, from, to string) ([]TypeTotal, error) {
	rows, err := conn.Query(
		`SELECT type, SUM(points), SUM(money_mad), COUNT(*)
		 FROM ledger
		 WHERE created_at >= ? AND created_at < ?
		 GROUP BY type ORDER BY type`, from, to,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	totals := []TypeTotal{}
	for rows.Next() {
		var t TypeTotal
		if err := rows.Scan(&t.Type, &t.Points, &t.Money, &t.Rows); err != nil {
			return nil, err
		}
		totals = append(totals, t)
	}
	return totals, rows.Err()
}

// TotalsByStaff sums the ledger rows made by staff with from <= created_at < to, one line per user.
func TotalsByStaff(conn *sql.DB, from, to string) ([]StaffTotal, error) {
	rows, err := conn.Query(
		`SELECT u.username, SUM(l.money_mad), COUNT(*)
		 FROM ledger l
		 JOIN users u ON u.id = l.user_id
		 WHERE l.created_at >= ? AND l.created_at < ?
		 GROUP BY u.username ORDER BY u.username`, from, to,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	totals := []StaffTotal{}
	for rows.Next() {
		var t StaffTotal
		if err := rows.Scan(&t.Username, &t.Money, &t.Rows); err != nil {
			return nil, err
		}
		totals = append(totals, t)
	}
	return totals, rows.Err()
}
