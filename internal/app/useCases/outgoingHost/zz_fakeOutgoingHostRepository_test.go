package outgoingHostUseCases_test

import (
	"context"

	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/constants"
	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/entities"
	domainErrors "github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/errors"
)

// fakeOutgoingHostRepository is a real, working, in-memory implementation used
// only in tests. It honors the same contract as the real repository: every
// read is scoped by tenant, (traffic source, protocol, value) is unique, and
// Delete only touches rows that belong to the entity's tenant.
type fakeOutgoingHostRepository struct {
	data map[string]*entities.OutgoingHost

	// contexts records the ctx of every call, so tests can assert it was propagated.
	contexts []context.Context

	// escape hatches: only set when a test needs to simulate a technical
	// failure coming from the repository itself, not a real scenario.
	forcedFindAllErr                error
	forcedFindByIdErr               error
	forcedFindByProtocolAndValueErr error
	forcedCreateErr                 error
	forcedDeleteErr                 error
}

func newFakeOutgoingHostRepository() *fakeOutgoingHostRepository {
	return &fakeOutgoingHostRepository{data: make(map[string]*entities.OutgoingHost)}
}

func (f *fakeOutgoingHostRepository) FindAll(ctx context.Context, tenantId string, trafficSourceId string) ([]*entities.OutgoingHost, error) {
	f.contexts = append(f.contexts, ctx)

	if f.forcedFindAllErr != nil {
		return nil, f.forcedFindAllErr
	}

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

	if f.forcedFindByProtocolAndValueErr != nil {
		return nil, f.forcedFindByProtocolAndValueErr
	}

	for _, outgoingHost := range f.data {
		if outgoingHost.TenantId == tenantId && outgoingHost.TrafficSourceId == trafficSourceId && outgoingHost.Protocol == protocol && outgoingHost.Value == value {
			return outgoingHost, nil
		}
	}

	return nil, nil
}

func (f *fakeOutgoingHostRepository) Create(ctx context.Context, outgoingHost *entities.OutgoingHost) error {
	f.contexts = append(f.contexts, ctx)

	if f.forcedCreateErr != nil {
		return f.forcedCreateErr
	}

	for _, existing := range f.data {
		if existing.TrafficSourceId == outgoingHost.TrafficSourceId && existing.Protocol == outgoingHost.Protocol && existing.Value == outgoingHost.Value {
			return domainErrors.AlreadyExists("there is already an outgoing host for this protocol and value")
		}
	}

	f.data[outgoingHost.ID] = outgoingHost
	return nil
}

func (f *fakeOutgoingHostRepository) Delete(ctx context.Context, outgoingHost *entities.OutgoingHost) error {
	f.contexts = append(f.contexts, ctx)

	if f.forcedDeleteErr != nil {
		return f.forcedDeleteErr
	}

	existing, ok := f.data[outgoingHost.ID]

	if !ok || existing.TenantId != outgoingHost.TenantId {
		return domainErrors.NotFound("outgoing host not found")
	}

	delete(f.data, outgoingHost.ID)
	return nil
}
