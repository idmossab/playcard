package handler

import (
	"database/sql"
	"encoding/json"
	"errors"
	"log"
	"net/http"

	"panda-land/internal/middleware"
	"panda-land/internal/service"
	"panda-land/internal/store"
)

// lookupRequest is the JSON body of POST /api/cards/lookup.
type lookupRequest struct {
	CardUID string `json:"card_uid"`
	Phone   string `json:"phone"`
}

// LookupCards handles POST /api/cards/lookup. It must be wrapped by middleware.DeviceAuth.
func LookupCards(conn *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		d, _ := middleware.DeviceFrom(r.Context())

		var body lookupRequest
		// A bad body leaves the fields empty, so the service answers bad_request.
		json.NewDecoder(r.Body).Decode(&body)

		cards, err := service.LookupCards(conn, d.Kind, body.CardUID, body.Phone)
		switch {
		case err == nil:
			list := []map[string]any{}
			for _, c := range cards {
				list = append(list, cardJSON(c))
			}
			writeJSON(w, http.StatusOK, map[string]any{"ok": true, "cards": list})
		case errors.Is(err, service.ErrNotCashier):
			writeJSON(w, http.StatusForbidden, map[string]any{"ok": false, "error": err.Error()})
		case errors.Is(err, service.ErrBadRequest):
			writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": err.Error()})
		case errors.Is(err, service.ErrUnknownCard):
			writeJSON(w, http.StatusNotFound, map[string]any{"ok": false, "error": err.Error()})
		default:
			log.Println("lookup cards:", err)
			writeJSON(w, http.StatusInternalServerError, map[string]any{"ok": false, "error": "server_error"})
		}
	}
}

// cardJSON turns one card into the JSON object the cashier screen reads.
func cardJSON(c store.Card) map[string]any {
	transactions := []map[string]any{}
	for _, t := range c.LastTransactions {
		transactions = append(transactions, map[string]any{
			"points":      t.Points,
			"money_mad":   t.MoneyMAD,
			"type":        t.Type,
			"device_name": t.DeviceName,
			"created_at":  t.CreatedAt,
		})
	}
	return map[string]any{
		"number":            c.Number,
		"uid":               c.UID,
		"type":              c.Type,
		"status":            c.Status,
		"parent_name":       c.ParentName,
		"parent_phone":      c.ParentPhone,
		"children":          c.Children,
		"balance":           c.Balance,
		"first_topup_done":  c.FirstTopupDone,
		"last_transactions": transactions,
	}
}
