package trafficSourceControllers

import (
	"net/http"

	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/infra/adapters"
	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/main/middlewares"
)

type deleteUseCase interface {
	Handle(userId string, trafficSourceId string) error
}

type DeleteController struct {
	deleteUseCase deleteUseCase
}

func NewDeleteController(deleteUseCase deleteUseCase) *DeleteController {
	return &DeleteController{deleteUseCase: deleteUseCase}
}

func (c *DeleteController) Handle(w http.ResponseWriter, r *http.Request) error {
	trafficSourceId := r.PathValue("trafficSourceId")
	userId, ok := middlewares.GetUserId(r)

	if !ok {
		return adapters.NewBadRequest("Invalid user ID")
	}

	err := c.deleteUseCase.Handle(userId, trafficSourceId)

	if err != nil {
		return err
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	return nil
}
