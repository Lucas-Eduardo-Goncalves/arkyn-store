package outgoingHostUseCases

import (
	"context"

	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/entities"
	domainErrors "github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/errors"
	domainRepositories "github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/repositories"
)

type ListUseCase struct {
	trafficSourceRepository domainRepositories.TrafficSourceRepository
	outgoingHostRepository  domainRepositories.OutgoingHostRepository
}

func NewListUseCase(
	trafficSourceRepository domainRepositories.TrafficSourceRepository,
	outgoingHostRepository domainRepositories.OutgoingHostRepository,
) *ListUseCase {
	return &ListUseCase{
		trafficSourceRepository: trafficSourceRepository,
		outgoingHostRepository:  outgoingHostRepository,
	}
}

func (u *ListUseCase) Handle(ctx context.Context, tenantId string, trafficSourceId string) ([]*entities.OutgoingHost, error) {
	trafficSource, err := u.trafficSourceRepository.FindById(ctx, tenantId, trafficSourceId)

	if err != nil {
		return nil, err
	}

	if trafficSource == nil {
		return nil, domainErrors.NotFound("traffic source not found")
	}

	outgoingHosts, err := u.outgoingHostRepository.FindAll(ctx, tenantId, trafficSourceId)

	if err != nil {
		return nil, err
	}

	return outgoingHosts, nil
}
