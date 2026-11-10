package webhookControllers

import (
	"encoding/json"
	"net/http"

	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/entities"
	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/infra/adapters"
	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/main/middlewares"
)

type listByIdUseCase interface {
	Handle(tenantId string, webhookId string) (*entities.Webhook, error)
}

type ListByIdController struct {
	listByIdUseCase listByIdUseCase
}

func NewListByIdController(listByIdUseCase listByIdUseCase) *ListByIdController {
	return &ListByIdController{listByIdUseCase: listByIdUseCase}
}

func (c *ListByIdController) Handle(w http.ResponseWriter, r *http.Request) error {
	webhookId := r.PathValue("webhookId")
	tenantId, ok := middlewares.GetTenantId(r)

	if !ok {
		return adapters.NewUnauthorized("invalid tenant id")
	}

	webhook, err := c.listByIdUseCase.Handle(tenantId, webhookId)

	if err != nil {
		return err
	}

	body, err := json.Marshal(webhook.ToResponse())

	if err != nil {
		return err
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write(body)

	return nil
}
