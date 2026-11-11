package domainRepositories

import (
	"context"

	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/constants"
	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/entities"
)

type WebhookRepository interface {
	FindAll(ctx context.Context, tenantId string, trafficSourceId string) ([]*entities.Webhook, error)
	FindById(ctx context.Context, tenantId string, webhookId string) (*entities.Webhook, error)
	FindByLevel(ctx context.Context, tenantId string, trafficSourceId string, webhookLevel constants.WebhookLevel) ([]*entities.Webhook, error)
	Create(ctx context.Context, webhook *entities.Webhook) error
	Update(ctx context.Context, webhook *entities.Webhook) error
	Delete(ctx context.Context, webhook *entities.Webhook) error
}
