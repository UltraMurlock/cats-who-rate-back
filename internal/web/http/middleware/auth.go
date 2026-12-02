package middleware

import (
	"cats-who-rate-back/internal/common/auth"
	"cats-who-rate-back/internal/web/http/httputils"
	"context"
	"net/http"
	"strings"
)

type authCtxKey struct{}

var userIDKey authCtxKey

func Auth(jwt *auth.JWTManager) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			tokenString := extractBearer(r)
			if tokenString == "" {
				httputils.WriteError(w, http.StatusUnauthorized, "unauthorized", "missing token")
				return
			}

			claims, err := jwt.Parse(tokenString)
			if err != nil {
				httputils.WriteError(w, http.StatusUnauthorized, "unauthorized", "invalid token")
				return
			}

			userID, err := claims.UserID()
			if err != nil {
				httputils.WriteError(w, http.StatusUnauthorized, "unauthorized", "invalid token")
				return
			}

			ctx := context.WithValue(r.Context(), userIDKey, userID)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func UserIDFromContext(ctx context.Context) (int, bool) {
	id, ok := ctx.Value(userIDKey).(int)
	return id, ok
}

func extractBearer(r *http.Request) string {
	h := r.Header.Get("Authorization")
	const prefix = "Bearer "
	if !strings.HasPrefix(h, prefix) {
		return ""
	}

	return strings.TrimPrefix(h, prefix)
}
