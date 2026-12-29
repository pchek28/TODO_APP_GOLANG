package auth_transport_http

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	core_http_server "github.com/pchek28/TODO_APP_GOLANG/internal/core/transport/http/server"
	ssov1 "github.com/pchek28/protos/gen/go/sso"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

const (
	accessCookie  = "access_token"
	refreshCookie = "refresh_token"
	callTimeout   = 5 * time.Second
	maxBodyBytes  = 1 << 20
)

type AuthHTTPHandler struct {
	sso ssov1.AuthClient
	cfg Config
}

func NewAuthHTTPHandler(sso ssov1.AuthClient, cfg Config) *AuthHTTPHandler {
	return &AuthHTTPHandler{sso: sso, cfg: cfg}
}

func (h *AuthHTTPHandler) Routes() []core_http_server.Route {
	return []core_http_server.Route{
		{
			Method:  http.MethodPost,
			Path:    "/api/v1/auth/register",
			Handler: h.Register,
		},
		{
			Method:  http.MethodPost,
			Path:    "/api/v1/auth/login",
			Handler: h.Login,
		},
		{
			Method:  http.MethodPost,
			Path:    "/api/v1/auth/refresh",
			Handler: h.Refresh,
		},
		{
			Method:  http.MethodPost,
			Path:    "/api/v1/auth/logout",
			Handler: h.Logout,
		},
		{
			Method:  http.MethodGet,
			Path:    "/login",
			Handler: h.LoginPage,
		},
	}
}

type credentials struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (h *AuthHTTPHandler) Register(w http.ResponseWriter, r *http.Request) {
	c, ok := decodeCredentials(w, r)
	if !ok {
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), callTimeout)
	defer cancel()

	resp, err := h.sso.Register(ctx, &ssov1.RegisterRequest{Email: c.Email, Password: c.Password})
	if err != nil {
		writeGRPCError(w, err)
		return
	}

	writeJSON(w, http.StatusCreated, map[string]any{"user_id": resp.GetUserId()})
}

func (h *AuthHTTPHandler) Login(w http.ResponseWriter, r *http.Request) {
	c, ok := decodeCredentials(w, r)
	if !ok {
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), callTimeout)
	defer cancel()

	resp, err := h.sso.Login(ctx, &ssov1.LoginRequest{
		Email:     c.Email,
		Password:  c.Password,
		UserAgent: r.UserAgent(),
	})
	if err != nil {
		writeGRPCError(w, err)
		return
	}

	http.SetCookie(w, &http.Cookie{
		Name:     accessCookie,
		Value:    resp.GetAccessToken(),
		Path:     "/",
		MaxAge:   int(resp.GetExpiresIn()),
		HttpOnly: true,
		Secure:   h.cfg.CookieSecure,
		SameSite: http.SameSiteLaxMode,
	})
	http.SetCookie(w, &http.Cookie{
		Name:     refreshCookie,
		Value:    resp.GetRefreshToken(),
		Path:     "/api/v1/auth",
		MaxAge:   int(h.cfg.RefreshCookieTTL.Seconds()),
		HttpOnly: true,
		Secure:   h.cfg.CookieSecure,
		SameSite: http.SameSiteLaxMode,
	})

	writeJSON(w, http.StatusOK, map[string]any{
		"user_id":    resp.GetUserId(),
		"is_admin":   resp.GetIsAdmin(),
		"expires_in": resp.GetExpiresIn(),
	})
}

func decodeCredentials(w http.ResponseWriter, r *http.Request) (credentials, bool) {
	r.Body = http.MaxBytesReader(w, r.Body, maxBodyBytes)

	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()

	var c credentials
	if err := dec.Decode(&c); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid request body"})
		return c, false
	}
	return c, true
}

func writeGRPCError(w http.ResponseWriter, err error) {
	st, _ := status.FromError(err)

	switch st.Code() {
	case codes.InvalidArgument:
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": st.Message()})
	case codes.AlreadyExists:
		writeJSON(w, http.StatusConflict, map[string]any{"error": "user already exists"})
	case codes.Unauthenticated:
		writeJSON(w, http.StatusUnauthorized, map[string]any{"error": "invalid email or password"})
	case codes.Unavailable, codes.DeadlineExceeded:
		writeJSON(w, http.StatusServiceUnavailable, map[string]any{"error": "authentication service unavailable"})
	default:
		writeJSON(w, http.StatusInternalServerError, map[string]any{"error": "internal error"})
	}
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}
