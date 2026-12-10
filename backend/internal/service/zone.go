package service

import (
	"database/sql"
	"errors"
	"strconv"
	"strings"
	"time"
	_ "time/tzdata" // time zone data inside the program, so Casablanca also works on Windows

	"panda-land/internal/store"
)

var (
	ErrNotZoneDoor        = errors.New("not_a_zone_door")
	ErrSessionAlreadyOpen = errors.New("session_already_open")
	ErrHallClosed         = errors.New("hall_closed")
)

// casablanca is the hall's time zone. Opening hours are in this local time.
var casablanca = loadCasablanca()

// loadCasablanca loads the time zone once, when the program starts.
func loadCasablanca() *time.Location {
	loc, err := time.LoadLocation("Africa/Casablanca")
	if err != nil {
		panic(err) // cannot happen: the data is embedded by time/tzdata
	}
	return loc
}

// ZonePackage is one choice shown on the zone tablet.
type ZonePackage struct {
	Name    string // "1h", "2h" or "3h"
	Price   int64
	Allowed bool
	Reason  string // "" when allowed, else "after_closing" or "not_enough_points"
}

// WaitingInfo describes a card that is on the waiting list.
type WaitingInfo struct {
	Position int    // 1 = first
	YourTurn bool   // first in line and enough free places
	Package  string // the package chosen when it started waiting
}

// InsideInfo describes a card whose children are in the zone now.
type InsideInfo struct {
	EndsAt string             // "20:23", Casablanca time
	Kids   []store.SessionKid // every child of the session, with their state
}

// ZoneCardInfo is what the zone tablet shows after a tap.
type ZoneCardInfo struct {
	Card         store.Card
	Packages     []ZonePackage
	Waiting      *WaitingInfo // nil when the card is not waiting
	Inside       *InsideInfo  // nil when the card has no active session
	ZoneFull     bool         // only for a card with no session: no room for its children now
	WaitingCount int          // only for a card with no session: cards already waiting
}

// ZoneCard reads a card for the zone tablet and says which packages it can buy now,
// and where it stands with the waiting list.
// It only reads. now is a parameter so the rules can be tested with a fixed time.
func ZoneCard(conn *sql.DB, kind, cardUID string, now time.Time) (ZoneCardInfo, error) {
	if kind != "zone_door" {
		return ZoneCardInfo{}, ErrNotZoneDoor
	}
	if cardUID == "" {
		return ZoneCardInfo{}, ErrBadRequest
	}

	card, err := findZoneCard(conn, cardUID)
	if err != nil {
		return ZoneCardInfo{}, err
	}
	settings, err := store.AllSettings(conn)
	if err != nil {
		return ZoneCardInfo{}, err
	}

	info := ZoneCardInfo{Card: card}
	if err := addSessionInfo(conn, settings, &info); err != nil {
		return ZoneCardInfo{}, err
	}
	info.Packages, err = zonePackages(now, settings, card.Type, card.Balance)
	if err != nil {
		return ZoneCardInfo{}, err
	}
	return info, nil
}

// addSessionInfo fills the inside info (active session) or the waiting list info.
func addSessionInfo(conn *sql.DB, settings map[string]string, info *ZoneCardInfo) error {
	// The session functions work inside a transaction. We only read: no commit.
	tx, err := conn.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	session, open, err := store.OpenSession(tx, info.Card.ID)
	if err != nil {
		return err
	}
	if open && session.Status == "active" {
		kids, err := store.SessionKids(tx, session.ID)
		if err != nil {
			return err
		}
		info.Inside = &InsideInfo{EndsAt: localClock(session.EndsAt), Kids: kids}
		return nil
	}

	waiting, freePlaces, err := zoneQueue(tx, settings)
	if err != nil {
		return err
	}
	if open {
		position := positionIn(waiting, session.ID)
		info.Waiting = &WaitingInfo{
			Position: position,
			YourTurn: isYourTurn(position, freePlaces, info.Card.Type),
			Package:  session.Package,
		}
		return nil
	}
	info.ZoneFull = freePlaces < info.Card.Type
	info.WaitingCount = len(waiting)
	return nil
}

// findZoneCard applies rules 3 and 4 and returns the card with its children.
func findZoneCard(conn *sql.DB, cardUID string) (store.Card, error) {
	cards, err := store.FindCardsByUID(conn, cardUID)
	if err != nil {
		return store.Card{}, err
	}
	if len(cards) == 0 {
		return store.Card{}, ErrUnknownCard
	}
	card := cards[0]
	if card.Status == "blocked" {
		return store.Card{}, ErrCardBlocked
	}

	card.Children, err = store.ChildNames(conn, card.ID)
	return card, err
}

// zonePackages checks the hall is open, then builds the 1h, 2h and 3h packages.
// It uses no database, so it is easy to test.
func zonePackages(now time.Time, settings map[string]string, cardType, balance int64) ([]ZonePackage, error) {
	now = now.In(casablanca)
	closing, err := closingTimeIfOpen(now, settings)
	if err != nil {
		return nil, err
	}

	packages := []ZonePackage{}
	for hours := 1; hours <= 3; hours++ {
		price, err := zonePrice(settings, cardType, hours)
		if err != nil {
			return nil, err
		}
		p := ZonePackage{Name: strconv.Itoa(hours) + "h", Price: price, Allowed: true}
		if now.Add(time.Duration(hours) * time.Hour).After(closing) {
			p.Allowed, p.Reason = false, "after_closing"
		} else if balance < price {
			p.Allowed, p.Reason = false, "not_enough_points"
		}
		packages = append(packages, p)
	}
	return packages, nil
}

// zonePrice reads the price of a package, e.g. type 2 and 3 hours -> "zone_2p_3h".
func zonePrice(settings map[string]string, cardType int64, hours int) (int64, error) {
	key := "zone_" + strconv.FormatInt(cardType, 10) + "p_" + strconv.Itoa(hours) + "h"
	return strconv.ParseInt(settings[key], 10, 64)
}

// closingTimeIfOpen returns today's closing time, or ErrHallClosed if the hall is
// closed now (before opening, or from closing time on). Used by the zone and the cinema.
func closingTimeIfOpen(now time.Time, settings map[string]string) (time.Time, error) {
	now = now.In(casablanca)
	opening, closing, err := todayHours(now, settings)
	if err != nil {
		return time.Time{}, err
	}
	if now.Before(opening) || !now.Before(closing) {
		return time.Time{}, ErrHallClosed
	}
	return closing, nil
}

// todayHours returns today's opening and closing times, from "hours_mon" ... "hours_sun".
func todayHours(now time.Time, settings map[string]string) (opening, closing time.Time, err error) {
	days := []string{"sun", "mon", "tue", "wed", "thu", "fri", "sat"}
	value := settings["hours_"+days[now.Weekday()]] // e.g. "10:00-20:00"

	from, to, found := strings.Cut(value, "-")
	if !found {
		return time.Time{}, time.Time{}, errors.New("bad opening hours: " + value)
	}
	opening, err = clockToday(now, from)
	if err != nil {
		return time.Time{}, time.Time{}, err
	}
	closing, err = clockToday(now, to)
	return opening, closing, err
}

// clockToday turns "20:00" into 20:00 on the same day as now, in now's time zone.
func clockToday(now time.Time, clock string) (time.Time, error) {
	t, err := time.Parse("15:04", clock)
	if err != nil {
		return time.Time{}, err
	}
	return time.Date(now.Year(), now.Month(), now.Day(), t.Hour(), t.Minute(), 0, 0, now.Location()), nil
}
