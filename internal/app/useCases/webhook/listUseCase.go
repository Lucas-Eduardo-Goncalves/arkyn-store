package webhookUseCases

import (
	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/entities"
	domainErrors "github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/errors"
	domainRepositories "github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/repositories"
)

type ListUseCase struct {
	trafficSourceRepository domainRepositories.TrafficSourceRepository
	webhookRepository       domainRepositories.WebhookRepository
}

func NewListUseCase(
	trafficSourceRepository domainRepositories.TrafficSourceRepository,
	webhookRepository domainRepositories.WebhookRepository,
) *ListUseCase {
	return &ListUseCase{
		trafficSourceRepository: trafficSourceRepository,
		webhookRepository:       webhookRepository,
	}
}

func (u *ListUseCase) Handle(tenantId string, trafficSourceId string) ([]*entities.Webhook, error) {
	trafficSource, err := u.trafficSourceRepository.FindById(tenantId, trafficSourceId)

	if err != nil {
		return nil, err
	}

	if trafficSource == nil {
		return nil, domainErrors.NotFound("traffic source not found")
	}

	webhooks, err := u.webhookRepository.FindAll(trafficSource.TenantId, trafficSource.ID)

	if err != nil {
		return nil, err
	}

	return webhooks, nil
}
