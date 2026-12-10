package service

import (
	"database/sql"
	"errors"
	"strconv"

	"panda-land/internal/store"
)

var ErrNotYourTurn = errors.New("not_your_turn")

// isYourTurn is the waiting list rule (strict order): a card can enter only
// if it is first in line AND there are enough free places for all its children.
// It uses no database, so it is easy to test.
func isYourTurn(position int, freePlaces, placesNeeded int64) bool {
	return position == 1 && freePlaces >= placesNeeded
}

// zoneQueue returns the waiting list (session ids, first one first)
// and the number of free places in the zone now.
func zoneQueue(tx *sql.Tx, settings map[string]string) ([]int64, int64, error) {
	waiting, err := store.WaitingSessionIDs(tx)
	if err != nil {
		return nil, 0, err
	}
	capacity, err := strconv.ParseInt(settings["zone_capacity"], 10, 64)
	if err != nil {
		return nil, 0, err
	}
	inside, err := store.ChildrenInZone(tx)
	if err != nil {
		return nil, 0, err
	}
	return waiting, capacity - inside, nil
}

// positionIn returns the place of a session in the waiting list (1 = first), or 0.
func positionIn(waiting []int64, sessionID int64) int {
	for i, id := range waiting {
		if id == sessionID {
			return i + 1
		}
	}
	return 0
}
