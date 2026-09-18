package trafficSourceFactories

import (
	trafficSourceUseCases "github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/app/useCases/trafficSource"
	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/gateways"
	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/repositories"
	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/infra/adapters"
	trafficSourceControllers "github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/infra/controllers/trafficSource"
	contracts "github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/main/contracts"
	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/main/middlewares"
)

func NewUpdateFactory(
	trafficSourceRepository repositories.TrafficSourceRepository,
	authGateway gateways.AuthGateway,
) contracts.Controller {

	updateUseCase := trafficSourceUseCases.NewUpdateUseCase(trafficSourceRepository, &adapters.DateGenerator{})
	updateController := trafficSourceControllers.NewUpdateController(updateUseCase)

	return middlewares.NewAuthMiddleware(authGateway, updateController)
}
