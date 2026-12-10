package service

import (
	"database/sql"
	"errors"
	"sort"
	"strconv"
	"time"

	"panda-land/internal/store"
)

var ErrNotTV = errors.New("not_a_tv")

// TVKid is one line on the TV: a child in the zone.
type TVKid struct {
	CardNumber  int64
	Name        string
	State       string
	EndsAt      string // "HH:MM" Casablanca time
	MinutesLeft int64  // negative when the time is over
	Color       string // "green", "orange", "red", "red_blink" or "out"
	remaining   time.Duration
}

// TVWaiting is one card on the waiting list.
type TVWaiting struct {
	CardNumber int64
	Position   int
	YourTurn   bool
}

// TVScreen is everything the TV shows.
type TVScreen struct {
	Now     string // "HH:MM" Casablanca time
	Kids    []TVKid
	Waiting []TVWaiting
}

// TVScreenNow reads who is in the zone and who is waiting. It only reads.
func TVScreenNow(conn *sql.DB, kind string, now time.Time) (TVScreen, error) {
	if kind != "tv" {
		return TVScreen{}, ErrNotTV
	}

	// The store functions work inside a transaction. We only read: no commit.
	tx, err := conn.Begin()
	if err != nil {
		return TVScreen{}, err
	}
	defer tx.Rollback()

	settings, err := store.AllSettingsTx(tx)
	if err != nil {
		return TVScreen{}, err
	}
	kids, err := tvKids(tx, settings, now)
	if err != nil {
		return TVScreen{}, err
	}
	waiting, err := tvWaiting(tx, settings)
	if err != nil {
		return TVScreen{}, err
	}
	return TVScreen{Now: now.In(casablanca).Format("15:04"), Kids: kids, Waiting: waiting}, nil
}

// tvKids builds one line per child in the zone, the most urgent first.
func tvKids(tx *sql.Tx, settings map[string]string, now time.Time) ([]TVKid, error) {
	warning, err := settingMinutes(settings, "warning_minutes")
	if err != nil {
		return nil, err
	}
	grace, err := settingMinutes(settings, "grace_minutes")
	if err != nil {
		return nil, err
	}
	zoneKids, err := store.ZoneKids(tx)
	if err != nil {
		return nil, err
	}

	kids := []TVKid{}
	for _, k := range zoneKids {
		endsAt, err := time.ParseInLocation(sqliteTimeFormat, k.EndsAt, time.UTC)
		if err != nil {
			return nil, err
		}
		remaining := endsAt.Sub(now)
		kids = append(kids, TVKid{
			CardNumber:  k.CardNumber,
			Name:        k.Name,
			State:       k.State,
			EndsAt:      localClock(k.EndsAt),
			MinutesLeft: int64(remaining / time.Minute),
			Color:       kidColor(k.State, remaining, warning, grace),
			remaining:   remaining,
		})
	}

	// Smallest time left first: the most urgent at the top.
	sort.SliceStable(kids, func(i, j int) bool { return kids[i].remaining < kids[j].remaining })
	return kids, nil
}

// tvWaiting lists the waiting cards in order. Only the first one can have its turn.
func tvWaiting(tx *sql.Tx, settings map[string]string) ([]TVWaiting, error) {
	waitingIDs, freePlaces, err := zoneQueue(tx, settings)
	if err != nil {
		return nil, err
	}
	cards, err := store.WaitingCards(tx)
	if err != nil {
		return nil, err
	}

	list := []TVWaiting{}
	for _, c := range cards {
		position := positionIn(waitingIDs, c.SessionID)
		list = append(list, TVWaiting{
			CardNumber: c.CardNumber,
			Position:   position,
			YourTurn:   isYourTurn(position, freePlaces, c.CardType),
		})
	}
	return list, nil
}

// kidColor is the color rule for one child on the TV.
// It uses no database, so it is easy to test.
func kidColor(state string, remaining, warning, grace time.Duration) string {
	switch {
	case state == "temp_out":
		return "out"
	case remaining > warning:
		return "green"
	case remaining > 0:
		return "orange"
	case remaining > -grace:
		return "red"
	}
	return "red_blink"
}

// settingMinutes reads a number of minutes from the settings, e.g. "5" -> 5 minutes.
func settingMinutes(settings map[string]string, key string) (time.Duration, error) {
	n, err := strconv.ParseInt(settings[key], 10, 64)
	if err != nil {
		return 0, err
	}
	return time.Duration(n) * time.Minute, nil
}
