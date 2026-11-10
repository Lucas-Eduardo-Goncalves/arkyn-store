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

type updateUseCase interface {
	Handle(input *trafficSourceUseCases.UpdateInput) (*entities.TrafficSource, error)
}

type UpdateController struct {
	updateUseCase updateUseCase
}

func NewUpdateController(updateUseCase updateUseCase) *UpdateController {
	return &UpdateController{updateUseCase: updateUseCase}
}

type updateRequest struct {
	Name          *string `json:"name" validate:"omitempty,min=1"`
	TrafficDomain *string `json:"trafficDomain" validate:"omitempty,min=1"`
}

func (c *UpdateController) Handle(w http.ResponseWriter, r *http.Request) error {
	var request updateRequest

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

	trafficSource, err := c.updateUseCase.Handle(&trafficSourceUseCases.UpdateInput{
		Name:            request.Name,
		TrafficDomain:   request.TrafficDomain,
		TenantId:        tenantId,
		TrafficSourceId: trafficSourceId,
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
