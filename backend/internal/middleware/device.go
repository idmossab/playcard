package middleware

import (
	"context"
	"database/sql"
	"net/http"
)

type Device struct {
	ID    int64
	Name  string
	Kind  string
	Price *int64 // nil for devices without a price (doors, cashier, tv)
}

type ctxKey struct{}

// DeviceAuth lets the request through only with a known, active X-Device-Key.
func DeviceAuth(conn *sql.DB, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		key := r.Header.Get("X-Device-Key")
		var d Device
		err := conn.QueryRowContext(r.Context(),
			`SELECT id, name, kind, price FROM devices WHERE api_key = ? AND active = 1`, key,
		).Scan(&d.ID, &d.Name, &d.Kind, &d.Price)
		if key == "" || err == sql.ErrNoRows {
			fail(w, http.StatusUnauthorized, "unauthorized")
			return
		}
		if err != nil {
			fail(w, http.StatusInternalServerError, "server error")
			return
		}
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), ctxKey{}, d)))
	})
}

func fail(w http.ResponseWriter, status int, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	w.Write([]byte(`{"ok":false,"error":"` + msg + `"}`))
}

// DeviceFrom returns the device that DeviceAuth put in the context.
func DeviceFrom(ctx context.Context) (Device, bool) {
	d, ok := ctx.Value(ctxKey{}).(Device)
	return d, ok
}
