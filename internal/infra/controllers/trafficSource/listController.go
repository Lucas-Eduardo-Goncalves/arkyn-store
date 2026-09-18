package trafficSourceControllers

import (
	"encoding/json"
	"net/http"

	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/entities"
	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/infra/adapters"
	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/main/middlewares"
)

type listUseCase interface {
	Handle(userId string) ([]*entities.TrafficSource, error)
}

type ListController struct {
	listUseCase listUseCase
}

func NewListController(listUseCase listUseCase) *ListController {
	return &ListController{listUseCase: listUseCase}
}

func (c *ListController) Handle(w http.ResponseWriter, r *http.Request) error {
	userId, ok := middlewares.GetUserId(r)

	if !ok {
		return adapters.NewBadRequest("Invalid user ID")
	}

	trafficSources, err := c.listUseCase.Handle(userId)

	if err != nil {
		return err
	}

	responses := make([]*entities.ResponseTrafficSource, len(trafficSources))

	for i, ts := range trafficSources {
		responses[i] = ts.ToResponse()
	}

	body, err := json.Marshal(responses)

	if err != nil {
		return err
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write(body)

	return nil
}
