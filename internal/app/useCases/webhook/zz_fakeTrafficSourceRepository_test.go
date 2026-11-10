package webhookUseCases_test

import "github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/entities"

// fakeTrafficSourceRepository is a minimal in-memory implementation --
// webhook use cases only ever call FindById on it (to load the parent traffic
// source within the tenant), so the other methods are simplified. FindById
// honors the same tenant scoping as the real repository.
type fakeTrafficSourceRepository struct {
	data map[string]*entities.TrafficSource

	forcedFindByIdErr error
}

func newFakeTrafficSourceRepository() *fakeTrafficSourceRepository {
	return &fakeTrafficSourceRepository{data: make(map[string]*entities.TrafficSource)}
}

func (f *fakeTrafficSourceRepository) FindAll(tenantId string) ([]*entities.TrafficSource, error) {
	return nil, nil
}

func (f *fakeTrafficSourceRepository) FindById(tenantId string, trafficSourceId string) (*entities.TrafficSource, error) {
	if f.forcedFindByIdErr != nil {
		return nil, f.forcedFindByIdErr
	}

	trafficSource, ok := f.data[trafficSourceId]

	if !ok || trafficSource.TenantId != tenantId {
		return nil, nil
	}

	return trafficSource, nil
}

func (f *fakeTrafficSourceRepository) FindByDomain(tenantId string, trafficSourceDomain string) (*entities.TrafficSource, error) {
	return nil, nil
}

func (f *fakeTrafficSourceRepository) Create(trafficSource *entities.TrafficSource) error {
	f.data[trafficSource.ID] = trafficSource
	return nil
}

func (f *fakeTrafficSourceRepository) Update(trafficSource *entities.TrafficSource) error {
	f.data[trafficSource.ID] = trafficSource
	return nil
}

func (f *fakeTrafficSourceRepository) Delete(trafficSource *entities.TrafficSource) error {
	delete(f.data, trafficSource.ID)
	return nil
}
