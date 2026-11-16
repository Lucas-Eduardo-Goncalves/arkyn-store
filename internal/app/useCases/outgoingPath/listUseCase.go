package outgoingPathUseCases

import (
	"context"

	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/entities"
	domainErrors "github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/errors"
	domainRepositories "github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/repositories"
)

type ListUseCase struct {
	outgoingHostRepository domainRepositories.OutgoingHostRepository
	outgoingPathRepository domainRepositories.OutgoingPathRepository
}

func NewListUseCase(
	outgoingHostRepository domainRepositories.OutgoingHostRepository,
	outgoingPathRepository domainRepositories.OutgoingPathRepository,
) *ListUseCase {
	return &ListUseCase{
		outgoingHostRepository: outgoingHostRepository,
		outgoingPathRepository: outgoingPathRepository,
	}
}

func (u *ListUseCase) Handle(ctx context.Context, tenantId string, outgoingHostId string) ([]*entities.OutgoingPath, error) {
	outgoingHost, err := u.outgoingHostRepository.FindById(ctx, tenantId, outgoingHostId)

	if err != nil {
		return nil, err
	}

	if outgoingHost == nil {
		return nil, domainErrors.NotFound("outgoing host not found")
	}

	outgoingPaths, err := u.outgoingPathRepository.FindAll(ctx, tenantId, outgoingHost.ID)

	if err != nil {
		return nil, err
	}

	return outgoingPaths, nil
}
