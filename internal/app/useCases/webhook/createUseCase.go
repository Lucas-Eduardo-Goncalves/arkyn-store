package webhookUseCases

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
	webhookRepository       domainRepositories.WebhookRepository
	dateGenerator           providers.DateGenerator
	uuidGenerator           providers.UuidGenerator
}

type CreateInput struct {
	Level           constants.WebhookLevel
	Type            constants.WebhookType
	Value           string
	TenantId        string
	TrafficSourceId string
}

func NewCreateUseCase(
	trafficSourceRepository domainRepositories.TrafficSourceRepository,
	webhookRepository domainRepositories.WebhookRepository,
	dateGenerator providers.DateGenerator,
	uuidGenerator providers.UuidGenerator,
) *CreateUseCase {
	return &CreateUseCase{
		trafficSourceRepository: trafficSourceRepository,
		webhookRepository:       webhookRepository,
		dateGenerator:           dateGenerator,
		uuidGenerator:           uuidGenerator,
	}
}

func (u *CreateUseCase) Handle(ctx context.Context, input *CreateInput) (*entities.Webhook, error) {
	trafficSource, err := u.trafficSourceRepository.FindById(ctx, input.TenantId, input.TrafficSourceId)

	if err != nil {
		return nil, err
	}

	if trafficSource == nil {
		return nil, domainErrors.NotFound("traffic source not found")
	}

	webhooks, err := u.webhookRepository.FindByLevel(ctx, trafficSource.TenantId, trafficSource.ID, input.Level)

	if err != nil {
		return nil, err
	}

	for _, mappedWebhook := range webhooks {
		if mappedWebhook.Type == input.Type {
			return nil, domainErrors.AlreadyExists("webhook already exists for this type")
		}
	}

	webhook, err := entities.NewWebhook(
		&entities.NewWebhookInput{Level: input.Level, Type: input.Type, Value: input.Value, TrafficSourceId: trafficSource.ID, TenantId: trafficSource.TenantId},
		u.uuidGenerator,
		u.dateGenerator,
	)

	if err != nil {
		return nil, err
	}

	err = u.webhookRepository.Create(ctx, webhook)

	if err != nil {
		return nil, err
	}

	return webhook, nil
}
