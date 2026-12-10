package handler

import (
	"database/sql"
	"encoding/json"
	"errors"
	"log"
	"net/http"

	"panda-land/internal/service"
	"panda-land/internal/store"
)

// lookupRequest is the JSON body of POST /api/cards/lookup.
type lookupRequest struct {
	CardUID string `json:"card_uid"`
	Phone   string `json:"phone"`
}

// LookupCards handles POST /api/cards/lookup. It must be wrapped by middleware.StaffAuth (roles cashier, admin).
func LookupCards(conn *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var body lookupRequest
		// A bad body leaves the fields empty, so the service answers bad_request.
		json.NewDecoder(r.Body).Decode(&body)

		cards, err := service.LookupCards(conn, body.CardUID, body.Phone)
		switch {
		case err == nil:
			list := []map[string]any{}
			for _, c := range cards {
				list = append(list, cardJSON(c))
			}
			writeJSON(w, http.StatusOK, map[string]any{"ok": true, "cards": list})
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
			"staff_name":  t.StaffName,
			"created_at":  t.CreatedAt,
			"time":        t.LocalTime,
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
