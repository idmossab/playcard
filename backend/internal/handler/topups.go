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

// topUpRequest is the JSON body of POST /api/topups.
type topUpRequest struct {
	CardUID   string `json:"card_uid"`
	AmountMAD int64  `json:"amount_mad"`
	RequestID string `json:"request_id"`
}

// TopUp handles POST /api/topups. It must be wrapped by middleware.DeviceAuth.
func TopUp(conn *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		d, _ := middleware.DeviceFrom(r.Context())

		var body topUpRequest
		// A bad body leaves the fields empty, so the service answers bad_request.
		json.NewDecoder(r.Body).Decode(&body)

		balance, bonus, err := service.TopUp(r.Context(), conn, d.ID, d.Kind, body.CardUID, body.AmountMAD, body.RequestID)
		switch {
		case err == nil:
			writeJSON(w, http.StatusOK, map[string]any{"ok": true, "balance": balance, "bonus": bonus})
		case errors.Is(err, service.ErrNotCashier), errors.Is(err, service.ErrCardBlocked):
			writeJSON(w, http.StatusForbidden, map[string]any{"ok": false, "error": err.Error()})
		case errors.Is(err, service.ErrBadRequest), errors.Is(err, service.ErrAmountTooSmall):
			writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": err.Error()})
		case errors.Is(err, service.ErrUnknownCard):
			writeJSON(w, http.StatusNotFound, map[string]any{"ok": false, "error": err.Error()})
		default:
			log.Println("top up:", err)
			writeJSON(w, http.StatusInternalServerError, map[string]any{"ok": false, "error": "server_error"})
		}
	}
}
