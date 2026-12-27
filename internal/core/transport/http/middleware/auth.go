package core_http_middleware

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"github.com/google/uuid"
	core_auth "github.com/pchek28/TODO_APP_GOLANG/internal/core/auth"
)

type TokenVerifier interface {
	Verify(ctx context.Context, raw string) (core_auth.Identify, error)
}

func Authenticate(verifier TokenVerifier) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			raw := tokenFromRequest(r)
			if raw == "" {
				writeAuthError(w, http.StatusUnauthorized, "missing token")
				return
			}

			id, err := verifier.Verify(r.Context(), raw)
			if err != nil {
				if errors.Is(err, core_auth.ErrUnavailable) {
					writeAuthError(w, http.StatusServiceUnavailable, "authentication temporarily unavaible")
					return
				}
				writeAuthError(w, http.StatusUnauthorized, "invalid token")
				return
			}

			next.ServeHTTP(w, r.WithContext(core_auth.WithIdentify(r.Context(), id)))
		})
	}
}

func RequireAdmin() Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			id, ok := core_auth.FromContext(r.Context())
			if !ok || !id.IsAdmin {
				writeAuthError(w, http.StatusForbidden, "admin only")
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

func RequireSelfOrAdmin(param string) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			id, ok := core_auth.FromContext(r.Context())
			if !ok {
				writeAuthError(w, http.StatusUnauthorized, "missing identify")
				return
			}

			target, err := uuid.Parse(r.PathValue(param))
			if err != nil {
				writeAuthError(w, http.StatusBadRequest, "invalid id")
				return
			}

			if !id.CanAccessUser(target) {
				writeAuthError(w, http.StatusForbidden, "forbidden")
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

func tokenFromRequest(r *http.Request) string {
	if h := r.Header.Get("Authorization"); strings.HasPrefix(h, "Bearer ") {
		return strings.TrimSpace(strings.TrimPrefix(h, "Bearer "))
	}
	if c, err := r.Cookie("access_token"); err == nil {
		return c.Value
	}
	return ""
}

func writeAuthError(w http.ResponseWriter, status int, msg string) {
	w.Header().Set("Content-Type", "application/json")
	if status == http.StatusUnauthorized {
		w.Header().Set("WWW-Authenticate", "Bearer")
	}
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": msg})
}
