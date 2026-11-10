package webhookControllers

import (
	"encoding/json"
	"net/http"

	webhookUseCases "github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/app/useCases/webhook"
	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/constants"
	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/entities"
	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/infra/adapters"
	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/main/middlewares"
	"github.com/go-playground/validator/v10"
)

type updateUseCase interface {
	Handle(input *webhookUseCases.UpdateInput) (*entities.Webhook, error)
}

type UpdateController struct {
	updateUseCase updateUseCase
}

func NewUpdateController(updateUseCase updateUseCase) *UpdateController {
	return &UpdateController{updateUseCase: updateUseCase}
}

type updateRequest struct {
	Level *constants.WebhookLevel `json:"level" validate:"omitempty,oneof=FATAL WARNING INFO"`
	Type  *constants.WebhookType  `json:"type" validate:"omitempty,oneof=DISCORD EMAIL SMS"`
	Value *string                 `json:"value" validate:"omitempty,min=1"`
}

func (c *UpdateController) Handle(w http.ResponseWriter, r *http.Request) error {
	var request updateRequest

	webhookId := r.PathValue("webhookId")
	tenantId, ok := middlewares.GetTenantId(r)

	if !ok {
		return adapters.NewUnauthorized("invalid tenant id")
	}

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&request); err != nil {
		return adapters.NewBadRequest("invalid request body")
	}

	if err := validator.New().Struct(request); err != nil {
		return adapters.NewBadRequest(err.Error())
	}

	trafficSource, err := c.updateUseCase.Handle(&webhookUseCases.UpdateInput{
		Level:     request.Level,
		Type:      request.Type,
		Value:     request.Value,
		WebhookId: webhookId,
		TenantId:  tenantId,
	})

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
