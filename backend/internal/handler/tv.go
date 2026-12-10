package handler

import (
	"database/sql"
	"errors"
	"log"
	"net/http"
	"time"

	"panda-land/internal/middleware"
	"panda-land/internal/service"
)

// TV handles GET /api/tv. It must be wrapped by middleware.DeviceAuth.
func TV(conn *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		d, _ := middleware.DeviceFrom(r.Context())

		screen, err := service.TVScreenNow(conn, d.Kind, time.Now())
		switch {
		case err == nil:
			writeJSON(w, http.StatusOK, map[string]any{
				"ok":      true,
				"now":     screen.Now,
				"kids":    tvKidsJSON(screen.Kids),
				"waiting": tvWaitingJSON(screen.Waiting),
			})
		case errors.Is(err, service.ErrNotTV):
			writeJSON(w, http.StatusForbidden, map[string]any{"ok": false, "error": err.Error()})
		default:
			log.Println("tv:", err)
			writeJSON(w, http.StatusInternalServerError, map[string]any{"ok": false, "error": "server_error"})
		}
	}
}

// tvKidsJSON turns the children in the zone into the JSON list.
func tvKidsJSON(kids []service.TVKid) []map[string]any {
	list := []map[string]any{}
	for _, k := range kids {
		list = append(list, map[string]any{
			"card_number":  k.CardNumber,
			"name":         k.Name,
			"state":        k.State,
			"ends_at":      k.EndsAt,
			"minutes_left": k.MinutesLeft,
			"color":        k.Color,
		})
	}
	return list
}

// tvWaitingJSON turns the waiting list into the JSON list.
func tvWaitingJSON(waiting []service.TVWaiting) []map[string]any {
	list := []map[string]any{}
	for _, w := range waiting {
		list = append(list, map[string]any{
			"card_number": w.CardNumber,
			"position":    w.Position,
			"your_turn":   w.YourTurn,
		})
	}
	return list
}
