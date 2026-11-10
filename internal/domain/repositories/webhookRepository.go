package domainRepositories

import (
	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/constants"
	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/entities"
)

type WebhookRepository interface {
	FindAll(tenantId string, trafficSourceId string) ([]*entities.Webhook, error)
	FindById(tenantId string, webhookId string) (*entities.Webhook, error)
	FindByLevel(tenantId string, trafficSourceId string, webhookLevel constants.WebhookLevel) ([]*entities.Webhook, error)
	Create(webhook *entities.Webhook) error
	Update(webhook *entities.Webhook) error
	Delete(webhook *entities.Webhook) error
}
