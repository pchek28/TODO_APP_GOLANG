package auth_transport_http

import (
	"context"
	"net/http"

	ssov1 "github.com/pchek28/protos/gen/go/sso"
)

// Logout отзывает сессию в sso и удаляет cookies.
func (h *AuthHTTPHandler) Logout(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie(refreshCookie)
	if err == nil && cookie.Value != "" {
		ctx, cancel := context.WithTimeout(r.Context(), callTimeout)
		defer cancel()

		_, err := h.sso.Logout(ctx, &ssov1.LogoutRequest{RefreshToken: cookie.Value})
		if err != nil {
			// Cookies не трогаем: токен не отозван, клиент может повторить.
			writeGRPCError(w, err)
			return
		}
	}

	h.setCookie(w, accessCookie, "", "/", -1)
	h.setCookie(w, refreshCookie, "", "/api/v1/auth", -1)
	w.WriteHeader(http.StatusNoContent)
}
