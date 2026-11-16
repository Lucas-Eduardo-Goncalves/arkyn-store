package trafficSourceControllers

import (
	"net/http"

	trafficSourceUseCases "github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/app/useCases/trafficSource"
	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/infra/adapters"
	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/infra/presenters"
	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/main/middlewares"
)

type ListByIdController struct {
	listByIdUseCase *trafficSourceUseCases.ListByIdUseCase
}

func NewListByIdController(listByIdUseCase *trafficSourceUseCases.ListByIdUseCase) *ListByIdController {
	return &ListByIdController{listByIdUseCase: listByIdUseCase}
}

func (c *ListByIdController) Handle(w http.ResponseWriter, r *http.Request) error {
	trafficSourceId := r.PathValue("trafficSourceId")
	tenantId, ok := middlewares.GetTenantId(r)

	if !ok {
		return adapters.NewUnauthorized("invalid tenant id")
	}

	trafficSource, err := c.listByIdUseCase.Handle(r.Context(), tenantId, trafficSourceId)

	if err != nil {
		return err
	}

	return adapters.WriteJSON(w, http.StatusOK, presenters.TrafficSourceFromEntity(trafficSource))
}
