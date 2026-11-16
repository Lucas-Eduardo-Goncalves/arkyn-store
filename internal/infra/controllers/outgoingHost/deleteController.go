package outgoingHostControllers

import (
	"net/http"

	outgoingHostUseCases "github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/app/useCases/outgoingHost"
	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/infra/adapters"
	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/main/middlewares"
)

type DeleteController struct {
	deleteUseCase *outgoingHostUseCases.DeleteUseCase
}

func NewDeleteController(deleteUseCase *outgoingHostUseCases.DeleteUseCase) *DeleteController {
	return &DeleteController{deleteUseCase: deleteUseCase}
}

func (c *DeleteController) Handle(w http.ResponseWriter, r *http.Request) error {
	outgoingHostId := r.PathValue("outgoingHostId")
	tenantId, ok := middlewares.GetTenantId(r)

	if !ok {
		return adapters.NewUnauthorized("invalid tenant id")
	}

	err := c.deleteUseCase.Handle(r.Context(), tenantId, outgoingHostId)

	if err != nil {
		return err
	}

	w.WriteHeader(http.StatusNoContent)

	return nil
}
