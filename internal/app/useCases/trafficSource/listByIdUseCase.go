package trafficSourceUseCases

import (
	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/entities"
	domainErrors "github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/errors"
	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/repositories"
)

type ListByIdUseCase struct {
	trafficSourceRepository repositories.TrafficSourceRepository
}

func NewListByIdUseCase(trafficSourceRepository repositories.TrafficSourceRepository) *ListByIdUseCase {
	return &ListByIdUseCase{trafficSourceRepository: trafficSourceRepository}
}

func (t *ListByIdUseCase) Handle(trafficSourceId string, userId string) (*entities.TrafficSource, error) {
	trafficSource, err := t.trafficSourceRepository.FindById(trafficSourceId)

	if err != nil {
		return nil, err
	}

	if trafficSource == nil {
		return nil, domainErrors.NotFound("Traffic source not found")
	}

	if trafficSource.UserId != userId {
		return nil, domainErrors.Invalid("You aren't traffic source owner")
	}

	return trafficSource, nil
}
