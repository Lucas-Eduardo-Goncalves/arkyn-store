package outgoingPathFactories

import (
	outgoingPathUseCases "github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/app/useCases/outgoingPath"
	domainGateways "github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/gateways"
	domainRepositories "github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/repositories"
	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/infra/adapters"
	outgoingPathControllers "github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/infra/controllers/outgoingPath"
	contracts "github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/main/contracts"
	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/main/middlewares"
)

func NewCreateFactory(
	outgoingHostRepository domainRepositories.OutgoingHostRepository,
	outgoingPathRepository domainRepositories.OutgoingPathRepository,
	authGateway domainGateways.AuthGateway,
) contracts.Controller {
	createUseCase := outgoingPathUseCases.NewCreateUseCase(
		outgoingHostRepository,
		outgoingPathRepository,
		&adapters.UuidGenerator{},
		&adapters.DateGenerator{},
	)

	createController := outgoingPathControllers.NewCreateController(createUseCase)
	return middlewares.NewAuthMiddleware(authGateway, createController)
}
