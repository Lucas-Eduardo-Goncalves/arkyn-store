package trafficSourceControllers

import (
	"encoding/json"
	"net/http"

	trafficSourceUseCases "github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/app/useCases/trafficSource"
	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/entities"
	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/infra/adapters"
	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/main/middlewares"
	"github.com/go-playground/validator/v10"
)

type createUseCase interface {
	Handle(input *trafficSourceUseCases.CreateInput) (*entities.TrafficSource, error)
}

type CreateController struct {
	createUseCase createUseCase
}

func NewCreateController(createUseCase createUseCase) *CreateController {
	return &CreateController{createUseCase: createUseCase}
}

type createRequest struct {
	Name          string `json:"name" validate:"required"`
	TrafficDomain string `json:"trafficDomain" validate:"required"`
}

func (c *CreateController) Handle(w http.ResponseWriter, r *http.Request) error {
	var request createRequest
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

	trafficSource, err := c.createUseCase.Handle(&trafficSourceUseCases.CreateInput{
		Name:          request.Name,
		TrafficDomain: request.TrafficDomain,
		TenantId:      tenantId,
	})

	if err != nil {
		return err
	}

	body, err := json.Marshal(trafficSource.ToResponse())

	if err != nil {
		return err
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	w.Write(body)

	return nil
}
