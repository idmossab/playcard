package handler

import (
	"database/sql"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"time"

	"panda-land/internal/middleware"
	"panda-land/internal/service"
	"panda-land/internal/store"
)

// zoneCardRequest is the JSON body of POST /api/zone/card.
type zoneCardRequest struct {
	CardUID string `json:"card_uid"`
}

// ZoneCard handles POST /api/zone/card. It must be wrapped by middleware.DeviceAuth.
func ZoneCard(conn *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		d, _ := middleware.DeviceFrom(r.Context())

		var body zoneCardRequest
		// A bad body leaves the field empty, so the service answers bad_request.
		json.NewDecoder(r.Body).Decode(&body)

		info, err := service.ZoneCard(conn, d.Kind, body.CardUID, time.Now())
		switch {
		case err == nil:
			writeJSON(w, http.StatusOK, zoneCardAnswer(info))
		case errors.Is(err, service.ErrNotZoneDoor), errors.Is(err, service.ErrCardBlocked):
			writeJSON(w, http.StatusForbidden, map[string]any{"ok": false, "error": err.Error()})
		case errors.Is(err, service.ErrBadRequest):
			writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": err.Error()})
		case errors.Is(err, service.ErrUnknownCard):
			writeJSON(w, http.StatusNotFound, map[string]any{"ok": false, "error": err.Error()})
		case errors.Is(err, service.ErrHallClosed):
			writeJSON(w, http.StatusConflict, map[string]any{"ok": false, "error": err.Error()})
		default:
			log.Println("zone card:", err)
			writeJSON(w, http.StatusInternalServerError, map[string]any{"ok": false, "error": "server_error"})
		}
	}
}

// zoneCardAnswer builds the 200 answer. A card inside gets "inside", a waiting card
// gets "waiting"; a card with no session gets "zone_full" and "waiting_count".
func zoneCardAnswer(info service.ZoneCardInfo) map[string]any {
	answer := map[string]any{
		"ok":       true,
		"card":     zoneCardJSON(info.Card),
		"packages": zonePackagesJSON(info.Packages),
	}
	if info.Inside != nil {
		answer["inside"] = map[string]any{
			"number":   info.Card.Number,
			"ends_at":  info.Inside.EndsAt,
			"children": sessionKidsJSON(info.Inside.Kids),
		}
	} else if info.Waiting != nil {
		answer["waiting"] = map[string]any{
			"position":  info.Waiting.Position,
			"your_turn": info.Waiting.YourTurn,
			"package":   info.Waiting.Package,
		}
	} else {
		answer["zone_full"] = info.ZoneFull
		answer["waiting_count"] = info.WaitingCount
	}
	return answer
}

// zoneCardJSON is the short card info the zone tablet shows.
func zoneCardJSON(c store.Card) map[string]any {
	return map[string]any{
		"number":      c.Number,
		"type":        c.Type,
		"parent_name": c.ParentName,
		"children":    c.Children,
		"balance":     c.Balance,
	}
}

// zonePackagesJSON turns the packages into the JSON list.
func zonePackagesJSON(packages []service.ZonePackage) []map[string]any {
	list := []map[string]any{}
	for _, p := range packages {
		list = append(list, map[string]any{
			"package": p.Name,
			"price":   p.Price,
			"allowed": p.Allowed,
			"reason":  p.Reason,
		})
	}
	return list
}
