package auth_transport_http

import (
	"context"
	"net/http"

	ssov1 "github.com/pchek28/protos/gen/go/sso"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// Refresh берёт refresh-токен из cookie и ставит новую пару.
func (h *AuthHTTPHandler) Refresh(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie(refreshCookie)
	if err != nil || cookie.Value == "" {
		writeJSON(w, http.StatusUnauthorized, map[string]any{"error": "missing refresh token"})
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), callTimeout)
	defer cancel()

	resp, err := h.sso.Refresh(ctx, &ssov1.RefreshRequest{RefreshToken: cookie.Value})
	if status.Code(err) == codes.Unauthenticated {
		h.setCookie(w, accessCookie, "", "/", -1)
		h.setCookie(w, refreshCookie, "", "/api/v1/auth", -1)
		writeJSON(w, http.StatusUnauthorized, map[string]any{"error": "session expired, log in again"})
		return
	}
	if err != nil {
		writeGRPCError(w, err)
		return
	}

	h.setCookie(w, accessCookie, resp.GetAccessToken(), "/", int(resp.GetExpiresIn()))
	h.setCookie(w, refreshCookie, resp.GetRefreshToken(), "/api/v1/auth", int(h.cfg.RefreshCookieTTL.Seconds()))

	writeJSON(w, http.StatusOK, map[string]any{"expires_in": resp.GetExpiresIn()})
}

// maxAge < 0 удаляет cookie.
func (h *AuthHTTPHandler) setCookie(w http.ResponseWriter, name, value, path string, maxAge int) {
	http.SetCookie(w, &http.Cookie{
		Name:     name,
		Value:    value,
		Path:     path,
		MaxAge:   maxAge,
		HttpOnly: true,
		Secure:   h.cfg.CookieSecure,
		SameSite: http.SameSiteLaxMode,
	})
}
