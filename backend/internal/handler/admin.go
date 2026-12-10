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

// GetSettings handles GET /api/settings. Admin only.
func GetSettings(conn *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		settings, err := service.GetSettings(conn)
		if err != nil {
			log.Println("get settings:", err)
			writeJSON(w, http.StatusInternalServerError, map[string]any{"ok": false, "error": "server_error"})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"ok": true, "settings": settings})
	}
}

// UpdateSettings handles PUT /api/settings. Admin only.
// The body is a JSON object of key -> value, values as text: {"zone_1p_1h":"35"}.
func UpdateSettings(conn *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var changes map[string]string
		// A bad body leaves the map empty (bad_request); a number instead of text
		// is read as "" for that key (bad_value). Either way nothing is saved.
		json.NewDecoder(r.Body).Decode(&changes)

		settings, badKey, err := service.UpdateSettings(r.Context(), conn, changes)
		switch {
		case err == nil:
			writeJSON(w, http.StatusOK, map[string]any{"ok": true, "settings": settings})
		case errors.Is(err, service.ErrBadRequest):
			writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": err.Error()})
		case errors.Is(err, service.ErrUnknownSetting), errors.Is(err, service.ErrBadValue):
			writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": err.Error(), "key": badKey})
		default:
			log.Println("update settings:", err)
			writeJSON(w, http.StatusInternalServerError, map[string]any{"ok": false, "error": "server_error"})
		}
	}
}

// deviceRequest is the JSON body of POST /api/devices, /api/devices/update and /api/devices/new-key.
// Price and Active are pointers: nil means "not sent".
type deviceRequest struct {
	Name   string `json:"name"`
	Kind   string `json:"kind"`
	Price  *int64 `json:"price"`
	Active *bool  `json:"active"`
}

// ListDevices handles GET /api/devices. Admin only. No api keys in the answer.
func ListDevices(conn *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		devices, err := service.ListDevices(conn)
		if err != nil {
			log.Println("list devices:", err)
			writeJSON(w, http.StatusInternalServerError, map[string]any{"ok": false, "error": "server_error"})
			return
		}
		list := []map[string]any{}
		for _, d := range devices {
			list = append(list, deviceJSON(d))
		}
		writeJSON(w, http.StatusOK, map[string]any{"ok": true, "devices": list})
	}
}

// CreateDevice handles POST /api/devices. Admin only. The answer shows the api_key once.
func CreateDevice(conn *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var body deviceRequest
		json.NewDecoder(r.Body).Decode(&body)

		device, apiKey, err := service.CreateDevice(conn, body.Name, body.Kind, body.Price)
		if err != nil {
			writeDeviceError(w, "create device", err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"ok": true, "id": device.ID, "name": device.Name, "api_key": apiKey})
	}
}

// UpdateDevice handles POST /api/devices/update. Admin only.
func UpdateDevice(conn *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var body deviceRequest
		json.NewDecoder(r.Body).Decode(&body)

		device, err := service.UpdateDevice(conn, body.Name, body.Price, body.Active)
		if err != nil {
			writeDeviceError(w, "update device", err)
			return
		}
		answer := deviceJSON(device)
		answer["ok"] = true
		writeJSON(w, http.StatusOK, answer)
	}
}

// NewDeviceKey handles POST /api/devices/new-key. Admin only. The answer shows the new api_key once.
func NewDeviceKey(conn *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var body deviceRequest
		json.NewDecoder(r.Body).Decode(&body)

		apiKey, err := service.NewDeviceKey(conn, body.Name)
		if err != nil {
			writeDeviceError(w, "new device key", err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"ok": true, "name": body.Name, "api_key": apiKey})
	}
}

// writeDeviceError writes the error answer of the device endpoints.
func writeDeviceError(w http.ResponseWriter, what string, err error) {
	switch {
	case errors.Is(err, service.ErrBadRequest), errors.Is(err, service.ErrBadKind), errors.Is(err, service.ErrBadPrice):
		writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": err.Error()})
	case errors.Is(err, service.ErrUnknownDevice):
		writeJSON(w, http.StatusNotFound, map[string]any{"ok": false, "error": err.Error()})
	case errors.Is(err, service.ErrNameTaken):
		writeJSON(w, http.StatusConflict, map[string]any{"ok": false, "error": err.Error()})
	default:
		log.Println(what+":", err)
		writeJSON(w, http.StatusInternalServerError, map[string]any{"ok": false, "error": "server_error"})
	}
}

// deviceJSON is one device for the admin screen (never the api_key).
func deviceJSON(d store.DeviceInfo) map[string]any {
	return map[string]any{"id": d.ID, "name": d.Name, "kind": d.Kind, "price": d.Price, "active": d.Active}
}
