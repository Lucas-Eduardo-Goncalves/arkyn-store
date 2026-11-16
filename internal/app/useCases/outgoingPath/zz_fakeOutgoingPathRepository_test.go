package outgoingPathUseCases_test

import (
	"context"

	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/entities"
	domainErrors "github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/errors"
)

// fakeOutgoingPathRepository is a real, working, in-memory implementation used
// only in tests. It honors the same contract as the real repository: every
// read is scoped by tenant, (outgoing host, value) is unique, and Delete only
// touches rows that belong to the entity's tenant.
type fakeOutgoingPathRepository struct {
	data map[string]*entities.OutgoingPath

	// contexts records the ctx of every call, so tests can assert it was propagated.
	contexts []context.Context

	// escape hatches: only set when a test needs to simulate a technical
	// failure coming from the repository itself, not a real scenario.
	forcedFindAllErr     error
	forcedFindByIdErr    error
	forcedFindByValueErr error
	forcedCreateErr      error
	forcedDeleteErr      error
}

func newFakeOutgoingPathRepository() *fakeOutgoingPathRepository {
	return &fakeOutgoingPathRepository{data: make(map[string]*entities.OutgoingPath)}
}

func (f *fakeOutgoingPathRepository) FindAll(ctx context.Context, tenantId string, outgoingHostId string) ([]*entities.OutgoingPath, error) {
	f.contexts = append(f.contexts, ctx)

	if f.forcedFindAllErr != nil {
		return nil, f.forcedFindAllErr
	}

	var result []*entities.OutgoingPath

	for _, outgoingPath := range f.data {
		if outgoingPath.TenantId == tenantId && outgoingPath.OutgoingHostId == outgoingHostId {
			result = append(result, outgoingPath)
		}
	}

	return result, nil
}

func (f *fakeOutgoingPathRepository) FindById(ctx context.Context, tenantId string, outgoingPathId string) (*entities.OutgoingPath, error) {
	f.contexts = append(f.contexts, ctx)

	if f.forcedFindByIdErr != nil {
		return nil, f.forcedFindByIdErr
	}

	outgoingPath, ok := f.data[outgoingPathId]

	if !ok || outgoingPath.TenantId != tenantId {
		return nil, nil
	}

	return outgoingPath, nil
}

func (f *fakeOutgoingPathRepository) FindByValue(ctx context.Context, tenantId string, outgoingHostId string, value string) (*entities.OutgoingPath, error) {
	f.contexts = append(f.contexts, ctx)

	if f.forcedFindByValueErr != nil {
		return nil, f.forcedFindByValueErr
	}

	for _, outgoingPath := range f.data {
		if outgoingPath.TenantId == tenantId && outgoingPath.OutgoingHostId == outgoingHostId && outgoingPath.Value == value {
			return outgoingPath, nil
		}
	}

	return nil, nil
}

func (f *fakeOutgoingPathRepository) Create(ctx context.Context, outgoingPath *entities.OutgoingPath) error {
	f.contexts = append(f.contexts, ctx)

	if f.forcedCreateErr != nil {
		return f.forcedCreateErr
	}

	for _, existing := range f.data {
		if existing.OutgoingHostId == outgoingPath.OutgoingHostId && existing.Value == outgoingPath.Value {
			return domainErrors.AlreadyExists("there is already an outgoing path for this value")
		}
	}

	f.data[outgoingPath.ID] = outgoingPath
	return nil
}

func (f *fakeOutgoingPathRepository) Delete(ctx context.Context, outgoingPath *entities.OutgoingPath) error {
	f.contexts = append(f.contexts, ctx)

	if f.forcedDeleteErr != nil {
		return f.forcedDeleteErr
	}

	existing, ok := f.data[outgoingPath.ID]

	if !ok || existing.TenantId != outgoingPath.TenantId {
		return domainErrors.NotFound("outgoing path not found")
	}

	delete(f.data, outgoingPath.ID)
	return nil
}
