package routes

import (
	"net/http"

	authGateways "github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/infra/gateways"
	trafficSourceRepositories "github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/infra/repositories"
	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/main/contracts"
	trafficSourceFactories "github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/main/factory/trafficSource"
)

func RegisterTrafficSourceRoutes(mux *http.ServeMux) {
	trafficSourceRepository := trafficSourceRepositories.NewInMemoryRepository()
	authGateway := &authGateways.MockGateway{}

	mux.HandleFunc("GET /traffic-sources", contracts.Adapt(trafficSourceFactories.NewListFactory(trafficSourceRepository, authGateway)))
	mux.HandleFunc("GET /traffic-sources/{trafficSourceId}", contracts.Adapt(trafficSourceFactories.NewListByIdFactory(trafficSourceRepository, authGateway)))
	mux.HandleFunc("POST /traffic-sources", contracts.Adapt(trafficSourceFactories.NewCreateFactory(trafficSourceRepository, authGateway)))
	mux.HandleFunc("DELETE /traffic-sources/{trafficSourceId}", contracts.Adapt(trafficSourceFactories.NewDeleteFactory(trafficSourceRepository, authGateway)))
	mux.HandleFunc("PUT /traffic-sources/{trafficSourceId}", contracts.Adapt(trafficSourceFactories.NewUpdateFactory(trafficSourceRepository, authGateway)))
}
