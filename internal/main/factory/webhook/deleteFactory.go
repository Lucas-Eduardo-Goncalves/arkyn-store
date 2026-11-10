package webhookFactories

import (
	webhookUseCases "github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/app/useCases/webhook"
	domainGateways "github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/gateways"
	domainRepositories "github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/repositories"
	webhookControllers "github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/infra/controllers/webhook"
	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/main/contracts"
	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/main/middlewares"
)

func NewDeleteFactory(
	webhookRepository domainRepositories.WebhookRepository,
	authGateway domainGateways.AuthGateway,
) contracts.Controller {
	deleteUseCase := webhookUseCases.NewDeleteUseCase(webhookRepository)
	deleteController := webhookControllers.NewDeleteController(deleteUseCase)
	return middlewares.NewAuthMiddleware(authGateway, deleteController)
}
