package trafficSourceUseCases_test

import (
	"errors"
	"testing"
	"time"

	trafficSourceUseCases "github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/app/useCases/trafficSource"
	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/entities"
	domainErrors "github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/errors"
)

func TestUpdateUseCase_Handle_Success(t *testing.T) {
	repository := newFakeTrafficSourceRepository()
	originalUpdatedAt := time.Date(2023, 1, 1, 12, 0, 0, 0, time.UTC)
	repository.Create(t.Context(), &entities.TrafficSource{
		ID:            "ts-1",
		TenantId:      "tenant-1",
		Name:          "Old Name",
		TrafficDomain: "old-domain.com",
		UpdatedAt:     originalUpdatedAt,
	})

	fakeNow := time.Date(2024, 1, 1, 12, 0, 0, 0, time.UTC)
	newName := "New Name"

	useCase := trafficSourceUseCases.NewUpdateUseCase(repository, fakeDateGenerator{now: fakeNow})

	result, err := useCase.Handle(t.Context(), &trafficSourceUseCases.UpdateInput{
		Name:            &newName,
		TenantId:        "tenant-1",
		TrafficSourceId: "ts-1",
	})

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if result.Name != newName {
		t.Errorf("Name = %q, expected %q", result.Name, newName)
	}

	if result.TrafficDomain != "old-domain.com" {
		t.Errorf("TrafficDomain = %q, expected %q (should stay unchanged)", result.TrafficDomain, "old-domain.com")
	}

	if result.TenantId != "tenant-1" {
		t.Errorf("TenantId = %q, expected %q (should never change)", result.TenantId, "tenant-1")
	}

	if !result.UpdatedAt.Equal(fakeNow) {
		t.Errorf("UpdatedAt = %v, expected %v", result.UpdatedAt, fakeNow)
	}

	persisted, _ := repository.FindById(t.Context(), "tenant-1", "ts-1")

	if persisted.Name != newName {
		t.Errorf("persisted Name = %q, expected %q", persisted.Name, newName)
	}
}

func TestUpdateUseCase_Handle_NotFound(t *testing.T) {
	repository := newFakeTrafficSourceRepository()
	useCase := trafficSourceUseCases.NewUpdateUseCase(repository, fakeDateGenerator{now: time.Now()})

	newName := "New Name"

	_, err := useCase.Handle(t.Context(), &trafficSourceUseCases.UpdateInput{
		Name:            &newName,
		TenantId:        "tenant-1",
		TrafficSourceId: "does-not-exist",
	})

	var domainErr *domainErrors.DomainError

	if !errors.As(err, &domainErr) {
		t.Fatalf("expected a domainErrors.DomainError, got %v", err)
	}

	if domainErr.Kind != domainErrors.KindNotFound {
		t.Errorf("Kind = %v, expected %v", domainErr.Kind, domainErrors.KindNotFound)
	}
}

// The traffic source exists, but in another tenant: it must look exactly
// like it doesn't exist, and must not be changed.
func TestUpdateUseCase_Handle_OtherTenant(t *testing.T) {
	repository := newFakeTrafficSourceRepository()
	repository.Create(t.Context(), &entities.TrafficSource{ID: "ts-1", TenantId: "tenant-2", Name: "Old Name"})

	useCase := trafficSourceUseCases.NewUpdateUseCase(repository, fakeDateGenerator{now: time.Now()})

	newName := "New Name"

	_, err := useCase.Handle(t.Context(), &trafficSourceUseCases.UpdateInput{
		Name:            &newName,
		TenantId:        "tenant-1",
		TrafficSourceId: "ts-1",
	})

	var domainErr *domainErrors.DomainError

	if !errors.As(err, &domainErr) {
		t.Fatalf("expected a domainErrors.DomainError, got %v", err)
	}

	if domainErr.Kind != domainErrors.KindNotFound {
		t.Errorf("Kind = %v, expected %v", domainErr.Kind, domainErrors.KindNotFound)
	}

	stillOld, _ := repository.FindById(t.Context(), "tenant-2", "ts-1")

	if stillOld.Name != "Old Name" {
		t.Errorf("Name = %q, expected %q (should not have changed)", stillOld.Name, "Old Name")
	}
}

func TestUpdateUseCase_Handle_FindByIdFailure(t *testing.T) {
	repository := newFakeTrafficSourceRepository()
	repository.forcedFindByIdErr = errors.New("repository failure")

	useCase := trafficSourceUseCases.NewUpdateUseCase(repository, fakeDateGenerator{now: time.Now()})

	newName := "New Name"

	_, err := useCase.Handle(t.Context(), &trafficSourceUseCases.UpdateInput{
		Name:            &newName,
		TenantId:        "tenant-1",
		TrafficSourceId: "ts-1",
	})

	if !errors.Is(err, repository.forcedFindByIdErr) {
		t.Errorf("err = %v, expected %v", err, repository.forcedFindByIdErr)
	}
}

func TestUpdateUseCase_Handle_SameDomain_DoesNotConflict(t *testing.T) {
	repository := newFakeTrafficSourceRepository()
	repository.Create(t.Context(), &entities.TrafficSource{
		ID:            "ts-1",
		TenantId:      "tenant-1",
		TrafficDomain: "same-domain.com",
	})

	useCase := trafficSourceUseCases.NewUpdateUseCase(repository, fakeDateGenerator{now: time.Now()})

	sameDomain := "same-domain.com"

	result, err := useCase.Handle(t.Context(), &trafficSourceUseCases.UpdateInput{
		TrafficDomain:   &sameDomain,
		TenantId:        "tenant-1",
		TrafficSourceId: "ts-1",
	})

	if err != nil {
		t.Fatalf("expected no error when the domain is sent unchanged, got %v", err)
	}

	if result.TrafficDomain != sameDomain {
		t.Errorf("TrafficDomain = %q, expected %q", result.TrafficDomain, sameDomain)
	}
}

