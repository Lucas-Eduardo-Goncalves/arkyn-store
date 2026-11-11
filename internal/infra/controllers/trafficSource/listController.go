package trafficSourceControllers

import (
	"context"
	"net/http"

	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/entities"
	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/infra/adapters"
	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/infra/presenters"
	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/main/middlewares"
)

type listUseCase interface {
	Handle(ctx context.Context, tenantId string) ([]*entities.TrafficSource, error)
}

type ListController struct {
	listUseCase listUseCase
}

func NewListController(listUseCase listUseCase) *ListController {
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
