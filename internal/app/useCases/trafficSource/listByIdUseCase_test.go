package trafficSourceUseCases_test

import (
	"errors"
	"testing"

	trafficSourceUseCases "github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/app/useCases/trafficSource"
	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/entities"
	domainErrors "github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/errors"
)

func TestListByIdUseCase_Handle_Success(t *testing.T) {
	repository := newFakeTrafficSourceRepository()
	repository.Create(t.Context(), &entities.TrafficSource{ID: "ts-1", TenantId: "tenant-1", Name: "Google Ads"})
	repository.Create(t.Context(), &entities.TrafficSource{ID: "ts-2", TenantId: "tenant-1", Name: "Meta Ads"})

	useCase := trafficSourceUseCases.NewListByIdUseCase(repository)

	result, err := useCase.Handle(t.Context(), "tenant-1", "ts-2")

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if result.ID != "ts-2" {
		t.Errorf("ID = %q, expected %q", result.ID, "ts-2")
	}

	if result.Name != "Meta Ads" {
		t.Errorf("Name = %q, expected %q", result.Name, "Meta Ads")
	}
}

func TestListByIdUseCase_Handle_NotFound(t *testing.T) {
	repository := newFakeTrafficSourceRepository()
	useCase := trafficSourceUseCases.NewListByIdUseCase(repository)

	_, err := useCase.Handle(t.Context(), "tenant-1", "does-not-exist")

	var domainErr *domainErrors.DomainError

	if !errors.As(err, &domainErr) {
		t.Fatalf("expected a domainErrors.DomainError, got %v", err)
	}

	if domainErr.Kind != domainErrors.KindNotFound {
		t.Errorf("Kind = %v, expected %v", domainErr.Kind, domainErrors.KindNotFound)
	}
}

// The traffic source exists, but in another tenant: it must look exactly
// like it doesn't exist.
func TestListByIdUseCase_Handle_OtherTenant(t *testing.T) {
	repository := newFakeTrafficSourceRepository()
	repository.Create(t.Context(), &entities.TrafficSource{ID: "ts-1", TenantId: "tenant-2"})

	useCase := trafficSourceUseCases.NewListByIdUseCase(repository)

	result, err := useCase.Handle(t.Context(), "tenant-1", "ts-1")

	if result != nil {
		t.Errorf("expected nil result, got %v", result)
	}

	var domainErr *domainErrors.DomainError

	if !errors.As(err, &domainErr) {
		t.Fatalf("expected a domainErrors.DomainError, got %v", err)
	}

	if domainErr.Kind != domainErrors.KindNotFound {
		t.Errorf("Kind = %v, expected %v", domainErr.Kind, domainErrors.KindNotFound)
	}
}

func TestListByIdUseCase_Handle_RepositoryFailure(t *testing.T) {
	repository := newFakeTrafficSourceRepository()
	repository.forcedFindByIdErr = errors.New("repository failure")

	useCase := trafficSourceUseCases.NewListByIdUseCase(repository)

	_, err := useCase.Handle(t.Context(), "tenant-1", "ts-1")

	if !errors.Is(err, repository.forcedFindByIdErr) {
		t.Errorf("err = %v, expected %v", err, repository.forcedFindByIdErr)
	}
}

func TestListByIdUseCase_Handle_PropagatesContext(t *testing.T) {
	repository := newFakeTrafficSourceRepository()
	repository.Create(t.Context(), &entities.TrafficSource{ID: "ts-1", TenantId: "tenant-1"})
	repository.contexts = nil

	_, err := trafficSourceUseCases.NewListByIdUseCase(repository).Handle(taggedContext(t), "tenant-1", "ts-1")

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	assertPropagated(t, repository.contexts, 1) // FindById
}
