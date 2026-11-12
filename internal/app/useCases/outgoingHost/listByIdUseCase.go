package outgoingHostUseCases

import (
	"context"

	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/entities"
	domainErrors "github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/errors"
	domainRepositories "github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/repositories"
)

type ListByIdUseCase struct {
	outgoingHostRepository domainRepositories.OutgoingHostRepository
}

func NewListByIdUseCase(outgoingHostRepository domainRepositories.OutgoingHostRepository) *ListByIdUseCase {
	return &ListByIdUseCase{outgoingHostRepository: outgoingHostRepository}
}

func (u *ListByIdUseCase) Handle(ctx context.Context, tenantId string, outgoingHostId string) (*entities.OutgoingHost, error) {
	outgoingHost, err := u.outgoingHostRepository.FindById(ctx, tenantId, outgoingHostId)

	if err != nil {
		return nil, err
	}

	if outgoingHost == nil {
		return nil, domainErrors.NotFound("outgoing host not found")
	}

	return outgoingHost, nil
}
