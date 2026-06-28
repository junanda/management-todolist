package handler

import (
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"

	mw "github.com/squad2/taskflow/internal/middleware"
	"github.com/squad2/taskflow/internal/pkg/response"
	"github.com/squad2/taskflow/internal/service"
)

const refreshCookieName = "refresh_token"
const refreshCookiePath = "/api/v1/auth"

// AuthHandler exposes authentication endpoints.
type AuthHandler struct {
	auth         *service.AuthService
	cookieSecure bool
}

func NewAuthHandler(auth *service.AuthService, cookieSecure bool) *AuthHandler {
	return &AuthHandler{auth: auth, cookieSecure: cookieSecure}
}

// RegisterRoutes mounts the auth endpoints onto r. The rate limiter guards the
// public endpoints (register/login/refresh); the authenticator guards /me and
// /logout.
func (h *AuthHandler) RegisterRoutes(r chi.Router, authenticator, rateLimiter func(http.Handler) http.Handler) {
	r.Group(func(r chi.Router) {
		if rateLimiter != nil {
			r.Use(rateLimiter)
		}
		r.Post("/register", h.Register)
		r.Post("/login", h.Login)
		r.Post("/refresh", h.Refresh)
	})

	r.Group(func(r chi.Router) {
		r.Use(authenticator)
		r.Post("/logout", h.Logout)
		r.Get("/me", h.Me)
	})
}

type registerRequest struct {
	Email    string `json:"email" validate:"required,email,max=255"`
	Name     string `json:"name" validate:"required,min=1,max=120"`
	Password string `json:"password" validate:"required,min=8,max=72"`
}

type loginRequest struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required"`
}

type authResponse struct {
	User        any       `json:"user"`
	AccessToken string    `json:"access_token"`
	TokenType   string    `json:"token_type"`
	ExpiresAt   time.Time `json:"expires_at"`
}

// Register godoc
// @Summary  Register a new account
// @Tags     auth
// @Accept   json
// @Produce  json
// @Param    request body     registerRequest true "Registration details"
// @Success  201     {object} authResponse
// @Failure  409     {object} response.ErrorBody
// @Failure  422     {object} response.ErrorBody
// @Router   /auth/register [post]
func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	var req registerRequest
	if !decodeAndValidate(w, r, &req) {
		return
	}
	result, err := h.auth.Register(r.Context(), req.Email, req.Name, req.Password)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	h.setRefreshCookie(w, result.Tokens.RefreshToken, result.Tokens.RefreshExpiresAt)
	response.JSON(w, http.StatusCreated, h.authResponse(result))
}

// Login godoc
// @Summary  Log in and receive an access token (sets a refresh cookie)
// @Tags     auth
// @Accept   json
// @Produce  json
// @Param    request body     loginRequest true "Credentials"
// @Success  200     {object} authResponse
// @Failure  401     {object} response.ErrorBody
// @Router   /auth/login [post]
func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req loginRequest
	if !decodeAndValidate(w, r, &req) {
		return
	}
	result, err := h.auth.Login(r.Context(), req.Email, req.Password)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	h.setRefreshCookie(w, result.Tokens.RefreshToken, result.Tokens.RefreshExpiresAt)
	response.JSON(w, http.StatusOK, h.authResponse(result))
}

// Refresh godoc
// @Summary  Rotate the refresh cookie and issue a new access token
// @Tags     auth
// @Produce  json
// @Success  200 {object} authResponse
// @Failure  401 {object} response.ErrorBody
// @Router   /auth/refresh [post]
func (h *AuthHandler) Refresh(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie(refreshCookieName)
	if err != nil || cookie.Value == "" {
		response.Error(w, http.StatusUnauthorized, "INVALID_TOKEN", "missing refresh token", nil)
		return
	}
	result, err := h.auth.Refresh(r.Context(), cookie.Value)
	if err != nil {
		h.clearRefreshCookie(w)
		writeServiceError(w, err)
		return
	}
	h.setRefreshCookie(w, result.Tokens.RefreshToken, result.Tokens.RefreshExpiresAt)
	response.JSON(w, http.StatusOK, h.authResponse(result))
}

// Logout godoc
// @Summary  Revoke the current access token and refresh session
// @Tags     auth
// @Security BearerAuth
// @Success  204
// @Failure  401 {object} response.ErrorBody
// @Router   /auth/logout [post]
func (h *AuthHandler) Logout(w http.ResponseWriter, r *http.Request) {
	claims, ok := mw.ClaimsFromContext(r.Context())
	if !ok {
		response.Error(w, http.StatusUnauthorized, "UNAUTHORIZED", "authentication required", nil)
		return
	}

	var refreshToken string
	if cookie, err := r.Cookie(refreshCookieName); err == nil {
		refreshToken = cookie.Value
	}

	if err := h.auth.Logout(r.Context(), claims.ID, claims.ExpiresAt.Time, refreshToken); err != nil {
		writeServiceError(w, err)
		return
	}
	h.clearRefreshCookie(w)
	w.WriteHeader(http.StatusNoContent)
}

// Me godoc
// @Summary  Get the authenticated user
// @Tags     auth
// @Security BearerAuth
// @Produce  json
// @Success  200 {object} map[string]interface{}
// @Failure  401 {object} response.ErrorBody
// @Router   /auth/me [get]
func (h *AuthHandler) Me(w http.ResponseWriter, r *http.Request) {
	userID, ok := mw.UserIDFromContext(r.Context())
	if !ok {
		response.Error(w, http.StatusUnauthorized, "UNAUTHORIZED", "authentication required", nil)
		return
	}
	user, err := h.auth.GetUser(r.Context(), userID)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	response.JSON(w, http.StatusOK, map[string]any{"user": user})
}

func (h *AuthHandler) authResponse(result service.AuthResult) authResponse {
	return authResponse{
		User:        result.User,
		AccessToken: result.Tokens.AccessToken,
		TokenType:   "Bearer",
		ExpiresAt:   result.Tokens.AccessExpiresAt,
	}
}

func (h *AuthHandler) setRefreshCookie(w http.ResponseWriter, token string, expires time.Time) {
	sameSite := http.SameSiteLaxMode
	if h.cookieSecure {
		sameSite = http.SameSiteNoneMode
	}
	http.SetCookie(w, &http.Cookie{
		Name:     refreshCookieName,
		Value:    token,
		Path:     refreshCookiePath,
		Expires:  expires,
		MaxAge:   int(time.Until(expires).Seconds()),
		HttpOnly: true,
		Secure:   h.cookieSecure,
		SameSite: sameSite,
	})
}

func (h *AuthHandler) clearRefreshCookie(w http.ResponseWriter) {
	sameSite := http.SameSiteLaxMode
	if h.cookieSecure {
		sameSite = http.SameSiteNoneMode
	}
	http.SetCookie(w, &http.Cookie{
		Name:     refreshCookieName,
		Value:    "",
		Path:     refreshCookiePath,
		MaxAge:   -1,
		HttpOnly: true,
		Secure:   h.cookieSecure,
		SameSite: sameSite,
	})
}
