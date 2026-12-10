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
	"panda-land/internal/tokens"
)

// createUserRequest is the JSON body of POST /api/users.
type createUserRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
	Role     string `json:"role"`
}

// resetPasswordRequest is the JSON body of POST /api/users/password.
type resetPasswordRequest struct {
	Username    string `json:"username"`
	NewPassword string `json:"new_password"`
}

// changePasswordRequest is the JSON body of POST /api/me/password.
type changePasswordRequest struct {
	OldPassword string `json:"old_password"`
	NewPassword string `json:"new_password"`
}

// CreateUser handles POST /api/users. Admin only.
func CreateUser(conn *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var body createUserRequest
		json.NewDecoder(r.Body).Decode(&body)

		user, err := service.CreateUser(conn, body.Username, body.Password, body.Role)
		switch {
		case err == nil:
			writeJSON(w, http.StatusOK, map[string]any{"ok": true, "id": user.ID, "username": user.Username, "role": user.Role})
		case errors.Is(err, service.ErrBadRequest), errors.Is(err, service.ErrBadRole):
			writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": err.Error()})
		case errors.Is(err, service.ErrUsernameTaken):
			writeJSON(w, http.StatusConflict, map[string]any{"ok": false, "error": err.Error()})
		default:
			log.Println("create user:", err) // never log the password
			writeJSON(w, http.StatusInternalServerError, map[string]any{"ok": false, "error": "server_error"})
		}
	}
}

// ListUsers handles GET /api/users. Admin only.
func ListUsers(conn *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		users, err := service.ListUsers(conn)
		if err != nil {
			log.Println("list users:", err)
			writeJSON(w, http.StatusInternalServerError, map[string]any{"ok": false, "error": "server_error"})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"ok": true, "users": usersJSON(users)})
	}
}

// ResetPassword handles POST /api/users/password. Admin only.
func ResetPassword(conn *sql.DB, tokenStore *tokens.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var body resetPasswordRequest
		json.NewDecoder(r.Body).Decode(&body)

		err := service.ResetPassword(conn, tokenStore, body.Username, body.NewPassword)
		writePasswordAnswer(w, "reset password", err)
	}
}

// ChangeMyPassword handles POST /api/me/password. Any logged-in staff.
func ChangeMyPassword(conn *sql.DB, tokenStore *tokens.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		me, _ := middleware.UserFrom(r.Context())

		var body changePasswordRequest
		json.NewDecoder(r.Body).Decode(&body)

		err := service.ChangeMyPassword(conn, tokenStore, me, body.OldPassword, body.NewPassword)
		writePasswordAnswer(w, "change my password", err)
	}
}

// writePasswordAnswer writes the answer of the two password endpoints.
func writePasswordAnswer(w http.ResponseWriter, what string, err error) {
	switch {
	case err == nil:
		writeJSON(w, http.StatusOK, map[string]any{"ok": true})
	case errors.Is(err, service.ErrBadRequest):
		writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": err.Error()})
	case errors.Is(err, service.ErrBadCredentials):
		writeJSON(w, http.StatusUnauthorized, map[string]any{"ok": false, "error": err.Error()})
	case errors.Is(err, service.ErrUnknownUser):
		writeJSON(w, http.StatusNotFound, map[string]any{"ok": false, "error": err.Error()})
	default:
		log.Println(what+":", err) // never log the password
		writeJSON(w, http.StatusInternalServerError, map[string]any{"ok": false, "error": "server_error"})
	}
}

// usersJSON turns the users into the JSON list (id, username, role only).
func usersJSON(users []store.User) []map[string]any {
	list := []map[string]any{}
	for _, u := range users {
		list = append(list, map[string]any{"id": u.ID, "username": u.Username, "role": u.Role})
	}
	return list
}
