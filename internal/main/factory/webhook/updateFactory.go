package webhookFactories

import (
	webhookUseCases "github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/app/useCases/webhook"
	domainGateways "github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/gateways"
	domainRepositories "github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/repositories"
	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/infra/adapters"
	webhookControllers "github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/infra/controllers/webhook"
	contracts "github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/main/contracts"
	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/main/middlewares"
)

func NewUpdateFactory(
	webhookRepository domainRepositories.WebhookRepository,
	authGateway domainGateways.AuthGateway,
) contracts.Controller {
	updateUseCase := webhookUseCases.NewUpdateUseCase(webhookRepository, &adapters.DateGenerator{})
	updateController := webhookControllers.NewUpdateController(updateUseCase)
	return middlewares.NewAuthMiddleware(authGateway, updateController)
}
