package middleware

import (
	"context"
	"net/http"
	"strings"
	"time"

	"panda-land/internal/tokens"
)

type userKey struct{}

// StaffAuth lets the request through only with a valid "Authorization: Bearer <token>".
func StaffAuth(tokenStore *tokens.Store, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		user, ok := tokenStore.Find(BearerToken(r), time.Now())
		if !ok {
			fail(w, http.StatusUnauthorized, "unauthorized")
			return
		}
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), userKey{}, user)))
	})
}

// RequireRole lets the request through only if the logged-in user has one of the roles.
// Use it inside StaffAuth, e.g. StaffAuth(tokens, RequireRole(handler, "admin")).
func RequireRole(next http.Handler, roles ...string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		user, _ := UserFrom(r.Context())
		for _, role := range roles {
			if user.Role == role {
				next.ServeHTTP(w, r)
				return
			}
		}
		fail(w, http.StatusForbidden, "forbidden")
	})
}

// UserFrom returns the staff user that StaffAuth put in the context.
func UserFrom(ctx context.Context) (tokens.User, bool) {
	user, ok := ctx.Value(userKey{}).(tokens.User)
	return user, ok
}

// BearerToken reads the token from "Authorization: Bearer <token>" ("" if missing).
func BearerToken(r *http.Request) string {
	token, found := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	if !found {
		return ""
	}
	return token
}
