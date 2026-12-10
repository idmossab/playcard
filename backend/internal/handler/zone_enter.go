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
)

// zoneEnterRequest is the JSON body of POST /api/zone/enter.
type zoneEnterRequest struct {
	CardUID   string `json:"card_uid"`
	Package   string `json:"package"`
	RequestID string `json:"request_id"`
}

// ZoneEnter handles POST /api/zone/enter. It must be wrapped by middleware.DeviceAuth.
func ZoneEnter(conn *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		d, _ := middleware.DeviceFrom(r.Context())

		var body zoneEnterRequest
		// A bad body leaves the fields empty, so the service answers bad_request.
		json.NewDecoder(r.Body).Decode(&body)

		entry, err := service.ZoneEnter(r.Context(), conn, d.ID, d.Kind, body.CardUID, body.Package, body.RequestID, time.Now())
		switch {
		case err == nil && entry.Status == "waiting":
			writeJSON(w, http.StatusOK, map[string]any{"ok": true, "status": "waiting", "position": entry.Position})
		case err == nil:
			writeJSON(w, http.StatusOK, map[string]any{
				"ok": true, "status": entry.Status, "session_id": entry.SessionID, "ends_at": entry.EndsAt, "balance": entry.Balance,
			})
		case errors.Is(err, service.ErrNotYourTurn):
			writeJSON(w, http.StatusConflict, map[string]any{"ok": false, "error": err.Error(), "position": entry.Position})
		case errors.Is(err, service.ErrNotZoneDoor), errors.Is(err, service.ErrCardBlocked):
			writeJSON(w, http.StatusForbidden, map[string]any{"ok": false, "error": err.Error()})
		case errors.Is(err, service.ErrBadRequest), errors.Is(err, service.ErrBadPackage):
			writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": err.Error()})
		case errors.Is(err, service.ErrUnknownCard):
			writeJSON(w, http.StatusNotFound, map[string]any{"ok": false, "error": err.Error()})
		case errors.Is(err, service.ErrNotEnoughPoints):
			writeJSON(w, http.StatusPaymentRequired, map[string]any{"ok": false, "error": err.Error(), "balance": entry.Balance})
		case errors.Is(err, service.ErrSessionAlreadyOpen), errors.Is(err, service.ErrHallClosed),
			errors.Is(err, service.ErrAfterClosing):
			writeJSON(w, http.StatusConflict, map[string]any{"ok": false, "error": err.Error()})
		default:
			log.Println("zone enter:", err)
			writeJSON(w, http.StatusInternalServerError, map[string]any{"ok": false, "error": "server_error"})
		}
	}
}
