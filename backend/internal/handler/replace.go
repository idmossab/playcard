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

// replaceRequest is the JSON body of POST /api/cards/replace.
type replaceRequest struct {
	OldNumber  int64  `json:"old_number"`
	NewCardUID string `json:"new_card_uid"`
	NewNumber  int64  `json:"new_number"`
	RequestID  string `json:"request_id"`
}

// ReplaceCard handles POST /api/cards/replace. It must be wrapped by middleware.DeviceAuth.
func ReplaceCard(conn *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		d, _ := middleware.DeviceFrom(r.Context())

		var body replaceRequest
		// A bad body leaves the fields empty, so the service answers bad_request.
		json.NewDecoder(r.Body).Decode(&body)

		replacement := service.Replacement{
			OldNumber:  body.OldNumber,
			NewCardUID: body.NewCardUID,
			NewNumber:  body.NewNumber,
			RequestID:  body.RequestID,
		}
		balance, err := service.ReplaceCard(r.Context(), conn, d.ID, d.Kind, replacement)
		switch {
		case err == nil:
			writeJSON(w, http.StatusOK, map[string]any{
				"ok": true, "old_number": body.OldNumber, "new_number": body.NewNumber, "balance": balance,
			})
		case errors.Is(err, service.ErrNotCashier):
			writeJSON(w, http.StatusForbidden, map[string]any{"ok": false, "error": err.Error()})
		case errors.Is(err, service.ErrBadRequest):
			writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": err.Error()})
		case errors.Is(err, service.ErrUnknownCard):
			writeJSON(w, http.StatusNotFound, map[string]any{"ok": false, "error": err.Error()})
		case errors.Is(err, service.ErrRequestIDAlreadyUsed), errors.Is(err, service.ErrSessionOpen),
			errors.Is(err, service.ErrCardAlreadyExists), errors.Is(err, service.ErrNumberAlreadyUsed):
			writeJSON(w, http.StatusConflict, map[string]any{"ok": false, "error": err.Error()})
		default:
			log.Println("replace card:", err)
			writeJSON(w, http.StatusInternalServerError, map[string]any{"ok": false, "error": "server_error"})
		}
	}
}
