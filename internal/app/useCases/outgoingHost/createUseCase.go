package outgoingHostUseCases

import (
	"context"

	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/constants"
	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/entities"
	domainErrors "github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/errors"
	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/providers"
	domainRepositories "github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/repositories"
)

type CreateUseCase struct {
	trafficSourceRepository domainRepositories.TrafficSourceRepository
	outgoingHostRepository  domainRepositories.OutgoingHostRepository
	uuidGenerator           providers.UuidGenerator
	dateGenerator           providers.DateGenerator
}

type CreateInput struct {
	Value           string
	Protocol        constants.OutgoingHostProtocol
	TrafficSourceId string
	TenantId        string
}

func NewCreateUseCase(
	trafficSourceRepository domainRepositories.TrafficSourceRepository,
	outgoingHostRepository domainRepositories.OutgoingHostRepository,
	dateGenerator providers.DateGenerator,
	uuidGenerator providers.UuidGenerator,
) *CreateUseCase {
	return &CreateUseCase{
		trafficSourceRepository: trafficSourceRepository,
		outgoingHostRepository:  outgoingHostRepository,
		uuidGenerator:           uuidGenerator,
		dateGenerator:           dateGenerator,
	}
}

func (u *CreateUseCase) Handle(ctx context.Context, input *CreateInput) (*entities.OutgoingHost, error) {
	trafficSource, err := u.trafficSourceRepository.FindById(ctx, input.TenantId, input.TrafficSourceId)

	if err != nil {
		return nil, err
	}

	if trafficSource == nil {
		return nil, domainErrors.NotFound("traffic source not found")
	}

	outgoingHostValue, err := entities.NormalizeOutgoingHostValue(input.Value)

	if err != nil {
		return nil, err
	}

	alreadyOutgoingHost, err := u.outgoingHostRepository.FindByProtocolAndValue(ctx, input.TenantId, input.TrafficSourceId, input.Protocol, outgoingHostValue)

	if err != nil {
		return nil, err
	}

	if alreadyOutgoingHost != nil {
		return nil, domainErrors.AlreadyExists("there is already an outgoing host for this protocol and value")
	}

	outgoingHost, err := entities.NewOutgoingHost(
		&entities.NewOutgoingHostInput{Value: outgoingHostValue, Protocol: input.Protocol, TrafficSourceId: trafficSource.ID, TenantId: trafficSource.TenantId},
		u.uuidGenerator,
		u.dateGenerator,
	)

	if err != nil {
		return nil, err
	}

	err = u.outgoingHostRepository.Create(ctx, outgoingHost)

	if err != nil {
		return nil, err
	}

	return outgoingHost, nil
}
