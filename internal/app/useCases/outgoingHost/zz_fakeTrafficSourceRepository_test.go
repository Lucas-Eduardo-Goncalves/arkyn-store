package outgoingHostUseCases_test

import (
	"context"

	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/entities"
)

// fakeTrafficSourceRepository is a minimal in-memory implementation --
// outgoing host use cases only ever call FindById on it (to load the parent
// traffic source within the tenant), so the other methods are simplified.
// FindById honors the same tenant scoping as the real repository.
type fakeTrafficSourceRepository struct {
	data map[string]*entities.TrafficSource

	// contexts records the ctx of every call, so tests can assert it was propagated.
	contexts []context.Context

	forcedFindByIdErr error
}

func newFakeTrafficSourceRepository() *fakeTrafficSourceRepository {
	return &fakeTrafficSourceRepository{data: make(map[string]*entities.TrafficSource)}
}

func (f *fakeTrafficSourceRepository) FindAll(ctx context.Context, tenantId string) ([]*entities.TrafficSource, error) {
	f.contexts = append(f.contexts, ctx)

	return nil, nil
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

	return nil, nil
}

func (f *fakeTrafficSourceRepository) Create(ctx context.Context, trafficSource *entities.TrafficSource) error {
	f.contexts = append(f.contexts, ctx)

	f.data[trafficSource.ID] = trafficSource
	return nil
}

func (f *fakeTrafficSourceRepository) Update(ctx context.Context, trafficSource *entities.TrafficSource) error {
	f.contexts = append(f.contexts, ctx)

	f.data[trafficSource.ID] = trafficSource
	return nil
}

func (f *fakeTrafficSourceRepository) Delete(ctx context.Context, trafficSource *entities.TrafficSource) error {
	f.contexts = append(f.contexts, ctx)

	delete(f.data, trafficSource.ID)
	return nil
}
