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
	repository.Create(&entities.TrafficSource{ID: "ts-1", UserId: "user-1"})

	useCase := trafficSourceUseCases.NewDeleteUseCase(repository)
	err := useCase.Handle("user-1", "ts-1")

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	deleted, _ := repository.FindById("ts-1")

	if deleted != nil {
		t.Error("expected traffic source to be deleted, but it still exists")
	}
}

func TestDeleteUseCase_Handle_NotFound(t *testing.T) {
	repository := newFakeTrafficSourceRepository()
	useCase := trafficSourceUseCases.NewDeleteUseCase(repository)

	err := useCase.Handle("user-1", "does-not-exist")

	var domainErr *domainErrors.DomainError

	if !errors.As(err, &domainErr) {
		t.Fatalf("expected a domainErrors.DomainError, got %v", err)
	}

	if domainErr.Kind != domainErrors.KindNotFound {
		t.Errorf("Kind = %v, expected %v", domainErr.Kind, domainErrors.KindNotFound)
	}
}

func TestDeleteUseCase_Handle_NotOwner(t *testing.T) {
	repository := newFakeTrafficSourceRepository()
	repository.Create(&entities.TrafficSource{ID: "ts-1", UserId: "user-2"})

	useCase := trafficSourceUseCases.NewDeleteUseCase(repository)

	err := useCase.Handle("user-1", "ts-1")

	var domainErr *domainErrors.DomainError

	if !errors.As(err, &domainErr) {
		t.Fatalf("expected a domainErrors.DomainError, got %v", err)
	}

	if domainErr.Kind != domainErrors.KindInvalidInput {
		t.Errorf("Kind = %v, expected %v", domainErr.Kind, domainErrors.KindInvalidInput)
	}

	stillThere, _ := repository.FindById("ts-1")

	if stillThere == nil {
		t.Error("expected traffic source to still exist, but it was deleted")
	}
}

func TestDeleteUseCase_Handle_RepositoryFailure(t *testing.T) {
	repository := newFakeTrafficSourceRepository()
	repository.forcedFindByIdErr = errors.New("repository failure")

	useCase := trafficSourceUseCases.NewDeleteUseCase(repository)

	err := useCase.Handle("user-1", "ts-1")

	if !errors.Is(err, repository.forcedFindByIdErr) {
		t.Errorf("err = %v, expected %v", err, repository.forcedFindByIdErr)
	}
}
