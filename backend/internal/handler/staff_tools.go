package handler

import (
	"database/sql"
	"encoding/json"
	"errors"
	"log"
	"net/http"

	"panda-land/internal/service"
)

// numberRequest is a JSON body with only the printed card number.
type numberRequest struct {
	Number int64 `json:"number"`
}

// CardStatus handles POST /api/cards/block (status "blocked") and
// POST /api/cards/unblock (status "active"). Admin only.
func CardStatus(conn *sql.DB, status string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var body numberRequest
		// A bad body leaves the number at 0, so the service answers bad_request.
		json.NewDecoder(r.Body).Decode(&body)

		err := service.SetCardStatus(r.Context(), conn, body.Number, status)
		switch {
		case err == nil:
			writeJSON(w, http.StatusOK, map[string]any{"ok": true, "number": body.Number, "status": status})
		case errors.Is(err, service.ErrBadRequest):
			writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": err.Error()})
		case errors.Is(err, service.ErrUnknownCard):
			writeJSON(w, http.StatusNotFound, map[string]any{"ok": false, "error": err.Error()})
		default:
			log.Println("card status:", err)
			writeJSON(w, http.StatusInternalServerError, map[string]any{"ok": false, "error": "server_error"})
		}
	}
}

// CloseSession handles POST /api/zone/close-session. Cashier or admin.
func CloseSession(conn *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var body numberRequest
		// A bad body leaves the number at 0, so the service answers bad_request.
		json.NewDecoder(r.Body).Decode(&body)

		closed, err := service.CloseSession(r.Context(), conn, body.Number)
		switch {
		case err == nil:
			writeJSON(w, http.StatusOK, map[string]any{"ok": true, "number": body.Number, "closed": closed})
		case errors.Is(err, service.ErrBadRequest):
			writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": err.Error()})
		case errors.Is(err, service.ErrUnknownCard):
			writeJSON(w, http.StatusNotFound, map[string]any{"ok": false, "error": err.Error()})
		case errors.Is(err, service.ErrNoOpenSession):
			writeJSON(w, http.StatusConflict, map[string]any{"ok": false, "error": err.Error()})
		default:
			log.Println("close session:", err)
			writeJSON(w, http.StatusInternalServerError, map[string]any{"ok": false, "error": "server_error"})
		}
	}
}
