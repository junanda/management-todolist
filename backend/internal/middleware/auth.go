package middleware

import (
	"context"
	"net/http"
	"strings"

	"github.com/google/uuid"

	"github.com/squad2/taskflow/internal/domain"
	appjwt "github.com/squad2/taskflow/internal/pkg/jwt"
	"github.com/squad2/taskflow/internal/pkg/response"
)

type ctxKey int

const claimsKey ctxKey = iota

// Authenticator validates the Bearer access token, rejects revoked tokens,
// and stores the verified claims in the request context.
func Authenticator(jwtMgr *appjwt.Manager, sessions domain.SessionStore) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			token, ok := bearerToken(r.Header.Get("Authorization"))
			if !ok {
				unauthorized(w)
				return
			}

			claims, err := jwtMgr.Parse(token)
			if err != nil || claims.Type != appjwt.AccessToken {
				unauthorized(w)
				return
			}

			revoked, err := sessions.IsAccessTokenBlacklisted(r.Context(), claims.ID)
			if err != nil || revoked {
				unauthorized(w)
				return
			}

			ctx := context.WithValue(r.Context(), claimsKey, claims)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// ClaimsFromContext returns the authenticated token claims, if present.
func ClaimsFromContext(ctx context.Context) (*appjwt.Claims, bool) {
	claims, ok := ctx.Value(claimsKey).(*appjwt.Claims)
	return claims, ok
}

// UserIDFromContext returns the authenticated user's id.
func UserIDFromContext(ctx context.Context) (uuid.UUID, bool) {
	claims, ok := ClaimsFromContext(ctx)
	if !ok {
		return uuid.Nil, false
	}
	id, err := uuid.Parse(claims.Subject)
	if err != nil {
		return uuid.Nil, false
	}
	return id, true
}

func bearerToken(header string) (string, bool) {
	const prefix = "Bearer "
	if len(header) <= len(prefix) || !strings.EqualFold(header[:len(prefix)], prefix) {
		return "", false
	}
	return strings.TrimSpace(header[len(prefix):]), true
}

func unauthorized(w http.ResponseWriter) {
	response.Error(w, http.StatusUnauthorized, "UNAUTHORIZED", "authentication required", nil)
}
