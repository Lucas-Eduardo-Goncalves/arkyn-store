package outgoingPathUseCases

import (
	"context"

	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/entities"
	domainErrors "github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/errors"
	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/providers"
	domainRepositories "github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/repositories"
)

type CreateUseCase struct {
	outgoingHostRepository domainRepositories.OutgoingHostRepository
	outgoingPathRepository domainRepositories.OutgoingPathRepository
	uuidGenerator          providers.UuidGenerator
	dateGenerator          providers.DateGenerator
}

type CreateInput struct {
	Value          string
	TenantId       string
	OutgoingHostId string
}

func NewCreateUseCase(
	outgoingHostRepository domainRepositories.OutgoingHostRepository,
	outgoingPathRepository domainRepositories.OutgoingPathRepository,
	uuidGenerator providers.UuidGenerator,
	dateGenerator providers.DateGenerator,
) *CreateUseCase {
	return &CreateUseCase{
		outgoingHostRepository: outgoingHostRepository,
		outgoingPathRepository: outgoingPathRepository,
		uuidGenerator:          uuidGenerator,
		dateGenerator:          dateGenerator,
	}
}

func (u *CreateUseCase) Handle(ctx context.Context, input *CreateInput) (*entities.OutgoingPath, error) {
	outgoingHost, err := u.outgoingHostRepository.FindById(ctx, input.TenantId, input.OutgoingHostId)

	if err != nil {
		return nil, err
	}

	if outgoingHost == nil {
		return nil, domainErrors.NotFound("outgoing host not found")
	}

	outgoingPathValue, err := entities.NormalizeOutgoingPathValue(input.Value)

	if err != nil {
		return nil, err
	}

	alreadyOutgoingPath, err := u.outgoingPathRepository.FindByValue(ctx, outgoingHost.TenantId, outgoingHost.ID, outgoingPathValue)

	if err != nil {
		return nil, err
	}

	if alreadyOutgoingPath != nil {
		return nil, domainErrors.AlreadyExists("there is already an outgoing path for this value")
	}

	outgoingPath, err := entities.NewOutgoingPath(&entities.NewOutgoingPathInput{
		Value:          outgoingPathValue,
		TenantId:       outgoingHost.TenantId,
		OutgoingHostId: outgoingHost.ID,
	}, u.uuidGenerator, u.dateGenerator)

	if err != nil {
		return nil, err
	}

	err = u.outgoingPathRepository.Create(ctx, outgoingPath)

	if err != nil {
		return nil, err
	}

	return outgoingPath, nil
}
