package middlewares

import (
	"context"
	"net/http"
	"strings"

	domainGateways "github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/gateways"
	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/infra/adapters"
	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/main/contracts"
)

type contextKey int

const identityContextKey contextKey = iota

func GetIdentity(r *http.Request) (*domainGateways.AuthIdentity, bool) {
	identity, ok := r.Context().Value(identityContextKey).(*domainGateways.AuthIdentity)
	return identity, ok
}

func GetUserId(r *http.Request) (string, bool) {
	identity, ok := GetIdentity(r)

	if !ok {
		return "", false
	}

	return identity.UserId, true
}

func GetTenantId(r *http.Request) (string, bool) {
	identity, ok := GetIdentity(r)

	if !ok {
		return "", false
	}

	return identity.TenantId, true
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
	authGateway domainGateways.AuthGateway
	next        contracts.Controller
}

func NewAuthMiddleware(authGateway domainGateways.AuthGateway, next contracts.Controller) *AuthMiddleware {
	return &AuthMiddleware{authGateway: authGateway, next: next}
}

func (m *AuthMiddleware) Handle(w http.ResponseWriter, r *http.Request) error {
	token, ok := extractBearerToken(r)

	if !ok {
		return adapters.NewUnauthorized("missing or invalid authorization header")
	}

	identity, err := m.authGateway.VerifyToken(r.Context(), token)

	if err != nil || identity == nil || identity.TenantId == "" || identity.UserId == "" {
		return adapters.NewUnauthorized("invalid or expired token")
	}

	ctx := context.WithValue(r.Context(), identityContextKey, identity)

	return m.next.Handle(w, r.WithContext(ctx))
}
