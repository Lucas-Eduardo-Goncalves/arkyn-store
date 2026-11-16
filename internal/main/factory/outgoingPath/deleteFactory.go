package outgoingPathFactories

import (
	outgoingPathUseCases "github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/app/useCases/outgoingPath"
	domainGateways "github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/gateways"
	domainRepositories "github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/repositories"
	outgoingPathControllers "github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/infra/controllers/outgoingPath"
	contracts "github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/main/contracts"
	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/main/middlewares"
)

func NewDeleteFactory(
	outgoingPathRepository domainRepositories.OutgoingPathRepository,
	authGateway domainGateways.AuthGateway,
) contracts.Controller {
	deleteUseCase := outgoingPathUseCases.NewDeleteUseCase(outgoingPathRepository)
	deleteController := outgoingPathControllers.NewDeleteController(deleteUseCase)

	return middlewares.NewAuthMiddleware(authGateway, deleteController)
}
