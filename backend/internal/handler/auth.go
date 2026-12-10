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
	"panda-land/internal/tokens"
)

// loginRequest is the JSON body of POST /api/login.
type loginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

// Login handles POST /api/login. No middleware: this is where the token comes from.
func Login(conn *sql.DB, tokenStore *tokens.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var body loginRequest
		// A bad body leaves the fields empty, so the service answers bad_request.
		json.NewDecoder(r.Body).Decode(&body)

		login, err := service.LogIn(conn, tokenStore, body.Username, body.Password, time.Now())
		switch {
		case err == nil:
			writeJSON(w, http.StatusOK, map[string]any{
				"ok": true, "token": login.Token, "username": login.User.Username,
				"role": login.User.Role, "expires_at": login.ExpiresAt,
			})
		case errors.Is(err, service.ErrBadRequest):
			writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": err.Error()})
		case errors.Is(err, service.ErrBadCredentials):
			writeJSON(w, http.StatusUnauthorized, map[string]any{"ok": false, "error": err.Error()})
		default:
			log.Println("login:", err) // never log the password
			writeJSON(w, http.StatusInternalServerError, map[string]any{"ok": false, "error": "server_error"})
		}
	}
}

// Logout handles POST /api/logout. It must be wrapped by middleware.StaffAuth.
func Logout(tokenStore *tokens.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		tokenStore.Remove(middleware.BearerToken(r))
		writeJSON(w, http.StatusOK, map[string]any{"ok": true})
	}
}

// Me handles GET /api/me. It must be wrapped by middleware.StaffAuth.
func Me(w http.ResponseWriter, r *http.Request) {
	user, _ := middleware.UserFrom(r.Context())
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "username": user.Username, "role": user.Role})
}