func TestUpdateUseCase_Handle_DomainAlreadyExists(t *testing.T) {
	repository := newFakeTrafficSourceRepository()
	repository.Create(t.Context(), &entities.TrafficSource{ID: "ts-1", TenantId: "tenant-1", TrafficDomain: "old-domain.com"})
	repository.Create(t.Context(), &entities.TrafficSource{ID: "ts-2", TenantId: "tenant-1", TrafficDomain: "taken-domain.com"})

	useCase := trafficSourceUseCases.NewUpdateUseCase(repository, fakeDateGenerator{now: time.Now()})

	takenDomain := "taken-domain.com"

	_, err := useCase.Handle(t.Context(), &trafficSourceUseCases.UpdateInput{
		TrafficDomain:   &takenDomain,
		TenantId:        "tenant-1",
		TrafficSourceId: "ts-1",
	})

	var domainErr *domainErrors.DomainError

	if !errors.As(err, &domainErr) {
		t.Fatalf("expected a domainErrors.DomainError, got %v", err)
	}

	if domainErr.Kind != domainErrors.KindAlreadyExists {
		t.Errorf("Kind = %v, expected %v", domainErr.Kind, domainErrors.KindAlreadyExists)
	}

	stillOld, _ := repository.FindById(t.Context(), "tenant-1", "ts-1")

	if stillOld.TrafficDomain != "old-domain.com" {
		t.Errorf("TrafficDomain = %q, expected %q (should not have changed)", stillOld.TrafficDomain, "old-domain.com")
	}
}

// The domain uniqueness rule is per tenant: a domain taken by another
// organization must not block this update.
func TestUpdateUseCase_Handle_DomainTakenInOtherTenant_DoesNotConflict(t *testing.T) {
	repository := newFakeTrafficSourceRepository()
	repository.Create(t.Context(), &entities.TrafficSource{ID: "ts-1", TenantId: "tenant-1", TrafficDomain: "old-domain.com"})
	repository.Create(t.Context(), &entities.TrafficSource{ID: "ts-2", TenantId: "tenant-2", TrafficDomain: "taken-domain.com"})

	useCase := trafficSourceUseCases.NewUpdateUseCase(repository, fakeDateGenerator{now: time.Now()})

	takenDomain := "taken-domain.com"

	result, err := useCase.Handle(t.Context(), &trafficSourceUseCases.UpdateInput{
		TrafficDomain:   &takenDomain,
		TenantId:        "tenant-1",
		TrafficSourceId: "ts-1",
	})

	if err != nil {
		t.Fatalf("expected no error when the domain is only taken in another tenant, got %v", err)
	}

	if result.TrafficDomain != takenDomain {
		t.Errorf("TrafficDomain = %q, expected %q", result.TrafficDomain, takenDomain)
	}
}

func TestUpdateUseCase_Handle_FindByDomainFailure(t *testing.T) {
	repository := newFakeTrafficSourceRepository()
	repository.Create(t.Context(), &entities.TrafficSource{ID: "ts-1", TenantId: "tenant-1", TrafficDomain: "old-domain.com"})
	repository.forcedFindByDomainErr = errors.New("repository failure")

	useCase := trafficSourceUseCases.NewUpdateUseCase(repository, fakeDateGenerator{now: time.Now()})

	newDomain := "new-domain.com"

	_, err := useCase.Handle(t.Context(), &trafficSourceUseCases.UpdateInput{
		TrafficDomain:   &newDomain,
		TenantId:        "tenant-1",
		TrafficSourceId: "ts-1",
	})

	if !errors.Is(err, repository.forcedFindByDomainErr) {
		t.Errorf("err = %v, expected %v", err, repository.forcedFindByDomainErr)
	}
}

func TestUpdateUseCase_Handle_UpdateFailure(t *testing.T) {
	repository := newFakeTrafficSourceRepository()
	repository.Create(t.Context(), &entities.TrafficSource{ID: "ts-1", TenantId: "tenant-1", Name: "Old Name"})
	repository.forcedUpdateErr = errors.New("failed to persist")

	useCase := trafficSourceUseCases.NewUpdateUseCase(repository, fakeDateGenerator{now: time.Now()})

	newName := "New Name"

	_, err := useCase.Handle(t.Context(), &trafficSourceUseCases.UpdateInput{
		Name:            &newName,
		TenantId:        "tenant-1",
		TrafficSourceId: "ts-1",
	})

	if !errors.Is(err, repository.forcedUpdateErr) {
		t.Errorf("err = %v, expected %v", err, repository.forcedUpdateErr)
	}
}

func TestUpdateUseCase_Handle_PropagatesContext(t *testing.T) {
	repository := newFakeTrafficSourceRepository()
	repository.Create(t.Context(), &entities.TrafficSource{ID: "ts-1", TenantId: "tenant-1", TrafficDomain: "old.com"})
	repository.contexts = nil

	newDomain := "new.com"

	_, err := trafficSourceUseCases.NewUpdateUseCase(repository, fakeDateGenerator{now: time.Now()}).Handle(
		taggedContext(t),
		&trafficSourceUseCases.UpdateInput{TrafficDomain: &newDomain, TenantId: "tenant-1", TrafficSourceId: "ts-1"},
	)

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	assertPropagated(t, repository.contexts, 3) // FindById, FindByDomain, Update
}
