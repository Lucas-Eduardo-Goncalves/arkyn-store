package outgoingHostControllers

import (
	"context"
	"encoding/json"
	"net/http"

	outgoingHostUseCases "github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/app/useCases/outgoingHost"
	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/constants"
	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/entities"
	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/infra/adapters"
	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/infra/presenters"
	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/main/middlewares"
	"github.com/go-playground/validator/v10"
)

type createUseCase interface {
	Handle(ctx context.Context, input *outgoingHostUseCases.CreateInput) (*entities.OutgoingHost, error)
}

type CreateController struct {
	createUseCase createUseCase
}

func NewCreateController(createUseCase createUseCase) *CreateController {
	return &CreateController{createUseCase: createUseCase}
}

type createRequest struct {
	Value    string                         `json:"value" validate:"required"`
	Protocol constants.OutgoingHostProtocol `json:"protocol" validate:"required"`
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

	outgoingHost, err := c.createUseCase.Handle(r.Context(), &outgoingHostUseCases.CreateInput{
		Value:           request.Value,
		Protocol:        request.Protocol,
		TrafficSourceId: trafficSourceId,
		TenantId:        tenantId,
	})

	if err != nil {
		return err
	}

	return adapters.WriteJSON(w, http.StatusCreated, presenters.OutgoingHostFromEntity(outgoingHost))
}
