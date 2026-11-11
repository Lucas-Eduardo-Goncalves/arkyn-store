package webhookUseCases

import (
	"context"

	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/constants"
	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/entities"
	domainErrors "github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/errors"
	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/providers"
	domainRepositories "github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/repositories"
)

type UpdateUseCase struct {
	webhookRepository domainRepositories.WebhookRepository
	dateGenerator     providers.DateGenerator
}

type UpdateInput struct {
	Level     *constants.WebhookLevel
	Type      *constants.WebhookType
	Value     *string
	WebhookId string
	TenantId  string
}

func NewUpdateUseCase(
	webhookRepository domainRepositories.WebhookRepository,
	dateGenerator providers.DateGenerator,
) *UpdateUseCase {
	return &UpdateUseCase{
		webhookRepository: webhookRepository,
		dateGenerator:     dateGenerator,
	}
}

func (u *UpdateUseCase) Handle(ctx context.Context, input *UpdateInput) (*entities.Webhook, error) {
	webhook, err := u.webhookRepository.FindById(ctx, input.TenantId, input.WebhookId)

	if err != nil {
		return nil, err
	}

	if webhook == nil {
		return nil, domainErrors.NotFound("webhook not found")
	}

	newLevel := webhook.Level
	if input.Level != nil {
		newLevel = *input.Level
	}

	newType := webhook.Type
	if input.Type != nil {
		newType = *input.Type
	}

	if newLevel != webhook.Level || newType != webhook.Type {
		webhooks, err := u.webhookRepository.FindByLevel(ctx, input.TenantId, webhook.TrafficSourceId, newLevel)

		if err != nil {
			return nil, err
		}

		for _, mappedWebhook := range webhooks {
			if mappedWebhook.Type == newType && mappedWebhook.ID != webhook.ID {
				return nil, domainErrors.AlreadyExists("webhook already exists for this type")
			}
		}
	}

	err = webhook.Update(
		&entities.UpdateWebhookInput{Level: input.Level, Type: input.Type, Value: input.Value},
		u.dateGenerator,
	)

	if err != nil {
		return nil, err
	}

	err = u.webhookRepository.Update(ctx, webhook)

	if err != nil {
		return nil, err
	}

	return webhook, nil
}
