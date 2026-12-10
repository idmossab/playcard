package service

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"panda-land/internal/store"
)

var (
	ErrBadAction         = errors.New("bad_action")
	ErrNoOpenSession     = errors.New("no_open_session")
	ErrChildNotInSession = errors.New("child_not_in_session")
	ErrTimeOver          = errors.New("time_over")
	ErrBadState          = errors.New("bad_state")
)

// ZoneExitResult is the answer to a zone exit.
// With ErrBadState, BadChild and BadState say which child failed and its state.
type ZoneExitResult struct {
	SessionStatus string // "active" or "finished"
	Kids          []store.SessionKid
	BadChild      string
	BadState      string
}

// ZoneExit changes the state of some children of the card's active session.
// No money moves. If one child fails, nothing is changed.
func ZoneExit(ctx context.Context, conn *sql.DB, kind, cardUID string, names []string, action string, now time.Time) (ZoneExitResult, error) {
	if kind != "zone_door" {
		return ZoneExitResult{}, ErrNotZoneDoor
	}
	if cardUID == "" || len(names) == 0 {
		return ZoneExitResult{}, ErrBadRequest
	}
	if action != "temp" && action != "back" && action != "final" {
		return ZoneExitResult{}, ErrBadAction
	}

	tx, err := conn.BeginTx(ctx, nil)
	if err != nil {
		return ZoneExitResult{}, err
	}
	defer tx.Rollback()

	result, err := exitZone(tx, cardUID, names, action, now)
	if err != nil {
		return result, err
	}
	if err := tx.Commit(); err != nil {
		return ZoneExitResult{}, err
	}
	return result, nil
}

// exitZone applies rules 4 to 8 inside tx.
func exitZone(tx *sql.Tx, cardUID string, names []string, action string, now time.Time) (ZoneExitResult, error) {
	session, err := findOpenSession(tx, cardUID)
	if err != nil {
		return ZoneExitResult{}, err
	}
	if session.Status == "waiting" {
		return leaveWaitingList(tx, session.ID, action)
	}

	sessionID := session.ID
	endsAt, err := time.ParseInLocation(sqliteTimeFormat, session.EndsAt, time.UTC)
	if err != nil {
		return ZoneExitResult{}, err
	}
	kids, err := store.SessionKids(tx, sessionID)
	if err != nil {
		return ZoneExitResult{}, err
	}

	// Rule 6 first: every name must be a child of this session.
	for _, name := range names {
		if findKid(kids, cleanName(name)) == -1 {
			return ZoneExitResult{}, ErrChildNotInSession
		}
	}

	for _, name := range names {
		i := findKid(kids, cleanName(name))
		newState, err := nextState(action, kids[i].State, now, endsAt)
		if err != nil {
			return ZoneExitResult{BadChild: kids[i].Name, BadState: kids[i].State}, err
		}
		if err := store.SetKidState(tx, sessionID, kids[i].ChildID, newState); err != nil {
			return ZoneExitResult{}, err
		}
		kids[i].State = newState
	}

	status := "active"
	if allOut(kids) {
		if err := store.FinishSession(tx, sessionID); err != nil {
			return ZoneExitResult{}, err
		}
		status = "finished"
	}
	return ZoneExitResult{SessionStatus: status, Kids: kids}, nil
}

// findOpenSession returns the card's "active" or "waiting" session.
// A blocked card can still exit, so the status of the card is not checked.
func findOpenSession(tx *sql.Tx, cardUID string) (store.Session, error) {
	cardID, _, found, err := store.CardByUID(tx, cardUID)
	if err != nil {
		return store.Session{}, err
	}
	if !found {
		return store.Session{}, ErrUnknownCard
	}

	session, open, err := store.OpenSession(tx, cardID)
	if err != nil {
		return store.Session{}, err
	}
	if !open {
		return store.Session{}, ErrNoOpenSession
	}
	return session, nil
}

// leaveWaitingList cancels a waiting session with "final". The children
// never went in, so any other action means there is no open session.
func leaveWaitingList(tx *sql.Tx, sessionID int64, action string) (ZoneExitResult, error) {
	if action != "final" {
		return ZoneExitResult{}, ErrNoOpenSession
	}
	if err := store.FinishSession(tx, sessionID); err != nil {
		return ZoneExitResult{}, err
	}
	return ZoneExitResult{SessionStatus: "finished", Kids: []store.SessionKid{}}, nil
}

// findKid returns the position of the child with this name in kids, or -1.
func findKid(kids []store.SessionKid, name string) int {
	for i, k := range kids {
		if k.Name == name {
			return i
		}
	}
	return -1
}

// nextState is the state change rule. It returns the child's new state,
// or ErrBadState / ErrTimeOver. It uses no database, so it is easy to test.
func nextState(action, state string, now, endsAt time.Time) (string, error) {
	switch {
	case action == "temp" && state == "inside":
		return "temp_out", nil
	case action == "back" && state == "temp_out":
		if !now.Before(endsAt) {
			return "", ErrTimeOver
		}
		return "inside", nil
	case action == "final" && (state == "inside" || state == "temp_out"):
		return "out", nil
	}
	return "", ErrBadState
}

// allOut tells if every child of the session is "out".
func allOut(kids []store.SessionKid) bool {
	for _, k := range kids {
		if k.State != "out" {
			return false
		}
	}
	return true
}
