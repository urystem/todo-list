package handler

import (
	"context"
	"net/http"
	"strings"
	"time"
	"todo-list/pkg"
)

type ctxKey string

const userCtxKey ctxKey = "user"

// JWT Middleware
func JWTMiddleware(next http.Handler, ttl time.Duration, secretKey string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		authHeader := r.Header.Get("Authorization")
		if authHeader == "" {
			http.Error(w, "missing authorization header", http.StatusUnauthorized)
			return
		}

		tokenStr := strings.TrimPrefix(authHeader, "Bearer ")
		claims, err := pkg.VerifyJWT(tokenStr, secretKey)
		if err != nil {
			http.Error(w, "invalid token", http.StatusUnauthorized)
			return
		}

		ctx := context.WithValue(r.Context(), userCtxKey, claims.UserName)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
