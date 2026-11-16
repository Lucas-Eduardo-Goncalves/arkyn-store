package outgoingPathUseCases_test

import (
	"context"

	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/constants"
	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/entities"
	domainErrors "github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/errors"
)

// fakeOutgoingHostRepository is the parent repository for the outgoing path
// use cases: an in-memory implementation whose reads are scoped by tenant.
type fakeOutgoingHostRepository struct {
	data map[string]*entities.OutgoingHost

	// contexts records the ctx of every call, so tests can assert it was propagated.
	contexts []context.Context

	// escape hatch: only set when a test needs to simulate a technical
	// failure coming from the repository itself, not a real scenario.
	forcedFindByIdErr error
}

func newFakeOutgoingHostRepository() *fakeOutgoingHostRepository {
	return &fakeOutgoingHostRepository{data: make(map[string]*entities.OutgoingHost)}
}

func (f *fakeOutgoingHostRepository) FindAll(ctx context.Context, tenantId string, trafficSourceId string) ([]*entities.OutgoingHost, error) {
	f.contexts = append(f.contexts, ctx)

	var result []*entities.OutgoingHost

	for _, outgoingHost := range f.data {
		if outgoingHost.TenantId == tenantId && outgoingHost.TrafficSourceId == trafficSourceId {
			result = append(result, outgoingHost)
		}
	}

	return result, nil
}

func (f *fakeOutgoingHostRepository) FindById(ctx context.Context, tenantId string, outgoingHostId string) (*entities.OutgoingHost, error) {
	f.contexts = append(f.contexts, ctx)

	if f.forcedFindByIdErr != nil {
		return nil, f.forcedFindByIdErr
	}

	outgoingHost, ok := f.data[outgoingHostId]

	if !ok || outgoingHost.TenantId != tenantId {
		return nil, nil
	}

	return outgoingHost, nil
}

func (f *fakeOutgoingHostRepository) FindByProtocolAndValue(ctx context.Context, tenantId string, trafficSourceId string, protocol constants.OutgoingHostProtocol, value string) (*entities.OutgoingHost, error) {
	f.contexts = append(f.contexts, ctx)

	for _, outgoingHost := range f.data {
		if outgoingHost.TenantId == tenantId && outgoingHost.TrafficSourceId == trafficSourceId && outgoingHost.Protocol == protocol && outgoingHost.Value == value {
			return outgoingHost, nil
		}
	}

	return nil, nil
}

func (f *fakeOutgoingHostRepository) Create(ctx context.Context, outgoingHost *entities.OutgoingHost) error {
	f.contexts = append(f.contexts, ctx)
	f.data[outgoingHost.ID] = outgoingHost
	return nil
}

func (f *fakeOutgoingHostRepository) Delete(ctx context.Context, outgoingHost *entities.OutgoingHost) error {
	f.contexts = append(f.contexts, ctx)

	existing, ok := f.data[outgoingHost.ID]

	if !ok || existing.TenantId != outgoingHost.TenantId {
		return domainErrors.NotFound("outgoing host not found")
	}

	delete(f.data, outgoingHost.ID)
	return nil
}
