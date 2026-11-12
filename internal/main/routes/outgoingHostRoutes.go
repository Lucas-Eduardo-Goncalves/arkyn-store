package routes

import (
	"net/http"

	domainGateways "github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/gateways"
	domainRepositories "github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/repositories"
	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/main/contracts"
	outgoingHostFactories "github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/main/factory/outgoingHost"
)

func RegisterOutgoingHostRoutes(
	mux *http.ServeMux,
	trafficSourceRepository domainRepositories.TrafficSourceRepository,
	outgoingHostRepository domainRepositories.OutgoingHostRepository,
	authGateway domainGateways.AuthGateway,
) {
	mux.HandleFunc("GET /traffic-sources/{trafficSourceId}/outgoing-hosts", contracts.Adapt(outgoingHostFactories.NewListFactory(trafficSourceRepository, outgoingHostRepository, authGateway)))
	mux.HandleFunc("POST /traffic-sources/{trafficSourceId}/outgoing-hosts", contracts.Adapt(outgoingHostFactories.NewCreateFactory(trafficSourceRepository, outgoingHostRepository, authGateway)))
	mux.HandleFunc("GET /outgoing-hosts/{outgoingHostId}", contracts.Adapt(outgoingHostFactories.NewListByIdFactory(outgoingHostRepository, authGateway)))
	mux.HandleFunc("DELETE /outgoing-hosts/{outgoingHostId}", contracts.Adapt(outgoingHostFactories.NewDeleteFactory(outgoingHostRepository, authGateway)))
}
