package outgoingHostUseCases

import (
	"context"

	domainErrors "github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/errors"
	domainRepositories "github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/repositories"
)

type DeleteUseCase struct {
	outgoingHostRepository domainRepositories.OutgoingHostRepository
}

func NewDeleteUseCase(outgoingHostRepository domainRepositories.OutgoingHostRepository) *DeleteUseCase {
	return &DeleteUseCase{outgoingHostRepository: outgoingHostRepository}
}

func (u *DeleteUseCase) Handle(ctx context.Context, tenantId string, outgoingHostId string) error {
	outgoingHost, err := u.outgoingHostRepository.FindById(ctx, tenantId, outgoingHostId)

	if err != nil {
		return err
	}

	if outgoingHost == nil {
		return domainErrors.NotFound("outgoing host not found")
	}

	err = u.outgoingHostRepository.Delete(ctx, outgoingHost)

	if err != nil {
		return err
	}

	return nil
}
