package outgoingPathUseCases

import (
	"context"

	domainErrors "github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/errors"
	domainRepositories "github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/repositories"
)

type DeleteUseCase struct {
	outgoingPathRepository domainRepositories.OutgoingPathRepository
}

func NewDeleteUseCase(outgoingPathRepository domainRepositories.OutgoingPathRepository) *DeleteUseCase {
	return &DeleteUseCase{outgoingPathRepository: outgoingPathRepository}
}

func (u *DeleteUseCase) Handle(ctx context.Context, tenantId string, outgoingPathId string) error {
	outgoingPath, err := u.outgoingPathRepository.FindById(ctx, tenantId, outgoingPathId)

	if err != nil {
		return err
	}

	if outgoingPath == nil {
		return domainErrors.NotFound("outgoing path not found")
	}

	return u.outgoingPathRepository.Delete(ctx, outgoingPath)
}
