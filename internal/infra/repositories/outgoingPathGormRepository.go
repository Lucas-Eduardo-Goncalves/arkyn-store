package repositories

import (
	"context"
	"errors"

	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/entities"
	domainErrors "github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/errors"
	domainRepositories "github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/repositories"
	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/infra/database/models"
	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/infra/database/scopes"
	"gorm.io/gorm"
)

var _ domainRepositories.OutgoingPathRepository = (*OutgoingPathGormRepository)(nil)

type OutgoingPathGormRepository struct {
	db *gorm.DB
}

func NewOutgoingPathGormRepository(db *gorm.DB) *OutgoingPathGormRepository {
	return &OutgoingPathGormRepository{db: db}
}

func (r *OutgoingPathGormRepository) FindAll(ctx context.Context, tenantId string, outgoingHostId string) ([]*entities.OutgoingPath, error) {
	var outgoingPathModels []models.OutgoingPathModel

	err := r.db.
		WithContext(ctx).
		Scopes(scopes.ByTenant(tenantId)).
		Order("created_at DESC").
		Where("outgoing_host_id = ?", outgoingHostId).
		Find(&outgoingPathModels).Error

	if err != nil {
		return nil, err
	}

	outgoingPaths := make([]*entities.OutgoingPath, 0, len(outgoingPathModels))

	for _, outgoingPathModel := range outgoingPathModels {
		outgoingPaths = append(outgoingPaths, outgoingPathModel.ToEntity())
	}

	return outgoingPaths, nil
}

func (r *OutgoingPathGormRepository) FindById(ctx context.Context, tenantId string, outgoingPathId string) (*entities.OutgoingPath, error) {
	var outgoingPathModel models.OutgoingPathModel

	err := r.db.
		WithContext(ctx).
		Scopes(scopes.ByTenant(tenantId)).
		Where("id = ?", outgoingPathId).
		First(&outgoingPathModel).Error

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}

	if err != nil {
		return nil, err
	}

	return outgoingPathModel.ToEntity(), nil
}

func (r *OutgoingPathGormRepository) FindByValue(ctx context.Context, tenantId string, outgoingHostId string, value string) (*entities.OutgoingPath, error) {
	var outgoingPathModel models.OutgoingPathModel

	err := r.db.
		WithContext(ctx).
		Scopes(scopes.ByTenant(tenantId)).
		Where("outgoing_host_id = ? AND value = ?", outgoingHostId, value).
		First(&outgoingPathModel).Error

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}

	if err != nil {
		return nil, err
	}

	return outgoingPathModel.ToEntity(), nil
}

func (r *OutgoingPathGormRepository) Create(ctx context.Context, outgoingPath *entities.OutgoingPath) error {
	err := r.db.
		WithContext(ctx).
		Create(models.OutgoingPathFromEntity(outgoingPath)).Error

	if errors.Is(err, gorm.ErrDuplicatedKey) {
		return domainErrors.AlreadyExists("there is already an outgoing path for this value")
	}

	return err
}

func (r *OutgoingPathGormRepository) Delete(ctx context.Context, outgoingPath *entities.OutgoingPath) error {
	result := r.db.
		WithContext(ctx).
		Scopes(scopes.ByTenant(outgoingPath.TenantId)).
		Where("id = ?", outgoingPath.ID).
		Delete(&models.OutgoingPathModel{})

	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected == 0 {
		return domainErrors.NotFound("outgoing path not found")
	}

	return nil
}
