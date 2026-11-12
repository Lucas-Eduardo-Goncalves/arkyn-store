package outgoingHostControllers

import (
	"context"
	"net/http"

	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/entities"
	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/infra/adapters"
	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/infra/presenters"
	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/main/middlewares"
)

type listByIdUseCase interface {
	Handle(ctx context.Context, tenantId string, outgoingHostId string) (*entities.OutgoingHost, error)
}

type ListByIdController struct {
	listByIdUseCase listByIdUseCase
}

func NewListByIdController(listByIdUseCase listByIdUseCase) *ListByIdController {
	return &ListByIdController{listByIdUseCase: listByIdUseCase}
}

func (c *ListByIdController) Handle(w http.ResponseWriter, r *http.Request) error {
	outgoingHostId := r.PathValue("outgoingHostId")
	tenantId, ok := middlewares.GetTenantId(r)

	if !ok {
		return adapters.NewUnauthorized("invalid tenant id")
	}

	outgoingHost, err := c.listByIdUseCase.Handle(r.Context(), tenantId, outgoingHostId)

	if err != nil {
		return err
	}

	return adapters.WriteJSON(w, http.StatusOK, presenters.OutgoingHostFromEntity(outgoingHost))
}
