package models

import (
	"time"

	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/constants"
	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/entities"
)

type OutgoingHostModel struct {
	ID              string                         `gorm:"primaryKey"`
	Protocol        constants.OutgoingHostProtocol `gorm:"not null;uniqueIndex:idx_outgoing_hosts_traffic_source_protocol_value,priority:2"`
	Value           string                         `gorm:"not null;uniqueIndex:idx_outgoing_hosts_traffic_source_protocol_value,priority:3"`
	TrafficSourceId string                         `gorm:"not null;uniqueIndex:idx_outgoing_hosts_traffic_source_protocol_value,priority:1"`
	TenantId        string                         `gorm:"not null"`
	CreatedAt       time.Time                      `gorm:"not null;autoCreateTime:false"`
	OutgoingPaths   []OutgoingPathModel            `gorm:"foreignKey:OutgoingHostId;constraint:OnDelete:CASCADE"`
}

func (OutgoingHostModel) TableName() string {
	return "outgoing_hosts"
}

func (m *OutgoingHostModel) ToEntity() *entities.OutgoingHost {
	return entities.RestoreOutgoingHost(&entities.RestoreOutgoingHostInput{
		ID:              m.ID,
		Value:           m.Value,
		Protocol:        m.Protocol,
		TrafficSourceId: m.TrafficSourceId,
		TenantId:        m.TenantId,
		CreatedAt:       m.CreatedAt,
	})
}

func OutgoingHostFromEntity(outgoingHost *entities.OutgoingHost) *OutgoingHostModel {
	return &OutgoingHostModel{
		ID:              outgoingHost.ID,
		Protocol:        outgoingHost.Protocol,
		Value:           outgoingHost.Value,
		TrafficSourceId: outgoingHost.TrafficSourceId,
		TenantId:        outgoingHost.TenantId,
		CreatedAt:       outgoingHost.CreatedAt,
	}
}
