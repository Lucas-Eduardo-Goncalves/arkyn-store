package webhookUseCases

import (
	"context"

	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/entities"
	domainErrors "github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/errors"
	domainRepositories "github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/repositories"
)

type ListByIdUseCase struct {
	webhookRepository domainRepositories.WebhookRepository
}

func NewListByIdUseCase(webhookRepository domainRepositories.WebhookRepository) *ListByIdUseCase {
	return &ListByIdUseCase{webhookRepository: webhookRepository}
}

func (u *ListByIdUseCase) Handle(ctx context.Context, tenantId string, webhookId string) (*entities.Webhook, error) {
	webhook, err := u.webhookRepository.FindById(ctx, tenantId, webhookId)

	if err != nil {
		return nil, err
	}

	if webhook == nil {
		return nil, domainErrors.NotFound("webhook not found")
	}

	return webhook, nil
}
