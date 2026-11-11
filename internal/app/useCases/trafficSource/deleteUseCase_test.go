package trafficSourceUseCases_test

import (
	"errors"
	"testing"

	trafficSourceUseCases "github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/app/useCases/trafficSource"
	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/entities"
	domainErrors "github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/errors"
)

func TestDeleteUseCase_Handle_Success(t *testing.T) {
	repository := newFakeTrafficSourceRepository()
	repository.Create(t.Context(), &entities.TrafficSource{ID: "ts-1", TenantId: "tenant-1"})

	useCase := trafficSourceUseCases.NewDeleteUseCase(repository)

	err := useCase.Handle(t.Context(), "tenant-1", "ts-1")

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	deleted, _ := repository.FindById(t.Context(), "tenant-1", "ts-1")

	if deleted != nil {
		t.Error("expected traffic source to be deleted, but it still exists")
	}
}

func TestDeleteUseCase_Handle_NotFound(t *testing.T) {
	repository := newFakeTrafficSourceRepository()
	useCase := trafficSourceUseCases.NewDeleteUseCase(repository)

	err := useCase.Handle(t.Context(), "tenant-1", "does-not-exist")

	var domainErr *domainErrors.DomainError

	if !errors.As(err, &domainErr) {
		t.Fatalf("expected a domainErrors.DomainError, got %v", err)
	}

	if domainErr.Kind != domainErrors.KindNotFound {
		t.Errorf("Kind = %v, expected %v", domainErr.Kind, domainErrors.KindNotFound)
	}
}

// The traffic source exists, but in another tenant: it must look exactly
// like it doesn't exist, and must not be deleted.
func TestDeleteUseCase_Handle_OtherTenant(t *testing.T) {
	repository := newFakeTrafficSourceRepository()
	repository.Create(t.Context(), &entities.TrafficSource{ID: "ts-1", TenantId: "tenant-2"})

	useCase := trafficSourceUseCases.NewDeleteUseCase(repository)

	err := useCase.Handle(t.Context(), "tenant-1", "ts-1")

	var domainErr *domainErrors.DomainError

	if !errors.As(err, &domainErr) {
		t.Fatalf("expected a domainErrors.DomainError, got %v", err)
	}

	if domainErr.Kind != domainErrors.KindNotFound {
		t.Errorf("Kind = %v, expected %v", domainErr.Kind, domainErrors.KindNotFound)
	}

	stillThere, _ := repository.FindById(t.Context(), "tenant-2", "ts-1")

	if stillThere == nil {
		t.Error("expected traffic source to still exist in its own tenant, but it was deleted")
	}
}

func TestDeleteUseCase_Handle_FindByIdFailure(t *testing.T) {
	repository := newFakeTrafficSourceRepository()
	repository.forcedFindByIdErr = errors.New("repository failure")

	useCase := trafficSourceUseCases.NewDeleteUseCase(repository)

	err := useCase.Handle(t.Context(), "tenant-1", "ts-1")

	if !errors.Is(err, repository.forcedFindByIdErr) {
		t.Errorf("err = %v, expected %v", err, repository.forcedFindByIdErr)
	}
}

func TestDeleteUseCase_Handle_DeleteFailure(t *testing.T) {
	repository := newFakeTrafficSourceRepository()
	repository.Create(t.Context(), &entities.TrafficSource{ID: "ts-1", TenantId: "tenant-1"})
	repository.forcedDeleteErr = errors.New("failed to delete")

	useCase := trafficSourceUseCases.NewDeleteUseCase(repository)

	err := useCase.Handle(t.Context(), "tenant-1", "ts-1")

	if !errors.Is(err, repository.forcedDeleteErr) {
		t.Errorf("err = %v, expected %v", err, repository.forcedDeleteErr)
	}
}

func TestDeleteUseCase_Handle_PropagatesContext(t *testing.T) {
	repository := newFakeTrafficSourceRepository()
	repository.Create(t.Context(), &entities.TrafficSource{ID: "ts-1", TenantId: "tenant-1"})
	repository.contexts = nil

	err := trafficSourceUseCases.NewDeleteUseCase(repository).Handle(taggedContext(t), "tenant-1", "ts-1")

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	assertPropagated(t, repository.contexts, 2) // FindById, Delete
}
