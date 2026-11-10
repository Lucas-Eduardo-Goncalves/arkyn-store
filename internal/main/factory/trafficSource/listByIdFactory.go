package trafficSourceFactories

import (
	trafficSourceUseCases "github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/app/useCases/trafficSource"
	domainGateways "github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/gateways"
	domainRepositories "github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/repositories"
	trafficSourceControllers "github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/infra/controllers/trafficSource"
	contracts "github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/main/contracts"
	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/main/middlewares"
)

func NewListByIdFactory(
	trafficSourceRepository domainRepositories.TrafficSourceRepository,
	authGateway domainGateways.AuthGateway,
) contracts.Controller {
	listByIdUseCase := trafficSourceUseCases.NewListByIdUseCase(trafficSourceRepository)
	listByIdController := trafficSourceControllers.NewListByIdController(listByIdUseCase)
	return middlewares.NewAuthMiddleware(authGateway, listByIdController)
}
