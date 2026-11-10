package domainGateways

type AuthIdentity struct {
	UserId   string
	TenantId string
}

type AuthGateway interface {
	VerifyToken(token string) (authIdentity *AuthIdentity, err error)
}
