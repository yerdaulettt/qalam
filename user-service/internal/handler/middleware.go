package handler

import (
	"context"
	"net/http"
	"slices"
	"strings"

	"user-service/internal/auth"
)

func jwtMiddleware(j *auth.JwtAuth) func(next http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			t := r.Header.Get("Authorization")
			if t == "" {
				httpError(w, errNoToken)
				return
			}

			token := strings.TrimPrefix(t, "Bearer ")

			claims, err := j.ParseToken(token)
			if err != nil {
				httpError(w, err)
				return
			}

			if claims.Type != "access" {
				httpError(w, errToken)
				return
			}

			ctx := context.WithValue(r.Context(), "userId", claims.UserId)
			ctx = context.WithValue(ctx, "role", claims.Role)

			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func roleMiddleware(roles ...string) func(next http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			role, ok := r.Context().Value("role").(string)
			if !ok {
				httpError(w, errRole)
				return
			}

			if !slices.Contains(roles, role) {
				httpError(w, errRole)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}
