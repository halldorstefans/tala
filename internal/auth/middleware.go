package auth

import (
	"context"
	"net/http"
	"strings"
)

var jwtSecret string

func SetJWTSecret(secret string) {
	jwtSecret = secret
}

// JWTAuthMiddleware validates JWT and sets user ID in context
func JWTAuthMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if jwtSecret == "" {
			http.Error(w, "Server JWT secret not configured", http.StatusInternalServerError)
			return
		}
		authHeader := r.Header.Get("Authorization")
		if authHeader == "" || !strings.HasPrefix(authHeader, "Bearer ") {
			http.Error(w, "Missing or invalid Authorization header", http.StatusUnauthorized)
			return
		}
		tokenString := strings.TrimPrefix(authHeader, "Bearer ")
		userID, err := ValidateJWT(tokenString, jwtSecret)
		if err != nil {
			http.Error(w, "Invalid or expired token", http.StatusUnauthorized)
			return
		}
		ctx := r.Context()
		ctx = SetUserIDInContext(ctx, userID)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// Context key type and value for user ID
type contextKey string

var userIDKey = contextKey("userID")

// SetUserIDInContext sets user ID in context
func SetUserIDInContext(ctx context.Context, userID string) context.Context {
	return context.WithValue(ctx, userIDKey, userID)
}

// GetUserIDFromContext gets user ID from context
func GetUserIDFromContext(ctx context.Context) (string, bool) {
	userID, ok := ctx.Value(userIDKey).(string)
	return userID, ok
}
