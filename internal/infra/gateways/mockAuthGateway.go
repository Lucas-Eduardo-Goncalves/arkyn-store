package gateways

import (
	"context"
	"errors"
	"strings"

	domainGateways "github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/gateways"
)

var _ domainGateways.AuthGateway = (*MockAuthGateway)(nil)

type MockAuthGateway struct{}

func (g *MockAuthGateway) VerifyToken(_ context.Context, token string) (authIdentity *domainGateways.AuthIdentity, err error) {
	if token == "" {
		return nil, errors.New("invalid token")
	}

	userId, tenantId, found := strings.Cut(token, ":")

	if !found {
		tenantId = userId
	}

	return &domainGateways.AuthIdentity{UserId: userId, TenantId: tenantId}, nil
}
