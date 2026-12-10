package service

import (
	"context"
	"database/sql"
	"errors"
	"strconv"
	"time"

	"panda-land/internal/store"
)

var ErrNotCinemaDoor = errors.New("not_a_cinema_door")

// CinemaTicket is the answer to a cinema tap.
type CinemaTicket struct {
	Persons int64
	Price   int64
	Balance int64
}

// CinemaTap lets everyone on the card into the cinema and charges them.
// With ErrNotEnoughPoints, the returned Balance is the current balance.
func CinemaTap(ctx context.Context, conn *sql.DB, deviceID int64, kind, cardUID, requestID string, now time.Time) (CinemaTicket, error) {
	if kind != "cinema_door" {
		return CinemaTicket{}, ErrNotCinemaDoor
	}
	if cardUID == "" || requestID == "" {
		return CinemaTicket{}, ErrBadRequest
	}

	tx, err := conn.BeginTx(ctx, nil)
	if err != nil {
		return CinemaTicket{}, err
	}
	defer tx.Rollback()

	ticket, err := enterCinema(tx, deviceID, cardUID, requestID, now)
	if err != nil {
		return ticket, err
	}
	if err := tx.Commit(); err != nil {
		return CinemaTicket{}, err
	}
	return ticket, nil
}

// enterCinema applies rules 3 to 10 inside tx.
func enterCinema(tx *sql.Tx, deviceID int64, cardUID, requestID string, now time.Time) (CinemaTicket, error) {
	settings, err := store.AllSettingsTx(tx)
	if err != nil {
		return CinemaTicket{}, err
	}

	// Same request_id seen before: answer with the balance, charge nothing.
	prevCard, seen, err := store.CardByRequestID(tx, requestID)
	if err != nil {
		return CinemaTicket{}, err
	}
	if seen {
		return ticketFor(tx, settings, prevCard)
	}

	cardID, err := findActiveCard(tx, cardUID)
	if err != nil {
		return CinemaTicket{}, err
	}
	if err := checkCinemaTime(now, settings); err != nil {
		return CinemaTicket{}, err
	}

	ticket, err := ticketFor(tx, settings, cardID)
	if err != nil {
		return CinemaTicket{}, err
	}
	if ticket.Balance < ticket.Price {
		return ticket, ErrNotEnoughPoints
	}

	if err := store.InsertLedger(tx, cardID, -ticket.Price, 0, "cinema", deviceID, requestID); err != nil {
		return CinemaTicket{}, err
	}
	ticket.Balance -= ticket.Price
	return ticket, nil
}

// ticketFor reads the card's type and balance and computes its cinema price.
func ticketFor(tx *sql.Tx, settings map[string]string, cardID int64) (CinemaTicket, error) {
	cardType, err := store.CardTypeByID(tx, cardID)
	if err != nil {
		return CinemaTicket{}, err
	}
	persons, price, err := cinemaPrice(settings, cardType)
	if err != nil {
		return CinemaTicket{}, err
	}
	balance, err := store.Balance(tx, cardID)
	if err != nil {
		return CinemaTicket{}, err
	}
	return CinemaTicket{Persons: persons, Price: price, Balance: balance}, nil
}

// cinemaPrice is the price rule: cinema_price for each person on the card
// (type 1 = 1 person, type 2 = 2 persons).
func cinemaPrice(settings map[string]string, cardType int64) (persons, price int64, err error) {
	onePerson, err := strconv.ParseInt(settings["cinema_price"], 10, 64)
	if err != nil {
		return 0, 0, err
	}
	return cardType, onePerson * cardType, nil
}

// checkCinemaTime is the time rule: the hall must be open, and the film
// (cinema_minutes) must end before or exactly at closing time.
func checkCinemaTime(now time.Time, settings map[string]string) error {
	closing, err := closingTimeIfOpen(now, settings)
	if err != nil {
		return err // hall_closed
	}
	minutes, err := strconv.ParseInt(settings["cinema_minutes"], 10, 64)
	if err != nil {
		return err
	}
	if now.Add(time.Duration(minutes) * time.Minute).After(closing) {
		return ErrAfterClosing
	}
	return nil
}
