package outgoingPathControllers

import (
	"net/http"

	outgoingPathUseCases "github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/app/useCases/outgoingPath"
	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/infra/adapters"
	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/main/middlewares"
)

type DeleteController struct {
	deleteUseCase *outgoingPathUseCases.DeleteUseCase
}

func NewDeleteController(deleteUseCase *outgoingPathUseCases.DeleteUseCase) *DeleteController {
	return &DeleteController{deleteUseCase: deleteUseCase}
}

func (c *DeleteController) Handle(w http.ResponseWriter, r *http.Request) error {
	outgoingPathId := r.PathValue("outgoingPathId")
	tenantId, ok := middlewares.GetTenantId(r)

	if !ok {
		return adapters.NewUnauthorized("invalid tenant id")
	}

	err := c.deleteUseCase.Handle(r.Context(), tenantId, outgoingPathId)

	if err != nil {
		return err
	}

	w.WriteHeader(http.StatusNoContent)

	return nil
}
