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

var _ domainRepositories.TrafficSourceRepository = (*TrafficSourceGormRepository)(nil)

type TrafficSourceGormRepository struct {
	db *gorm.DB
}

func NewTrafficSourceGormRepository(db *gorm.DB) *TrafficSourceGormRepository {
	return &TrafficSourceGormRepository{db: db}
}

func (r *TrafficSourceGormRepository) FindAll(ctx context.Context, tenantId string) ([]*entities.TrafficSource, error) {
	var trafficSourceModels []models.TrafficSourceModel

	err := r.db.
		WithContext(ctx).
		Scopes(scopes.ByTenant(tenantId)).
		Order("created_at DESC").
		Find(&trafficSourceModels).Error

	if err != nil {
		return nil, err
	}

	trafficSources := make([]*entities.TrafficSource, 0, len(trafficSourceModels))

	for _, trafficSourceModel := range trafficSourceModels {
		trafficSources = append(trafficSources, trafficSourceModel.ToEntity())
	}

	return trafficSources, nil
}

func (r *TrafficSourceGormRepository) FindById(ctx context.Context, tenantId string, trafficSourceId string) (*entities.TrafficSource, error) {
	var trafficSourceModel models.TrafficSourceModel

	err := r.db.
		WithContext(ctx).
		Scopes(scopes.ByTenant(tenantId)).
		Where("id = ?", trafficSourceId).
		First(&trafficSourceModel).Error

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}

	if err != nil {
		return nil, err
	}

	return trafficSourceModel.ToEntity(), nil
}

func (r *TrafficSourceGormRepository) FindByDomain(ctx context.Context, tenantId string, trafficSourceDomain string) (*entities.TrafficSource, error) {
	var trafficSourceModel models.TrafficSourceModel

	err := r.db.
		WithContext(ctx).
		Scopes(scopes.ByTenant(tenantId)).
		Where("traffic_domain = ?", trafficSourceDomain).
		First(&trafficSourceModel).Error

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}

	if err != nil {
		return nil, err
	}

	return trafficSourceModel.ToEntity(), nil
}

func (r *TrafficSourceGormRepository) Create(ctx context.Context, trafficSource *entities.TrafficSource) error {
	err := r.db.
		WithContext(ctx).
		Create(models.TrafficSourceFromEntity(trafficSource)).Error

	if errors.Is(err, gorm.ErrDuplicatedKey) {
		return domainErrors.AlreadyExists("there is already a traffic source for this domain")
	}

	return err
}

func (r *TrafficSourceGormRepository) Update(ctx context.Context, trafficSource *entities.TrafficSource) error {
	trafficSourceModel := models.TrafficSourceFromEntity(trafficSource)

	result := r.db.
		WithContext(ctx).
		Model(&models.TrafficSourceModel{}).
		Scopes(scopes.ByTenant(trafficSourceModel.TenantId)).
		Where("id = ?", trafficSourceModel.ID).
		Select("*").
		Updates(trafficSourceModel)

	if errors.Is(result.Error, gorm.ErrDuplicatedKey) {
		return domainErrors.AlreadyExists("there is already a traffic source for this domain")
	}

	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected == 0 {
		return domainErrors.NotFound("traffic source not found")
	}

	return nil
}

func (r *TrafficSourceGormRepository) Delete(ctx context.Context, trafficSource *entities.TrafficSource) error {
	result := r.db.
		WithContext(ctx).
		Scopes(scopes.ByTenant(trafficSource.TenantId)).
		Where("id = ?", trafficSource.ID).
		Delete(&models.TrafficSourceModel{})

	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected == 0 {
		return domainErrors.NotFound("traffic source not found")
	}

	return nil
}
