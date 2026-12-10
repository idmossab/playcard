package store

import "database/sql"

// ZoneKid is one child in the zone now, for the TV screen.
type ZoneKid struct {
	CardNumber int64
	Name       string
	State      string // "inside" or "temp_out"
	EndsAt     string // UTC "YYYY-MM-DD HH:MM:SS"
}

// WaitingCard is one card on the waiting list, for the TV screen.
type WaitingCard struct {
	SessionID  int64
	CardNumber int64
	CardType   int64
}

// ZoneKids returns every child "inside" or "temp_out" in an active session.
func ZoneKids(tx *sql.Tx) ([]ZoneKid, error) {
	rows, err := tx.Query(
		`SELECT c.number, ch.name, k.state, s.ends_at
		 FROM session_kids k
		 JOIN sessions s  ON s.id = k.session_id
		 JOIN children ch ON ch.id = k.child_id
		 JOIN cards c     ON c.id = s.card_id
		 WHERE s.status = 'active' AND k.state IN ('inside', 'temp_out')`,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	kids := []ZoneKid{}
	for rows.Next() {
		var k ZoneKid
		if err := rows.Scan(&k.CardNumber, &k.Name, &k.State, &k.EndsAt); err != nil {
			return nil, err
		}
		kids = append(kids, k)
	}
	return kids, rows.Err()
}

// WaitingCards returns the cards on the waiting list, first one first.
func WaitingCards(tx *sql.Tx) ([]WaitingCard, error) {
	rows, err := tx.Query(
		`SELECT s.id, c.number, c.type
		 FROM sessions s
		 JOIN cards c ON c.id = s.card_id
		 WHERE s.status = 'waiting'
		 ORDER BY s.id`,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	cards := []WaitingCard{}
	for rows.Next() {
		var w WaitingCard
		if err := rows.Scan(&w.SessionID, &w.CardNumber, &w.CardType); err != nil {
			return nil, err
		}
		cards = append(cards, w)
	}
	return cards, rows.Err()
}
