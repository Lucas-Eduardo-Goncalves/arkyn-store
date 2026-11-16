package outgoingPathFactories

import (
	outgoingPathUseCases "github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/app/useCases/outgoingPath"
	domainGateways "github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/gateways"
	domainRepositories "github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/repositories"
	outgoingPathControllers "github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/infra/controllers/outgoingPath"
	contracts "github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/main/contracts"
	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/main/middlewares"
)

func NewListFactory(
	outgoingHostRepository domainRepositories.OutgoingHostRepository,
	outgoingPathRepository domainRepositories.OutgoingPathRepository,
	authGateway domainGateways.AuthGateway,
) contracts.Controller {
	listUseCase := outgoingPathUseCases.NewListUseCase(outgoingHostRepository, outgoingPathRepository)
	listController := outgoingPathControllers.NewListController(listUseCase)

	return middlewares.NewAuthMiddleware(authGateway, listController)
}
