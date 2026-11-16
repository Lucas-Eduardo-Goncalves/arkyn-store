package models

import (
	"time"

	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/entities"
)

type TrafficSourceModel struct {
	ID            string              `gorm:"primaryKey"`
	Name          string              `gorm:"not null"`
	TrafficDomain string              `gorm:"not null;uniqueIndex:idx_traffic_sources_tenant_domain,priority:2"`
	TenantId      string              `gorm:"not null;uniqueIndex:idx_traffic_sources_tenant_domain,priority:1"`
	CreatedAt     time.Time           `gorm:"not null;autoCreateTime:false"`
	UpdatedAt     time.Time           `gorm:"not null;autoUpdateTime:false"`
	Webhooks      []WebhookModel      `gorm:"foreignKey:TrafficSourceId;constraint:OnDelete:CASCADE"`
	OutgoingHosts []OutgoingHostModel `gorm:"foreignKey:TrafficSourceId;constraint:OnDelete:CASCADE"`
}

func (TrafficSourceModel) TableName() string {
	return "traffic_sources"
}

func (m *TrafficSourceModel) ToEntity() *entities.TrafficSource {
	return entities.RestoreTrafficSource(&entities.RestoreTrafficSourceInput{
		ID:            m.ID,
		Name:          m.Name,
		CreatedAt:     m.CreatedAt,
		UpdatedAt:     m.UpdatedAt,
		TrafficDomain: m.TrafficDomain,
		TenantId:      m.TenantId,
	})
}

func TrafficSourceFromEntity(trafficSource *entities.TrafficSource) *TrafficSourceModel {
	return &TrafficSourceModel{
		ID:            trafficSource.ID,
		Name:          trafficSource.Name,
		TrafficDomain: trafficSource.TrafficDomain,
		TenantId:      trafficSource.TenantId,
		CreatedAt:     trafficSource.CreatedAt,
		UpdatedAt:     trafficSource.UpdatedAt,
	}
}
