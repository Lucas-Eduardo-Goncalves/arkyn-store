package webhookFactories

import (
	webhookUseCases "github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/app/useCases/webhook"
	domainGateways "github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/gateways"
	domainRepositories "github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/repositories"
	webhookControllers "github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/infra/controllers/webhook"
	contracts "github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/main/contracts"
	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/main/middlewares"
)

func NewListByIdFactory(
	webhookRepository domainRepositories.WebhookRepository,
	authGateway domainGateways.AuthGateway,
) contracts.Controller {
	listByIdUseCase := webhookUseCases.NewListByIdUseCase(webhookRepository)
	listByIdController := webhookControllers.NewListByIdController(listByIdUseCase)
	return middlewares.NewAuthMiddleware(authGateway, listByIdController)
}
