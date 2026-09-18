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
	repository.Create(&entities.TrafficSource{ID: "ts-1", UserId: "user-1", Name: "Google Ads"})

	useCase := trafficSourceUseCases.NewListByIdUseCase(repository)

	result, err := useCase.Handle("ts-1", "user-1")

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if result.ID != "ts-1" {
		t.Errorf("ID = %q, expected %q", result.ID, "ts-1")
	}

	if result.Name != "Google Ads" {
		t.Errorf("Name = %q, expected %q", result.Name, "Google Ads")
	}
}

func TestListByIdUseCase_Handle_NotFound(t *testing.T) {
	repository := newFakeTrafficSourceRepository()
	useCase := trafficSourceUseCases.NewListByIdUseCase(repository)

	_, err := useCase.Handle("does-not-exist", "user-1")

	var domainErr *domainErrors.DomainError

	if !errors.As(err, &domainErr) {
		t.Fatalf("expected a domainErrors.DomainError, got %v", err)
	}

	if domainErr.Kind != domainErrors.KindNotFound {
		t.Errorf("Kind = %v, expected %v", domainErr.Kind, domainErrors.KindNotFound)
	}
}

func TestListByIdUseCase_Handle_NotOwner(t *testing.T) {
	repository := newFakeTrafficSourceRepository()
	repository.Create(&entities.TrafficSource{ID: "ts-1", UserId: "user-2"})

	useCase := trafficSourceUseCases.NewListByIdUseCase(repository)

	_, err := useCase.Handle("ts-1", "user-1")

	var domainErr *domainErrors.DomainError

	if !errors.As(err, &domainErr) {
		t.Fatalf("expected a domainErrors.DomainError, got %v", err)
	}

	if domainErr.Kind != domainErrors.KindInvalidInput {
		t.Errorf("Kind = %v, expected %v", domainErr.Kind, domainErrors.KindInvalidInput)
	}
}

func TestListByIdUseCase_Handle_RepositoryFailure(t *testing.T) {
	repository := newFakeTrafficSourceRepository()
	repository.forcedFindByIdErr = errors.New("repository failure")

	useCase := trafficSourceUseCases.NewListByIdUseCase(repository)

	_, err := useCase.Handle("ts-1", "user-1")

	if !errors.Is(err, repository.forcedFindByIdErr) {
		t.Errorf("err = %v, expected %v", err, repository.forcedFindByIdErr)
	}
}
