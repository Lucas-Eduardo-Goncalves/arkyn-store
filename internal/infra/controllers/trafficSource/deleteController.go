package trafficSourceControllers

import (
	"context"
	"net/http"

	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/infra/adapters"
	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/main/middlewares"
)

type deleteUseCase interface {
	Handle(ctx context.Context, tenantId string, trafficSourceId string) error
}

type DeleteController struct {
	deleteUseCase deleteUseCase
}

func NewDeleteController(deleteUseCase deleteUseCase) *DeleteController {
	return &DeleteController{deleteUseCase: deleteUseCase}
}

func (c *DeleteController) Handle(w http.ResponseWriter, r *http.Request) error {
	trafficSourceId := r.PathValue("trafficSourceId")
	tenantId, ok := middlewares.GetTenantId(r)

	if !ok {
		return adapters.NewUnauthorized("invalid tenant id")
	}

	err := c.deleteUseCase.Handle(r.Context(), tenantId, trafficSourceId)

	if err != nil {
		return err
	}

	w.WriteHeader(http.StatusNoContent)

	return nil
}
