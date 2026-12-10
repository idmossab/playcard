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

// sellCardRequest is the JSON body of POST /api/cards.
type sellCardRequest struct {
	CardUID     string   `json:"card_uid"`
	Number      int64    `json:"number"`
	Type        int64    `json:"type"`
	ParentName  string   `json:"parent_name"`
	ParentPhone string   `json:"parent_phone"`
	Children    []string `json:"children"`
	RequestID   string   `json:"request_id"`
}

// SellCard handles POST /api/cards. It must be wrapped by middleware.DeviceAuth.
func SellCard(conn *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		d, _ := middleware.DeviceFrom(r.Context())

		var body sellCardRequest
		// A bad body leaves the fields empty, so the service answers bad_request.
		json.NewDecoder(r.Body).Decode(&body)

		card := service.NewCard{
			UID:         body.CardUID,
			Number:      body.Number,
			Type:        body.Type,
			ParentName:  body.ParentName,
			ParentPhone: body.ParentPhone,
			Children:    body.Children,
			RequestID:   body.RequestID,
		}
		cardID, err := service.SellCard(r.Context(), conn, d.ID, d.Kind, card)
		switch {
		case err == nil:
			writeJSON(w, http.StatusOK, map[string]any{"ok": true, "card_id": cardID, "number": body.Number, "balance": 0})
		case errors.Is(err, service.ErrNotCashier):
			writeJSON(w, http.StatusForbidden, map[string]any{"ok": false, "error": err.Error()})
		case errors.Is(err, service.ErrBadRequest), errors.Is(err, service.ErrBadType), errors.Is(err, service.ErrChildrenDoNotMatchType), errors.Is(err, service.ErrEmptyChildName):
			writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": err.Error()})
		case errors.Is(err, service.ErrCardAlreadyExists), errors.Is(err, service.ErrRequestIDAlreadyUsed),
			errors.Is(err, service.ErrNumberAlreadyUsed):
			writeJSON(w, http.StatusConflict, map[string]any{"ok": false, "error": err.Error()})
		default:
			log.Println("sell card:", err)
			writeJSON(w, http.StatusInternalServerError, map[string]any{"ok": false, "error": "server_error"})
		}
	}
}
