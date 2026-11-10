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

type createUseCase interface {
	Handle(input *webhookUseCases.CreateInput) (*entities.Webhook, error)
}

type CreateController struct {
	createUseCase createUseCase
}

func NewCreateController(createUseCase createUseCase) *CreateController {
	return &CreateController{createUseCase: createUseCase}
}

type createRequest struct {
	Level constants.WebhookLevel `json:"level" validate:"required,oneof=FATAL WARNING INFO"`
	Type  constants.WebhookType  `json:"type" validate:"required,oneof=DISCORD EMAIL SMS"`
	Value string                 `json:"value" validate:"required"`
}

func (c *CreateController) Handle(w http.ResponseWriter, r *http.Request) error {
	var request createRequest

	trafficSourceId := r.PathValue("trafficSourceId")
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

	webhook, err := c.createUseCase.Handle(&webhookUseCases.CreateInput{
		Level:           request.Level,
		Type:            request.Type,
		Value:           request.Value,
		TrafficSourceId: trafficSourceId,
		TenantId:        tenantId,
	})

	if err != nil {
		return err
	}

	body, err := json.Marshal(webhook.ToResponse())

	if err != nil {
		return err
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	w.Write(body)

	return nil
}
