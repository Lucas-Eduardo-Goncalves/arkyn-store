package trafficSourceUseCases

import (
	"context"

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

func (u *ListByIdUseCase) Handle(ctx context.Context, tenantId string, trafficSourceId string) (*entities.TrafficSource, error) {
	trafficSource, err := u.trafficSourceRepository.FindById(ctx, tenantId, trafficSourceId)

	if err != nil {
		return nil, err
	}

	if trafficSource == nil {
		return nil, domainErrors.NotFound("traffic source not found")
	}

	return trafficSource, nil
}
