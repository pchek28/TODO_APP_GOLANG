package auth_transport_http

import (
	_ "embed"
	"net/http"
)

//go:embed login.html
var loginPage []byte

// LoginPage отдаёт страницу входа; она встроена в бинарник.
func (h *AuthHTTPHandler) LoginPage(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	_, _ = w.Write(loginPage)
}
