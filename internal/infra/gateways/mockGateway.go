package authGateways

import "errors"

type MockGateway struct {
}

func (g *MockGateway) VerifyToken(token string) (userId string, err error) {
	if token == "" {
		return "", errors.New("invalid token")
	}

	return token, nil
}
