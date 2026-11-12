package outgoingHostFactories

import (
	outgoingHostUseCases "github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/app/useCases/outgoingHost"
	domainGateways "github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/gateways"
	domainRepositories "github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/repositories"
	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/infra/adapters"
	outgoingHostControllers "github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/infra/controllers/outgoingHost"
	contracts "github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/main/contracts"
	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/main/middlewares"
)

func NewCreateFactory(
	trafficSourceRepository domainRepositories.TrafficSourceRepository,
	outgoingHostRepository domainRepositories.OutgoingHostRepository,
	authGateway domainGateways.AuthGateway,
) contracts.Controller {
	createUseCase := outgoingHostUseCases.NewCreateUseCase(
		trafficSourceRepository,
		outgoingHostRepository,
		&adapters.DateGenerator{},
		&adapters.UuidGenerator{},
	)

	createController := outgoingHostControllers.NewCreateController(createUseCase)
	return middlewares.NewAuthMiddleware(authGateway, createController)
}
