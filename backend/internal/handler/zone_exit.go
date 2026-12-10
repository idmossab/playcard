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

// zoneExitRequest is the JSON body of POST /api/zone/exit.
type zoneExitRequest struct {
	CardUID  string   `json:"card_uid"`
	Children []string `json:"children"`
	Action   string   `json:"action"`
}

// ZoneExit handles POST /api/zone/exit. It must be wrapped by middleware.DeviceAuth.
func ZoneExit(conn *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		d, _ := middleware.DeviceFrom(r.Context())

		var body zoneExitRequest
		// A bad body leaves the fields empty, so the service answers bad_request.
		json.NewDecoder(r.Body).Decode(&body)

		result, err := service.ZoneExit(r.Context(), conn, d.Kind, body.CardUID, body.Children, body.Action, time.Now())
		switch {
		case err == nil:
			writeJSON(w, http.StatusOK, map[string]any{
				"ok": true, "session_status": result.SessionStatus, "children": sessionKidsJSON(result.Kids),
			})
		case errors.Is(err, service.ErrNotZoneDoor):
			writeJSON(w, http.StatusForbidden, map[string]any{"ok": false, "error": err.Error()})
		case errors.Is(err, service.ErrBadRequest), errors.Is(err, service.ErrBadAction),
			errors.Is(err, service.ErrChildNotInSession):
			writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": err.Error()})
		case errors.Is(err, service.ErrUnknownCard):
			writeJSON(w, http.StatusNotFound, map[string]any{"ok": false, "error": err.Error()})
		case errors.Is(err, service.ErrBadState):
			writeJSON(w, http.StatusConflict, map[string]any{
				"ok": false, "error": err.Error(), "child": result.BadChild, "state": result.BadState,
			})
		case errors.Is(err, service.ErrNoOpenSession), errors.Is(err, service.ErrTimeOver):
			writeJSON(w, http.StatusConflict, map[string]any{"ok": false, "error": err.Error()})
		default:
			log.Println("zone exit:", err)
			writeJSON(w, http.StatusInternalServerError, map[string]any{"ok": false, "error": "server_error"})
		}
	}
}

// sessionKidsJSON lists every child of the session with their state.
func sessionKidsJSON(kids []store.SessionKid) []map[string]any {
	list := []map[string]any{}
	for _, k := range kids {
		list = append(list, map[string]any{"name": k.Name, "state": k.State})
	}
	return list
}
