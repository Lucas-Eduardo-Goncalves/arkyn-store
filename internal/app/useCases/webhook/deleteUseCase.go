package webhookUseCases

import (
	"context"

	domainErrors "github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/errors"
	domainRepositories "github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/repositories"
)

type DeleteUseCase struct {
	webhookRepository domainRepositories.WebhookRepository
}

func NewDeleteUseCase(webhookRepository domainRepositories.WebhookRepository) *DeleteUseCase {
	return &DeleteUseCase{webhookRepository: webhookRepository}
}

func (u *DeleteUseCase) Handle(ctx context.Context, tenantId string, webhookId string) error {
	webhook, err := u.webhookRepository.FindById(ctx, tenantId, webhookId)

	if err != nil {
		return err
	}

	if webhook == nil {
		return domainErrors.NotFound("webhook not found")
	}

	err = u.webhookRepository.Delete(ctx, webhook)

	if err != nil {
		return err
	}

	return nil
}
