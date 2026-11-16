package outgoingPathControllers

import (
	"encoding/json"
	"net/http"

	outgoingPathUseCases "github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/app/useCases/outgoingPath"
	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/infra/adapters"
	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/infra/presenters"
	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/main/middlewares"
	"github.com/go-playground/validator/v10"
)

type CreateController struct {
	createUseCase *outgoingPathUseCases.CreateUseCase
}

func NewCreateController(createUseCase *outgoingPathUseCases.CreateUseCase) *CreateController {
	return &CreateController{createUseCase: createUseCase}
}

type createRequest struct {
	Value string `json:"value" validate:"required"`
}

func (c *CreateController) Handle(w http.ResponseWriter, r *http.Request) error {
	outgoingHostId := r.PathValue("outgoingHostId")
	tenantId, ok := middlewares.GetTenantId(r)

	if !ok {
		return adapters.NewUnauthorized("invalid tenant id")
	}

	var request createRequest

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&request); err != nil {
		return adapters.NewBadRequest("invalid request body")
	}

	if err := validator.New().Struct(request); err != nil {
		return adapters.NewBadRequest(err.Error())
	}

	outgoingPath, err := c.createUseCase.Handle(r.Context(), &outgoingPathUseCases.CreateInput{
		Value:          request.Value,
		TenantId:       tenantId,
		OutgoingHostId: outgoingHostId,
	})

	if err != nil {
		return err
	}

	return adapters.WriteJSON(w, http.StatusCreated, presenters.OutgoingPathFromEntity(outgoingPath))
}
