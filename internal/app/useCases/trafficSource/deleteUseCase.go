package trafficSourceUseCases

import (
	"context"

	domainErrors "github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/errors"
	domainRepositories "github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/repositories"
)

type DeleteUseCase struct {
	trafficSourceRepository domainRepositories.TrafficSourceRepository
}

func NewDeleteUseCase(
	trafficSourceRepository domainRepositories.TrafficSourceRepository,
) *DeleteUseCase {
	return &DeleteUseCase{
		trafficSourceRepository: trafficSourceRepository,
	}
}

func (u *DeleteUseCase) Handle(ctx context.Context, tenantId string, trafficSourceId string) error {
	trafficSource, err := u.trafficSourceRepository.FindById(ctx, tenantId, trafficSourceId)

	if err != nil {
		return err
	}

	if trafficSource == nil {
		return domainErrors.NotFound("traffic source not found")
	}

	err = u.trafficSourceRepository.Delete(ctx, trafficSource)

	if err != nil {
		return err
	}

	return nil
}
