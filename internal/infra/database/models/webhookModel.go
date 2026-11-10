package models

import (
	"time"

	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/constants"
	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/entities"
)

type WebhookModel struct {
	ID              string                 `gorm:"primaryKey"`
	Level           constants.WebhookLevel `gorm:"not null"`
	Type            constants.WebhookType  `gorm:"not null"`
	Value           string                 `gorm:"not null"`
	TrafficSourceId string                 `gorm:"not null;index:idx_webhooks_traffic_source_tenant,priority:1"`
	TenantId        string                 `gorm:"not null;index:idx_webhooks_traffic_source_tenant,priority:2"`
	CreatedAt       time.Time              `gorm:"not null;autoCreateTime:false"`
	UpdatedAt       time.Time              `gorm:"not null;autoUpdateTime:false"`
}

func (WebhookModel) TableName() string {
	return "webhooks"
}

func WebhookFromEntity(webhook *entities.Webhook) *WebhookModel {
	return &WebhookModel{
		ID:              webhook.ID,
		Level:           webhook.Level,
		Type:            webhook.Type,
		Value:           webhook.Value,
		TrafficSourceId: webhook.TrafficSourceId,
		TenantId:        webhook.TenantId,
		CreatedAt:       webhook.CreatedAt,
		UpdatedAt:       webhook.UpdatedAt,
	}
}

func (m *WebhookModel) ToEntity() *entities.Webhook {
	return entities.RestoreWebhook(&entities.RestoreWebhookInput{
		ID:              m.ID,
		Level:           m.Level,
		Type:            m.Type,
		Value:           m.Value,
		TrafficSourceId: m.TrafficSourceId,
		TenantId:        m.TenantId,
		CreatedAt:       m.CreatedAt,
		UpdatedAt:       m.UpdatedAt,
	})
}
