package trafficSourceUseCases

import (
	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/entities"
	domainErrors "github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/errors"
	domainRepositories "github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/repositories"
)

type ListByIdUseCase struct {
	trafficSourceRepository domainRepositories.TrafficSourceRepository
}

func NewListByIdUseCase(
	trafficSourceRepository domainRepositories.TrafficSourceRepository,
) *ListByIdUseCase {
	return &ListByIdUseCase{
		trafficSourceRepository: trafficSourceRepository,
	}
}

func (u *ListByIdUseCase) Handle(tenantId string, trafficSourceId string) (*entities.TrafficSource, error) {
	trafficSource, err := u.trafficSourceRepository.FindById(tenantId, trafficSourceId)

	if err != nil {
		return nil, err
	}

	if trafficSource == nil {
		return nil, domainErrors.NotFound("traffic source not found")
	}

	return trafficSource, nil
}
