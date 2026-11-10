package trafficSourceFactories

import (
	trafficSourceUseCases "github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/app/useCases/trafficSource"
	domainGateways "github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/gateways"
	domainRepositories "github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/repositories"
	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/infra/adapters"
	trafficSourceControllers "github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/infra/controllers/trafficSource"
	contracts "github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/main/contracts"
	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/main/middlewares"
)

func NewCreateFactory(
	trafficSourceRepository domainRepositories.TrafficSourceRepository,
	authGateway domainGateways.AuthGateway,
) contracts.Controller {
	createUseCase := trafficSourceUseCases.NewCreateUseCase(
		trafficSourceRepository,
		&adapters.DateGenerator{},
		&adapters.UuidGenerator{},
	)

	createController := trafficSourceControllers.NewCreateController(createUseCase)
	return middlewares.NewAuthMiddleware(authGateway, createController)
}
