package entities

import (
	"strings"
	"time"

	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/constants"
	domainErrors "github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/errors"
	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/providers"
)

type Webhook struct {
	ID              string
	Level           constants.WebhookLevel
	Type            constants.WebhookType
	Value           string
	TrafficSourceId string
	TenantId        string
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

type RestoreWebhookInput struct {
	ID              string
	Level           constants.WebhookLevel
	Type            constants.WebhookType
	Value           string
	TrafficSourceId string
	TenantId        string
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

type ResponseWebhook struct {
	ID        string                 `json:"id"`
	Level     constants.WebhookLevel `json:"level"`
	Type      constants.WebhookType  `json:"type"`
	Value     string                 `json:"value"`
	CreatedAt time.Time              `json:"createdAt"`
	UpdatedAt time.Time              `json:"updatedAt"`
}

type NewWebhookInput struct {
	Level           constants.WebhookLevel
	Type            constants.WebhookType
	Value           string
	TrafficSourceId string
	TenantId        string
}

type UpdateWebhookInput struct {
	Level *constants.WebhookLevel
	Type  *constants.WebhookType
	Value *string
}

func NewWebhook(
	input *NewWebhookInput,
	uuidGenerator providers.UuidGenerator,
	dateGenerator providers.DateGenerator,
) (*Webhook, error) {
	if !input.Level.IsValid() {
		return nil, domainErrors.Invalid("invalid webhook level")
	}

	if !input.Type.IsValid() {
		return nil, domainErrors.Invalid("invalid webhook type")
	}

	if strings.TrimSpace(input.Value) == "" {
		return nil, domainErrors.Invalid("webhook value is required")
	}

	uuid := uuidGenerator.Generate()
	date := dateGenerator.Now()

	return &Webhook{
		ID:              uuid,
		Level:           input.Level,
		Type:            input.Type,
		Value:           input.Value,
		TrafficSourceId: input.TrafficSourceId,
		TenantId:        input.TenantId,
		CreatedAt:       date,
		UpdatedAt:       date,
	}, nil
}

func RestoreWebhook(input *RestoreWebhookInput) *Webhook {
	return &Webhook{
		ID:              input.ID,
		Level:           input.Level,
		Type:            input.Type,
		Value:           input.Value,
		TrafficSourceId: input.TrafficSourceId,
		TenantId:        input.TenantId,
		CreatedAt:       input.CreatedAt,
		UpdatedAt:       input.UpdatedAt,
	}
}

func (w *Webhook) Update(
	input *UpdateWebhookInput,
	dateGenerator providers.DateGenerator,
) error {
	if input.Level != nil && !input.Level.IsValid() {
		return domainErrors.Invalid("invalid webhook level")
	}

	if input.Type != nil && !input.Type.IsValid() {
		return domainErrors.Invalid("invalid webhook type")
	}

	if input.Value != nil && strings.TrimSpace(*input.Value) == "" {
		return domainErrors.Invalid("webhook value is required")
	}

	date := dateGenerator.Now()

	if input.Value != nil {
		w.Value = *input.Value
		w.UpdatedAt = date
	}

	if input.Type != nil {
		w.Type = *input.Type
		w.UpdatedAt = date
	}

	if input.Level != nil {
		w.Level = *input.Level
		w.UpdatedAt = date
	}

	return nil
}

func (w *Webhook) ToResponse() *ResponseWebhook {
	return &ResponseWebhook{
		ID:        w.ID,
		Level:     w.Level,
		Type:      w.Type,
		Value:     w.Value,
		CreatedAt: w.CreatedAt,
		UpdatedAt: w.UpdatedAt,
	}
}
