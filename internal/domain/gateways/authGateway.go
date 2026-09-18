package gateways

type AuthGateway interface {
	VerifyToken(token string) (userId string, err error)
}
