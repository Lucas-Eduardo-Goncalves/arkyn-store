package routes

import (
	"net/http"

	domainGateways "github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/gateways"
	domainRepositories "github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/repositories"
	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/main/contracts"
	webhookFactories "github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/main/factory/webhook"
)

func RegisterWebhookRoutes(
	mux *http.ServeMux,
	trafficSourceRepository domainRepositories.TrafficSourceRepository,
	webhookRepository domainRepositories.WebhookRepository,
	authGateway domainGateways.AuthGateway,
) {
	mux.HandleFunc("GET /traffic-sources/{trafficSourceId}/webhooks", contracts.Adapt(webhookFactories.NewListFactory(trafficSourceRepository, webhookRepository, authGateway)))
	mux.HandleFunc("POST /traffic-sources/{trafficSourceId}/webhooks", contracts.Adapt(webhookFactories.NewCreateFactory(trafficSourceRepository, webhookRepository, authGateway)))
	mux.HandleFunc("GET /webhooks/{webhookId}", contracts.Adapt(webhookFactories.NewListByIdFactory(webhookRepository, authGateway)))
	mux.HandleFunc("PUT /webhooks/{webhookId}", contracts.Adapt(webhookFactories.NewUpdateFactory(webhookRepository, authGateway)))
	mux.HandleFunc("DELETE /webhooks/{webhookId}", contracts.Adapt(webhookFactories.NewDeleteFactory(webhookRepository, authGateway)))
}
