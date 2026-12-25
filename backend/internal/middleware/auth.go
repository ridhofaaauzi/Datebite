package middleware

import (
	"context"
	"net/http"
	"strings"

	"github.com/datebite/backend/internal/platform/httpx"
)

const userIDKey ctxKey = "user_id"

// RequireAuth is a placeholder JWT authentication middleware to be wired with the identity token verifier.
func RequireAuth(verifyToken func(token string) (string, error)) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			authHeader := r.Header.Get("Authorization")
			if !strings.HasPrefix(authHeader, "Bearer ") {
				httpx.WriteError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Token autentikasi diperlukan", nil)
				return
			}

			token := strings.TrimPrefix(authHeader, "Bearer ")
			if verifyToken == nil {
				httpx.WriteError(w, http.StatusNotImplemented, "NOT_IMPLEMENTED", "Auth verifier belum dikonfigurasi", nil)
				return
			}

			userID, err := verifyToken(token)
			if err != nil {
				httpx.WriteError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Token tidak valid atau kedaluwarsa", nil)
				return
			}

			ctx := context.WithValue(r.Context(), userIDKey, userID)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func GetUserID(ctx context.Context) string {
	if v, ok := ctx.Value(userIDKey).(string); ok {
		return v
	}
	return ""
}
