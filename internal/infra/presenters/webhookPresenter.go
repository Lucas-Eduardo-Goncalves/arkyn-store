package presenters

import (
	"time"

	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/constants"
	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/entities"
)

type WebhookResponse struct {
	ID        string                 `json:"id"`
	Level     constants.WebhookLevel `json:"level"`
	Type      constants.WebhookType  `json:"type"`
	Value     string                 `json:"value"`
	CreatedAt time.Time              `json:"createdAt"`
	UpdatedAt time.Time              `json:"updatedAt"`
}

func WebhookFromEntity(webhook *entities.Webhook) *WebhookResponse {
	return &WebhookResponse{
		ID:        webhook.ID,
		Level:     webhook.Level,
		Type:      webhook.Type,
		Value:     webhook.Value,
		CreatedAt: webhook.CreatedAt,
		UpdatedAt: webhook.UpdatedAt,
	}
}

func WebhooksFromEntities(webhooks []*entities.Webhook) []*WebhookResponse {
	responses := make([]*WebhookResponse, 0, len(webhooks))

	for _, webhook := range webhooks {
		responses = append(responses, WebhookFromEntity(webhook))
	}

	return responses
}
