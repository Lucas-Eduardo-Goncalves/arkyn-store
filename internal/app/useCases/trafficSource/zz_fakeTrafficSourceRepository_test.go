package trafficSourceUseCases_test

import (
	"context"

	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/entities"
	domainErrors "github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/errors"
)

// fakeTrafficSourceRepository is an in-memory implementation that honors the
// same contract as the real repository: every read is scoped by tenant, and
// Update/Delete only touch rows that belong to the entity's tenant.
type fakeTrafficSourceRepository struct {
	data map[string]*entities.TrafficSource

	// contexts records the ctx of every call, so tests can assert it was propagated.
	contexts []context.Context

	forcedFindAllErr      error
	forcedFindByIdErr     error
	forcedFindByDomainErr error
	forcedCreateErr       error
	forcedUpdateErr       error
	forcedDeleteErr       error
}

func newFakeTrafficSourceRepository() *fakeTrafficSourceRepository {
	return &fakeTrafficSourceRepository{data: make(map[string]*entities.TrafficSource)}
}

func (f *fakeTrafficSourceRepository) FindAll(ctx context.Context, tenantId string) ([]*entities.TrafficSource, error) {
	f.contexts = append(f.contexts, ctx)

	if f.forcedFindAllErr != nil {
		return nil, f.forcedFindAllErr
	}

	var result []*entities.TrafficSource

	for _, trafficSource := range f.data {
		if trafficSource.TenantId == tenantId {
			result = append(result, trafficSource)
		}
	}

	return result, nil
}

func (f *fakeTrafficSourceRepository) FindById(ctx context.Context, tenantId string, trafficSourceId string) (*entities.TrafficSource, error) {
	f.contexts = append(f.contexts, ctx)

	if f.forcedFindByIdErr != nil {
		return nil, f.forcedFindByIdErr
	}

	trafficSource, ok := f.data[trafficSourceId]

	if !ok || trafficSource.TenantId != tenantId {
		return nil, nil
	}

	return trafficSource, nil
}

func (f *fakeTrafficSourceRepository) FindByDomain(ctx context.Context, tenantId string, trafficSourceDomain string) (*entities.TrafficSource, error) {
	f.contexts = append(f.contexts, ctx)

	if f.forcedFindByDomainErr != nil {
		return nil, f.forcedFindByDomainErr
	}

	for _, trafficSource := range f.data {
		if trafficSource.TenantId == tenantId && trafficSource.TrafficDomain == trafficSourceDomain {
			return trafficSource, nil
		}
	}

	return nil, nil
}

func (f *fakeTrafficSourceRepository) Create(ctx context.Context, trafficSource *entities.TrafficSource) error {
	f.contexts = append(f.contexts, ctx)

	if f.forcedCreateErr != nil {
		return f.forcedCreateErr
	}

	f.data[trafficSource.ID] = trafficSource
	return nil
}

func (f *fakeTrafficSourceRepository) Update(ctx context.Context, trafficSource *entities.TrafficSource) error {
	f.contexts = append(f.contexts, ctx)

	if f.forcedUpdateErr != nil {
		return f.forcedUpdateErr
	}

	existing, ok := f.data[trafficSource.ID]

	if !ok || existing.TenantId != trafficSource.TenantId {
		return domainErrors.NotFound("traffic source not found")
	}

	f.data[trafficSource.ID] = trafficSource
	return nil
}

func (f *fakeTrafficSourceRepository) Delete(ctx context.Context, trafficSource *entities.TrafficSource) error {
	f.contexts = append(f.contexts, ctx)

	if f.forcedDeleteErr != nil {
		return f.forcedDeleteErr
	}

	existing, ok := f.data[trafficSource.ID]

	if !ok || existing.TenantId != trafficSource.TenantId {
		return domainErrors.NotFound("traffic source not found")
	}

	delete(f.data, trafficSource.ID)
	return nil
}
