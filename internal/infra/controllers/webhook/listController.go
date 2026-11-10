package webhookControllers

import (
	"encoding/json"
	"net/http"

	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/entities"
	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/infra/adapters"
	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/main/middlewares"
)

type listUseCase interface {
	Handle(tenantId string, trafficSourceId string) ([]*entities.Webhook, error)
}

type ListController struct {
	listUseCase listUseCase
}

func NewListController(listUseCase listUseCase) *ListController {
	return &ListController{listUseCase: listUseCase}
}

func (c *ListController) Handle(w http.ResponseWriter, r *http.Request) error {
	trafficSourceId := r.PathValue("trafficSourceId")
	tenantId, ok := middlewares.GetTenantId(r)

	if !ok {
		return adapters.NewUnauthorized("invalid tenant id")
	}

	webhooks, err := c.listUseCase.Handle(tenantId, trafficSourceId)

	if err != nil {
		return err
	}

	responses := make([]*entities.ResponseWebhook, 0, len(webhooks))

	for _, webhook := range webhooks {
		responses = append(responses, webhook.ToResponse())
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
