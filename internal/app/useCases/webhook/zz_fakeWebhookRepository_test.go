package webhookUseCases_test

import (
	"context"

	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/constants"
	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/entities"
	domainErrors "github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/errors"
)

// fakeWebhookRepository is a real, working, in-memory implementation used
// only in tests -- shared by every *_test.go file in this package. It honors
// the same contract as the real repository: every read is scoped by tenant,
// and Update/Delete only touch rows that belong to the entity's tenant.
type fakeWebhookRepository struct {
	data map[string]*entities.Webhook

	// contexts records the ctx of every call, so tests can assert it was propagated.
	contexts []context.Context

	// escape hatches: only set when a test needs to simulate a technical
	// failure coming from the repository itself, not a real scenario.
	forcedFindAllErr     error
	forcedFindByIdErr    error
	forcedFindByLevelErr error
	forcedCreateErr      error
	forcedUpdateErr      error
	forcedDeleteErr      error
}

func newFakeWebhookRepository() *fakeWebhookRepository {
	return &fakeWebhookRepository{data: make(map[string]*entities.Webhook)}
}

func (f *fakeWebhookRepository) FindAll(ctx context.Context, tenantId string, trafficSourceId string) ([]*entities.Webhook, error) {
	f.contexts = append(f.contexts, ctx)

	if f.forcedFindAllErr != nil {
		return nil, f.forcedFindAllErr
	}

	var result []*entities.Webhook

	for _, webhook := range f.data {
		if webhook.TenantId == tenantId && webhook.TrafficSourceId == trafficSourceId {
			result = append(result, webhook)
		}
	}

	return result, nil
}

func (f *fakeWebhookRepository) FindById(ctx context.Context, tenantId string, webhookId string) (*entities.Webhook, error) {
	f.contexts = append(f.contexts, ctx)

	if f.forcedFindByIdErr != nil {
		return nil, f.forcedFindByIdErr
	}

	webhook, ok := f.data[webhookId]

	if !ok || webhook.TenantId != tenantId {
		return nil, nil
	}

	return webhook, nil
}

func (f *fakeWebhookRepository) FindByLevel(ctx context.Context, tenantId string, trafficSourceId string, webhookLevel constants.WebhookLevel) ([]*entities.Webhook, error) {
	f.contexts = append(f.contexts, ctx)

	if f.forcedFindByLevelErr != nil {
		return nil, f.forcedFindByLevelErr
	}

	var result []*entities.Webhook

	for _, webhook := range f.data {
		if webhook.TenantId == tenantId && webhook.TrafficSourceId == trafficSourceId && webhook.Level == webhookLevel {
			result = append(result, webhook)
		}
	}

	return result, nil
}

func (f *fakeWebhookRepository) Create(ctx context.Context, webhook *entities.Webhook) error {
	f.contexts = append(f.contexts, ctx)

	if f.forcedCreateErr != nil {
		return f.forcedCreateErr
	}

	f.data[webhook.ID] = webhook
	return nil
}

func (f *fakeWebhookRepository) Update(ctx context.Context, webhook *entities.Webhook) error {
	f.contexts = append(f.contexts, ctx)

	if f.forcedUpdateErr != nil {
		return f.forcedUpdateErr
	}

	existing, ok := f.data[webhook.ID]

	if !ok || existing.TenantId != webhook.TenantId {
		return domainErrors.NotFound("webhook not found")
	}

	f.data[webhook.ID] = webhook
	return nil
}

func (f *fakeWebhookRepository) Delete(ctx context.Context, webhook *entities.Webhook) error {
	f.contexts = append(f.contexts, ctx)

	if f.forcedDeleteErr != nil {
		return f.forcedDeleteErr
	}

	existing, ok := f.data[webhook.ID]

	if !ok || existing.TenantId != webhook.TenantId {
		return domainErrors.NotFound("webhook not found")
	}

	delete(f.data, webhook.ID)
	return nil
}
