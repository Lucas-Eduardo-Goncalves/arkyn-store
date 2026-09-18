package trafficSourceFactories

import (
	trafficSourceUseCases "github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/app/useCases/trafficSource"
	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/gateways"
	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/repositories"
	trafficSourceControllers "github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/infra/controllers/trafficSource"
	contracts "github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/main/contracts"
	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/main/middlewares"
)

func NewDeleteFactory(
	trafficSourceRepository repositories.TrafficSourceRepository,
	authGateway gateways.AuthGateway,
) contracts.Controller {
	deleteUseCase := trafficSourceUseCases.NewDeleteUseCase(trafficSourceRepository)
	deleteController := trafficSourceControllers.NewDeleteController(deleteUseCase)

	return middlewares.NewAuthMiddleware(authGateway, deleteController)
}
