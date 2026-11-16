package outgoingPathControllers

import (
	"net/http"

	outgoingPathUseCases "github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/app/useCases/outgoingPath"
	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/infra/adapters"
	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/infra/presenters"
	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/main/middlewares"
)

type ListController struct {
	listUseCase *outgoingPathUseCases.ListUseCase
}

func NewListController(listUseCase *outgoingPathUseCases.ListUseCase) *ListController {
	return &ListController{listUseCase: listUseCase}
}

func (c *ListController) Handle(w http.ResponseWriter, r *http.Request) error {
	outgoingHostId := r.PathValue("outgoingHostId")
	tenantId, ok := middlewares.GetTenantId(r)

	if !ok {
		return adapters.NewUnauthorized("invalid tenant id")
	}

	outgoingPaths, err := c.listUseCase.Handle(r.Context(), tenantId, outgoingHostId)

	if err != nil {
		return err
	}

	return adapters.WriteJSON(w, http.StatusOK, presenters.OutgoingPathsFromEntities(outgoingPaths))
}
