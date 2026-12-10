// Package handler turns HTTP requests into service calls and service results into JSON.
package handler

import (
	"database/sql"
	"encoding/json"
	"errors"
	"log"
	"net/http"

	"panda-land/internal/middleware"
	"panda-land/internal/service"
)

// MachineTap handles POST /api/machine/tap. It must be wrapped by middleware.DeviceAuth.
func MachineTap(conn *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		d, _ := middleware.DeviceFrom(r.Context())

		var body struct {
			CardUID   string `json:"card_uid"`
			RequestID string `json:"request_id"`
		}
		// A bad body leaves the fields empty, so the service answers bad_request
		// (after the not_a_machine check, keeping the rule order).
		json.NewDecoder(r.Body).Decode(&body)

		balance, err := service.MachineTap(r.Context(), conn, d.ID, d.Kind, d.Price, body.CardUID, body.RequestID)
		switch {
		case err == nil:
			writeJSON(w, http.StatusOK, map[string]any{"ok": true, "balance": balance})
		case errors.Is(err, service.ErrNotMachine), errors.Is(err, service.ErrCardBlocked):
			writeJSON(w, http.StatusForbidden, map[string]any{"ok": false, "error": err.Error()})
		case errors.Is(err, service.ErrBadRequest):
			writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": err.Error()})
		case errors.Is(err, service.ErrUnknownCard):
			writeJSON(w, http.StatusNotFound, map[string]any{"ok": false, "error": err.Error()})
		case errors.Is(err, service.ErrNotEnoughPoints):
			writeJSON(w, http.StatusPaymentRequired, map[string]any{"ok": false, "error": err.Error(), "balance": balance})
		default:
			log.Println("machine tap:", err)
			writeJSON(w, http.StatusInternalServerError, map[string]any{"ok": false, "error": "server_error"})
		}
	}
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}
