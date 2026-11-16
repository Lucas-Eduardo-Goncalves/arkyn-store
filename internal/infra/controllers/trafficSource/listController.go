package trafficSourceControllers

import (
	"net/http"

	trafficSourceUseCases "github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/app/useCases/trafficSource"
	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/infra/adapters"
	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/infra/presenters"
	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/main/middlewares"
)

type ListController struct {
	listUseCase *trafficSourceUseCases.ListUseCase
}

func NewListController(listUseCase *trafficSourceUseCases.ListUseCase) *ListController {
	return &ListController{listUseCase: listUseCase}
}

func (c *ListController) Handle(w http.ResponseWriter, r *http.Request) error {
	tenantId, ok := middlewares.GetTenantId(r)

	if !ok {
		return adapters.NewUnauthorized("invalid tenant id")
	}

	trafficSources, err := c.listUseCase.Handle(r.Context(), tenantId)

	if err != nil {
		return err
	}

	return adapters.WriteJSON(w, http.StatusOK, presenters.TrafficSourcesFromEntities(trafficSources))
}
