package repositories

import (
	"context"
	"errors"

	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/constants"
	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/entities"
	domainErrors "github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/errors"
	domainRepositories "github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/repositories"
	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/infra/database/models"
	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/infra/database/scopes"
	"gorm.io/gorm"
)

var _ domainRepositories.OutgoingHostRepository = (*OutgoingHostGormRepository)(nil)

type OutgoingHostGormRepository struct {
	db *gorm.DB
}

func NewOutgoingHostGormRepository(db *gorm.DB) *OutgoingHostGormRepository {
	return &OutgoingHostGormRepository{db: db}
}

func (r *OutgoingHostGormRepository) FindAll(ctx context.Context, tenantId string, trafficSourceId string) ([]*entities.OutgoingHost, error) {
	var outgoingHostModels []models.OutgoingHostModel

	err := r.db.
		WithContext(ctx).
		Scopes(scopes.ByTenant(tenantId)).
		Order("created_at DESC").
		Where("traffic_source_id = ?", trafficSourceId).
		Find(&outgoingHostModels).Error

	if err != nil {
		return nil, err
	}

	outgoingHosts := make([]*entities.OutgoingHost, 0, len(outgoingHostModels))

	for _, outgoingHostModel := range outgoingHostModels {
		outgoingHosts = append(outgoingHosts, outgoingHostModel.ToEntity())
	}

	return outgoingHosts, nil
}

func (r *OutgoingHostGormRepository) FindById(ctx context.Context, tenantId string, outgoingHostId string) (*entities.OutgoingHost, error) {
	var outgoingHostModel models.OutgoingHostModel

	err := r.db.
		WithContext(ctx).
		Scopes(scopes.ByTenant(tenantId)).
		Where("id = ?", outgoingHostId).
		First(&outgoingHostModel).Error

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}

	if err != nil {
		return nil, err
	}

	return outgoingHostModel.ToEntity(), nil
}

func (r *OutgoingHostGormRepository) FindByProtocolAndValue(ctx context.Context, tenantId string, trafficSourceId string, protocol constants.OutgoingHostProtocol, value string) (*entities.OutgoingHost, error) {
	var outgoingHostModel models.OutgoingHostModel

	err := r.db.
		WithContext(ctx).
		Scopes(scopes.ByTenant(tenantId)).
		Where("traffic_source_id = ? AND protocol = ? AND value = ?", trafficSourceId, protocol, value).
		First(&outgoingHostModel).Error

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}

	if err != nil {
		return nil, err
	}

	return outgoingHostModel.ToEntity(), nil
}

func (r *OutgoingHostGormRepository) Create(ctx context.Context, outgoingHost *entities.OutgoingHost) error {
	err := r.db.
		WithContext(ctx).
		Create(models.OutgoingHostFromEntity(outgoingHost)).Error

	if errors.Is(err, gorm.ErrDuplicatedKey) {
		return domainErrors.AlreadyExists("there is already an outgoing host for this protocol and value")
	}

	return err
}

func (r *OutgoingHostGormRepository) Delete(ctx context.Context, outgoingHost *entities.OutgoingHost) error {
	result := r.db.
		WithContext(ctx).
		Scopes(scopes.ByTenant(outgoingHost.TenantId)).
		Where("id = ?", outgoingHost.ID).
		Delete(&models.OutgoingHostModel{})

	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected == 0 {
		return domainErrors.NotFound("outgoing host not found")
	}

	return nil
}
