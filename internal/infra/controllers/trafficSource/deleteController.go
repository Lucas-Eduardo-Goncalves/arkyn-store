package trafficSourceControllers

import (
	"net/http"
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
	var userId string = "1"

	err := c.deleteUseCase.Handle(userId, trafficSourceId)

	if err != nil {
		return err
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	return nil
}
