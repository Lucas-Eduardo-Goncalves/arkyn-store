package routes

import (
	"net/http"

	trafficSourceRepositories "github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/infra/repositories"
	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/main/contracts"
	trafficSourceFactories "github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/main/factory/trafficSource"
)

func RegisterTrafficSourceRoutes(mux *http.ServeMux) {
	trafficSourceRepository := trafficSourceRepositories.NewInMemoryRepository()

	mux.HandleFunc("GET /traffic-sources", contracts.Adapt(trafficSourceFactories.NewListFactory(trafficSourceRepository)))
	mux.HandleFunc("GET /traffic-sources/{trafficSourceId}", contracts.Adapt(trafficSourceFactories.NewListByIdFactory(trafficSourceRepository)))
	mux.HandleFunc("POST /traffic-sources", contracts.Adapt(trafficSourceFactories.NewCreateFactory(trafficSourceRepository)))
	mux.HandleFunc("DELETE /traffic-sources/{trafficSourceId}", contracts.Adapt(trafficSourceFactories.NewDeleteFactory(trafficSourceRepository)))
	mux.HandleFunc("PUT /traffic-sources/{trafficSourceId}", contracts.Adapt(trafficSourceFactories.NewUpdateFactory(trafficSourceRepository)))
}
