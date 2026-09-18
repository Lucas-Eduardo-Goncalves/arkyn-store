package middlewares

import (
	"context"
	"net/http"
	"strings"

	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/gateways"
	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/infra/adapters"
	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/main/contracts"
)

type contextKey int

const userIdContextKey contextKey = iota

func GetUserId(r *http.Request) (string, bool) {
	userId, ok := r.Context().Value(userIdContextKey).(string)
	return userId, ok
}

func extractBearerToken(r *http.Request) (string, bool) {
	header := r.Header.Get("Authorization")

	token, found := strings.CutPrefix(header, "Bearer ")

	if !found || token == "" {
		return "", false
	}

	return token, true
}

type AuthMiddleware struct {
	authGateway gateways.AuthGateway
	next        contracts.Controller
}

func NewAuthMiddleware(authGateway gateways.AuthGateway, next contracts.Controller) *AuthMiddleware {
	return &AuthMiddleware{authGateway: authGateway, next: next}
}

func (m *AuthMiddleware) Handle(w http.ResponseWriter, r *http.Request) error {
	token, ok := extractBearerToken(r)

	if !ok {
		return adapters.NewUnauthorized("Missing or invalid authorization header")
	}

	userId, err := m.authGateway.VerifyToken(token)

	if err != nil {
		return adapters.NewUnauthorized("Invalid or expired token")
	}

	ctx := context.WithValue(r.Context(), userIdContextKey, userId)

	return m.next.Handle(w, r.WithContext(ctx))
}
