package models

import (
	"time"

	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/entities"
)

type OutgoingPathModel struct {
	ID             string    `gorm:"primaryKey"`
	Value          string    `gorm:"not null;uniqueIndex:idx_outgoing_paths_outgoing_host_value,priority:2"`
	TenantId       string    `gorm:"not null"`
	OutgoingHostId string    `gorm:"not null;uniqueIndex:idx_outgoing_paths_outgoing_host_value,priority:1"`
	CreatedAt      time.Time `gorm:"not null;autoCreateTime:false"`
}

func (OutgoingPathModel) TableName() string {
	return "outgoing_paths"
}

func (m *OutgoingPathModel) ToEntity() *entities.OutgoingPath {
	return entities.RestoreOutgoingPath(&entities.RestoreOutgoingPathInput{
		ID:             m.ID,
		Value:          m.Value,
		TenantId:       m.TenantId,
		OutgoingHostId: m.OutgoingHostId,
		CreatedAt:      m.CreatedAt,
	})
}

func OutgoingPathFromEntity(outgoingPath *entities.OutgoingPath) *OutgoingPathModel {
	return &OutgoingPathModel{
		ID:             outgoingPath.ID,
		Value:          outgoingPath.Value,
		TenantId:       outgoingPath.TenantId,
		OutgoingHostId: outgoingPath.OutgoingHostId,
		CreatedAt:      outgoingPath.CreatedAt,
	}
}
