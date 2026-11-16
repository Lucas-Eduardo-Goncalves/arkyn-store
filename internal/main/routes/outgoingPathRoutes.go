package routes

import (
	"net/http"

	domainGateways "github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/gateways"
	domainRepositories "github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/repositories"
	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/main/contracts"
	outgoingPathFactories "github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/main/factory/outgoingPath"
)

func RegisterOutgoingPathRoutes(
	mux *http.ServeMux,
	outgoingHostRepository domainRepositories.OutgoingHostRepository,
	outgoingPathRepository domainRepositories.OutgoingPathRepository,
	authGateway domainGateways.AuthGateway,
) {
	mux.HandleFunc("GET /outgoing-hosts/{outgoingHostId}/outgoing-paths", contracts.Adapt(outgoingPathFactories.NewListFactory(outgoingHostRepository, outgoingPathRepository, authGateway)))
	mux.HandleFunc("POST /outgoing-hosts/{outgoingHostId}/outgoing-paths", contracts.Adapt(outgoingPathFactories.NewCreateFactory(outgoingHostRepository, outgoingPathRepository, authGateway)))
	mux.HandleFunc("GET /outgoing-paths/{outgoingPathId}", contracts.Adapt(outgoingPathFactories.NewListByIdFactory(outgoingPathRepository, authGateway)))
	mux.HandleFunc("DELETE /outgoing-paths/{outgoingPathId}", contracts.Adapt(outgoingPathFactories.NewDeleteFactory(outgoingPathRepository, authGateway)))
}
