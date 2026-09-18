package trafficSourceUseCases_test

import (
	"errors"
	"testing"
	"time"

	trafficSourceUseCases "github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/app/useCases/trafficSource"
	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/entities"
	domainErrors "github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/errors"
)

func TestCreateUseCase_Handle_Success(t *testing.T) {
	repository := newFakeTrafficSourceRepository()
	fakeNow := time.Date(2024, 1, 1, 12, 0, 0, 0, time.UTC)
	fakeId := "ts-123"

	useCase := trafficSourceUseCases.NewCreateUseCase(
		repository,
		fakeDateGenerator{now: fakeNow},
		fakeUuidGenerator{id: fakeId},
	)

	result, err := useCase.Handle(&trafficSourceUseCases.CreateInput{
		Name:          "Google Ads",
		UserId:        "user-1",
		TrafficDomain: "google.com",
	})

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if result.ID != fakeId {
		t.Errorf("ID = %q, expected %q", result.ID, fakeId)
	}

	if result.Name != "Google Ads" {
		t.Errorf("Name = %q, expected %q", result.Name, "Google Ads")
	}

	if result.TrafficDomain != "google.com" {
		t.Errorf("TrafficDomain = %q, expected %q", result.TrafficDomain, "google.com")
	}

	if result.UserId != "user-1" {
		t.Errorf("UserId = %q, expected %q", result.UserId, "user-1")
	}

	if !result.CreatedAt.Equal(fakeNow) {
		t.Errorf("CreatedAt = %v, expected %v", result.CreatedAt, fakeNow)
	}

	persisted, _ := repository.FindById(fakeId)

	if persisted == nil {
		t.Error("expected traffic source to be persisted in the repository, but it wasn't found")
	}
}

func TestCreateUseCase_Handle_AlreadyExists(t *testing.T) {
	repository := newFakeTrafficSourceRepository()
	repository.Create(&entities.TrafficSource{ID: "ts-existing", UserId: "user-1", TrafficDomain: "google.com"})

	useCase := trafficSourceUseCases.NewCreateUseCase(
		repository,
		fakeDateGenerator{now: time.Now()},
		fakeUuidGenerator{id: "ts-new"},
	)

	result, err := useCase.Handle(&trafficSourceUseCases.CreateInput{
		Name:          "Google Ads",
		UserId:        "user-1",
		TrafficDomain: "google.com",
	})

	if result != nil {
		t.Errorf("expected nil result, got %v", result)
	}

	var domainErr *domainErrors.DomainError

	if !errors.As(err, &domainErr) {
		t.Fatalf("expected a domainErrors.DomainError, got %v", err)
	}

	if domainErr.Kind != domainErrors.KindAlreadyExists {
		t.Errorf("Kind = %v, expected %v", domainErr.Kind, domainErrors.KindAlreadyExists)
	}

	notCreated, _ := repository.FindById("ts-new")

	if notCreated != nil {
		t.Error("expected no new traffic source to be created")
	}
}

func TestCreateUseCase_Handle_FindByDomainFailure(t *testing.T) {
	repository := newFakeTrafficSourceRepository()
	repository.forcedFindByDomainErr = errors.New("repository failure")

	useCase := trafficSourceUseCases.NewCreateUseCase(
		repository,
		fakeDateGenerator{now: time.Now()},
		fakeUuidGenerator{id: "ts-new"},
	)

	_, err := useCase.Handle(&trafficSourceUseCases.CreateInput{
		Name:          "Google Ads",
		UserId:        "user-1",
		TrafficDomain: "google.com",
	})

	if !errors.Is(err, repository.forcedFindByDomainErr) {
		t.Errorf("err = %v, expected %v", err, repository.forcedFindByDomainErr)
	}
}

func TestCreateUseCase_Handle_CreateFailure(t *testing.T) {
	repository := newFakeTrafficSourceRepository()
	repository.forcedCreateErr = errors.New("failed to persist")

	useCase := trafficSourceUseCases.NewCreateUseCase(
		repository,
		fakeDateGenerator{now: time.Now()},
		fakeUuidGenerator{id: "ts-new"},
	)

	_, err := useCase.Handle(&trafficSourceUseCases.CreateInput{
		Name:          "Google Ads",
		UserId:        "user-1",
		TrafficDomain: "google.com",
	})

	if !errors.Is(err, repository.forcedCreateErr) {
		t.Errorf("err = %v, expected %v", err, repository.forcedCreateErr)
	}
}
