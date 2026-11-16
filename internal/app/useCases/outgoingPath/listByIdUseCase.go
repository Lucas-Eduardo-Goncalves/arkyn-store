package outgoingPathUseCases

import (
	"context"

	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/entities"
	domainErrors "github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/errors"
	domainRepositories "github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/repositories"
)

type ListByIdUseCase struct {
	outgoingPathRepository domainRepositories.OutgoingPathRepository
}

func NewListByIdUseCase(outgoingPathRepository domainRepositories.OutgoingPathRepository) *ListByIdUseCase {
	return &ListByIdUseCase{outgoingPathRepository: outgoingPathRepository}
}

func (u *ListByIdUseCase) Handle(ctx context.Context, tenantId string, outgoingPathId string) (*entities.OutgoingPath, error) {
	outgoingPath, err := u.outgoingPathRepository.FindById(ctx, tenantId, outgoingPathId)

	if err != nil {
		return nil, err
	}

	if outgoingPath == nil {
		return nil, domainErrors.NotFound("outgoing path not found")
	}

	return outgoingPath, nil
}
