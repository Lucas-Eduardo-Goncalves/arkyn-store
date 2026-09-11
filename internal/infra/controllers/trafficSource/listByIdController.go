package trafficSourceControllers

import (
	"encoding/json"
	"net/http"

	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/entities"
)

type listByIdUseCase interface {
	Handle(trafficSourceId string) (*entities.TrafficSource, error)
}

type ListByIdController struct {
	listByIdUseCase listByIdUseCase
}

func NewListByIdController(listByIdUseCase listByIdUseCase) *ListByIdController {
	return &ListByIdController{listByIdUseCase: listByIdUseCase}
}

func (c *ListByIdController) Handle(w http.ResponseWriter, r *http.Request) error {
	trafficSourceId := r.PathValue("trafficSourceId")
	trafficSource, err := c.listByIdUseCase.Handle(trafficSourceId)

	if err != nil {
		return err
	}

	body, err := json.Marshal(trafficSource.ToResponse())

	if err != nil {
		return err
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write(body)

	return nil
}
