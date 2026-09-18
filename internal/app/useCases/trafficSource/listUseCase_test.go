package trafficSourceUseCases_test

import (
	"errors"
	"testing"

	trafficSourceUseCases "github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/app/useCases/trafficSource"
	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/entities"
)

func TestListUseCase_Handle_ReturnsOnlyOwnedByUser(t *testing.T) {
	repository := newFakeTrafficSourceRepository()
	repository.Create(&entities.TrafficSource{ID: "ts-1", UserId: "user-1", Name: "Google Ads"})
	repository.Create(&entities.TrafficSource{ID: "ts-2", UserId: "user-1", Name: "Meta Ads"})
	repository.Create(&entities.TrafficSource{ID: "ts-3", UserId: "user-2", Name: "TikTok Ads"})

	useCase := trafficSourceUseCases.NewListUseCase(repository)

	result, err := useCase.Handle("user-1")

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if len(result) != 2 {
		t.Fatalf("expected 2 traffic sources, got %d", len(result))
	}

	for _, trafficSource := range result {
		if trafficSource.UserId != "user-1" {
			t.Errorf("got a traffic source belonging to %q, expected only user-1's", trafficSource.UserId)
		}
	}
}

func TestListUseCase_Handle_NoTrafficSources(t *testing.T) {
	repository := newFakeTrafficSourceRepository()
	useCase := trafficSourceUseCases.NewListUseCase(repository)

	result, err := useCase.Handle("user-1")

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if len(result) != 0 {
		t.Errorf("expected no traffic sources, got %d", len(result))
	}
}

func TestListUseCase_Handle_RepositoryFailure(t *testing.T) {
	repository := newFakeTrafficSourceRepository()
	repository.forcedFindAllErr = errors.New("repository failure")

	useCase := trafficSourceUseCases.NewListUseCase(repository)

	_, err := useCase.Handle("user-1")

	if !errors.Is(err, repository.forcedFindAllErr) {
		t.Errorf("err = %v, expected %v", err, repository.forcedFindAllErr)
	}
}
