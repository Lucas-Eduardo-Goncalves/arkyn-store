package outgoingHostControllers

import (
	"net/http"

	outgoingHostUseCases "github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/app/useCases/outgoingHost"
	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/infra/adapters"
	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/infra/presenters"
	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/main/middlewares"
)

type ListByIdController struct {
	listByIdUseCase *outgoingHostUseCases.ListByIdUseCase
}

func NewListByIdController(listByIdUseCase *outgoingHostUseCases.ListByIdUseCase) *ListByIdController {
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
