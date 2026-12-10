package service

import (
	"errors"
	"testing"
)

// cinemaSettings has the cinema values of db/seed.sql and a Wednesday closing at 20:00.
var cinemaSettings = map[string]string{
	"cinema_price":   "15",
	"cinema_minutes": "15",
	"hours_wed":      "10:00-20:00",
}

// TestCinemaPrice: one person pays 15, two persons pay 30.
func TestCinemaPrice(t *testing.T) {
	persons, price, err := cinemaPrice(cinemaSettings, 1)
	if err != nil || persons != 1 || price != 15 {
		t.Errorf("type 1: got (%d, %d, %v), want (1, 15, nil)", persons, price, err)
	}
	persons, price, err = cinemaPrice(cinemaSettings, 2)
	if err != nil || persons != 2 || price != 30 {
		t.Errorf("type 2: got (%d, %d, %v), want (2, 30, nil)", persons, price, err)
	}
}

// TestCinemaTime: closing at 20:00, a 15 minute film can start at 19:45 but not at 19:50.
func TestCinemaTime(t *testing.T) {
	if err := checkCinemaTime(wednesdayAt(19, 50), cinemaSettings); !errors.Is(err, ErrAfterClosing) {
		t.Errorf("19:50: err = %v, want after_closing", err)
	}
	if err := checkCinemaTime(wednesdayAt(19, 45), cinemaSettings); err != nil {
		t.Errorf("19:45: err = %v, want nil (ends exactly at 20:00)", err)
	}
	if err := checkCinemaTime(wednesdayAt(9, 0), cinemaSettings); !errors.Is(err, ErrHallClosed) {
		t.Errorf("09:00: err = %v, want hall_closed", err)
	}
}
