package trafficSourceUseCases

import (
	"context"

	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/entities"
	domainErrors "github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/errors"
	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/providers"
	domainRepositories "github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/repositories"
)

type UpdateUseCase struct {
	trafficSourceRepository domainRepositories.TrafficSourceRepository
	dateGenerator           providers.DateGenerator
}

type UpdateInput struct {
	Name            *string
	TrafficDomain   *string
	TenantId        string
	TrafficSourceId string
}

func NewUpdateUseCase(
	trafficSourceRepository domainRepositories.TrafficSourceRepository,
	dateGenerator providers.DateGenerator,
) *UpdateUseCase {
	return &UpdateUseCase{
		trafficSourceRepository: trafficSourceRepository,
		dateGenerator:           dateGenerator,
	}
}

func (u *UpdateUseCase) Handle(ctx context.Context, input *UpdateInput) (*entities.TrafficSource, error) {
	trafficSource, err := u.trafficSourceRepository.FindById(ctx, input.TenantId, input.TrafficSourceId)

	if err != nil {
		return nil, err
	}

	if trafficSource == nil {
		return nil, domainErrors.NotFound("traffic source not found")
	}

	if input.TrafficDomain != nil && *input.TrafficDomain != trafficSource.TrafficDomain {
		existingByDomain, err := u.trafficSourceRepository.FindByDomain(ctx, input.TenantId, *input.TrafficDomain)

		if err != nil {
			return nil, err
		}

		if existingByDomain != nil {
			return nil, domainErrors.AlreadyExists("there is already a traffic source for this domain")
		}
	}

	trafficSource.Update(
		&entities.UpdateTrafficSourceInput{Name: input.Name, TrafficDomain: input.TrafficDomain},
		u.dateGenerator,
	)

	err = u.trafficSourceRepository.Update(ctx, trafficSource)

	if err != nil {
		return nil, err
	}

	return trafficSource, nil
}
