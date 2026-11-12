package outgoingHostFactories

import (
	outgoingHostUseCases "github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/app/useCases/outgoingHost"
	domainGateways "github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/gateways"
	domainRepositories "github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/repositories"
	outgoingHostControllers "github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/infra/controllers/outgoingHost"
	contracts "github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/main/contracts"
	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/main/middlewares"
)

func NewListFactory(
	trafficSourceRepository domainRepositories.TrafficSourceRepository,
	outgoingHostRepository domainRepositories.OutgoingHostRepository,
	authGateway domainGateways.AuthGateway,
) contracts.Controller {
	listUseCase := outgoingHostUseCases.NewListUseCase(trafficSourceRepository, outgoingHostRepository)
	listController := outgoingHostControllers.NewListController(listUseCase)

	return middlewares.NewAuthMiddleware(authGateway, listController)
}
