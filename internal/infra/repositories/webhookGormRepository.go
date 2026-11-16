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

var _ domainRepositories.WebhookRepository = (*WebhookGormRepository)(nil)

type WebhookGormRepository struct {
	db *gorm.DB
}

func NewWebhookGormRepository(db *gorm.DB) *WebhookGormRepository {
	return &WebhookGormRepository{db: db}
}

func (r *WebhookGormRepository) FindAll(ctx context.Context, tenantId string, trafficSourceId string) ([]*entities.Webhook, error) {
	var webhookModels []models.WebhookModel

	err := r.db.
		WithContext(ctx).
		Scopes(scopes.ByTenant(tenantId)).
		Where("traffic_source_id = ?", trafficSourceId).
		Order("created_at DESC").
		Find(&webhookModels).Error

	if err != nil {
		return nil, err
	}

	webhooks := make([]*entities.Webhook, 0, len(webhookModels))

	for _, webhookModel := range webhookModels {
		webhooks = append(webhooks, webhookModel.ToEntity())
	}

	return webhooks, nil
}

func (r *WebhookGormRepository) FindById(ctx context.Context, tenantId string, webhookId string) (*entities.Webhook, error) {
	var webhookModel models.WebhookModel

	err := r.db.
		WithContext(ctx).
		Scopes(scopes.ByTenant(tenantId)).
		Where("id = ?", webhookId).
		First(&webhookModel).Error

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}

	if err != nil {
		return nil, err
	}

	return webhookModel.ToEntity(), nil
}

func (r *WebhookGormRepository) FindByLevel(ctx context.Context, tenantId string, trafficSourceId string, level constants.WebhookLevel) ([]*entities.Webhook, error) {
	var webhookModels []models.WebhookModel

	err := r.db.
		WithContext(ctx).
		Scopes(scopes.ByTenant(tenantId)).
		Where("traffic_source_id = ? AND level = ?", trafficSourceId, level).
		Order("created_at DESC").
		Find(&webhookModels).Error

	if err != nil {
		return nil, err
	}

	webhooks := make([]*entities.Webhook, 0, len(webhookModels))

	for _, webhookModel := range webhookModels {
		webhooks = append(webhooks, webhookModel.ToEntity())
	}

	return webhooks, nil
}

func (r *WebhookGormRepository) Create(ctx context.Context, webhook *entities.Webhook) error {
	err := r.db.
		WithContext(ctx).
		Create(models.WebhookFromEntity(webhook)).Error

	if errors.Is(err, gorm.ErrDuplicatedKey) {
		return domainErrors.AlreadyExists("webhook already exists for this type")
	}

	return err
}

func (r *WebhookGormRepository) Update(ctx context.Context, webhook *entities.Webhook) error {
	webhookModel := models.WebhookFromEntity(webhook)

	result := r.db.
		WithContext(ctx).
		Model(&models.WebhookModel{}).
		Scopes(scopes.ByTenant(webhook.TenantId)).
		Where("id = ?", webhook.ID).
		Select("*").
		Updates(webhookModel)

	if errors.Is(result.Error, gorm.ErrDuplicatedKey) {
		return domainErrors.AlreadyExists("webhook already exists for this type")
	}

	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected == 0 {
		return domainErrors.NotFound("webhook not found")
	}

	return nil
}

func (r *WebhookGormRepository) Delete(ctx context.Context, webhook *entities.Webhook) error {
	webhookModel := models.WebhookFromEntity(webhook)

	result := r.db.
		WithContext(ctx).
		Scopes(scopes.ByTenant(webhookModel.TenantId)).
		Where("id = ?", webhookModel.ID).
		Delete(&models.WebhookModel{})

	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected == 0 {
		return domainErrors.NotFound("webhook not found")
	}

	return nil
}
