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

// extensionRequest is the JSON body of POST /api/extensions.
type extensionRequest struct {
	CardUID   string `json:"card_uid"`
	RequestID string `json:"request_id"`
}

// ExtendSession handles POST /api/extensions. It must be wrapped by middleware.DeviceAuth.
func ExtendSession(conn *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		d, _ := middleware.DeviceFrom(r.Context())

		var body extensionRequest
		// A bad body leaves the fields empty, so the service answers bad_request.
		json.NewDecoder(r.Body).Decode(&body)

		ext, err := service.ExtendSession(r.Context(), conn, d.ID, d.Kind, body.CardUID, body.RequestID, time.Now())
		switch {
		case err == nil:
			writeJSON(w, http.StatusOK, map[string]any{
				"ok": true, "ends_at": ext.EndsAt, "price": ext.Price, "balance": ext.Balance,
			})
		case errors.Is(err, service.ErrNotCashier), errors.Is(err, service.ErrCardBlocked):
			writeJSON(w, http.StatusForbidden, map[string]any{"ok": false, "error": err.Error()})
		case errors.Is(err, service.ErrBadRequest):
			writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": err.Error()})
		case errors.Is(err, service.ErrUnknownCard):
			writeJSON(w, http.StatusNotFound, map[string]any{"ok": false, "error": err.Error()})
		case errors.Is(err, service.ErrNotEnoughPoints):
			writeJSON(w, http.StatusPaymentRequired, map[string]any{"ok": false, "error": err.Error(), "balance": ext.Balance})
		case errors.Is(err, service.ErrNoOpenSession), errors.Is(err, service.ErrHallClosed),
			errors.Is(err, service.ErrAfterClosing):
			writeJSON(w, http.StatusConflict, map[string]any{"ok": false, "error": err.Error()})
		default:
			log.Println("extension:", err)
			writeJSON(w, http.StatusInternalServerError, map[string]any{"ok": false, "error": "server_error"})
		}
	}
}
