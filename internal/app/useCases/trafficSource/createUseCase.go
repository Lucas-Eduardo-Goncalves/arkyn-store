package trafficSourceUseCases

import (
	"context"

	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/entities"
	domainErrors "github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/errors"
	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/providers"
	domainRepositories "github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/repositories"
)

type CreateUseCase struct {
	trafficSourceRepository domainRepositories.TrafficSourceRepository
	dateGenerator           providers.DateGenerator
	uuidGenerator           providers.UuidGenerator
}

type CreateInput struct {
	Name          string
	TenantId      string
	TrafficDomain string
}

func NewCreateUseCase(
	trafficSourceRepository domainRepositories.TrafficSourceRepository,
	dateGenerator providers.DateGenerator,
	uuidGenerator providers.UuidGenerator,
) *CreateUseCase {
	return &CreateUseCase{
		trafficSourceRepository: trafficSourceRepository,
		dateGenerator:           dateGenerator,
		uuidGenerator:           uuidGenerator,
	}
}

func (u *CreateUseCase) Handle(ctx context.Context, input *CreateInput) (*entities.TrafficSource, error) {
	trafficSourceByDomain, err := u.trafficSourceRepository.FindByDomain(ctx, input.TenantId, input.TrafficDomain)

	if err != nil {
		return nil, err
	}

	if trafficSourceByDomain != nil {
		return nil, domainErrors.AlreadyExists("there is already a traffic source for this domain")
	}

	trafficSource := entities.NewTrafficSource(
		&entities.NewTrafficSourceInput{Name: input.Name, TenantId: input.TenantId, TrafficDomain: input.TrafficDomain},
		u.uuidGenerator,
		u.dateGenerator,
	)

	err = u.trafficSourceRepository.Create(ctx, trafficSource)

	if err != nil {
		return nil, err
	}

	return trafficSource, nil
}
