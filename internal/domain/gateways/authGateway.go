package domainGateways

import "context"

type AuthIdentity struct {
	UserId   string
	TenantId string
}

type AuthGateway interface {
	VerifyToken(ctx context.Context, token string) (authIdentity *AuthIdentity, err error)
}
