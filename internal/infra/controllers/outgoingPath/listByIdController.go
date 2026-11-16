package outgoingPathControllers

import (
	"net/http"

	outgoingPathUseCases "github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/app/useCases/outgoingPath"
	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/infra/adapters"
	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/infra/presenters"
	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/main/middlewares"
)

type ListByIdController struct {
	listByIdUseCase *outgoingPathUseCases.ListByIdUseCase
}

func NewListByIdController(listByIdUseCase *outgoingPathUseCases.ListByIdUseCase) *ListByIdController {
	return &ListByIdController{listByIdUseCase: listByIdUseCase}
}

func (c *ListByIdController) Handle(w http.ResponseWriter, r *http.Request) error {
	outgoingPathId := r.PathValue("outgoingPathId")
	tenantId, ok := middlewares.GetTenantId(r)

	if !ok {
		return adapters.NewUnauthorized("invalid tenant id")
	}

	outgoingPath, err := c.listByIdUseCase.Handle(r.Context(), tenantId, outgoingPathId)

	if err != nil {
		return err
	}

	return adapters.WriteJSON(w, http.StatusOK, presenters.OutgoingPathFromEntity(outgoingPath))
}
