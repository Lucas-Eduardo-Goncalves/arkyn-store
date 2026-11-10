package webhookFactories

import (
	webhookUseCases "github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/app/useCases/webhook"
	domainGateways "github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/gateways"
	domainRepositories "github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/repositories"
	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/infra/adapters"
	webhookControllers "github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/infra/controllers/webhook"
	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/main/contracts"
	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/main/middlewares"
)

func NewCreateFactory(
	trafficSourceRepository domainRepositories.TrafficSourceRepository,
	webhookRepository domainRepositories.WebhookRepository,
	authGateway domainGateways.AuthGateway,
) contracts.Controller {
	createUseCase := webhookUseCases.NewCreateUseCase(
		trafficSourceRepository,
		webhookRepository,
		&adapters.DateGenerator{},
		&adapters.UuidGenerator{},
	)

	createController := webhookControllers.NewCreateController(createUseCase)
	return middlewares.NewAuthMiddleware(authGateway, createController)
}
