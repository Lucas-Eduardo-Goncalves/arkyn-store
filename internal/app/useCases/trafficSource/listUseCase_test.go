package trafficSourceUseCases_test

import (
	"errors"
	"testing"

	trafficSourceUseCases "github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/app/useCases/trafficSource"
	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/entities"
)

func TestListUseCase_Handle_ReturnsOnlyFromTenant(t *testing.T) {
	repository := newFakeTrafficSourceRepository()
	repository.Create(t.Context(), &entities.TrafficSource{ID: "ts-1", TenantId: "tenant-1", Name: "Google Ads"})
	repository.Create(t.Context(), &entities.TrafficSource{ID: "ts-2", TenantId: "tenant-1", Name: "Meta Ads"})
	repository.Create(t.Context(), &entities.TrafficSource{ID: "ts-3", TenantId: "tenant-2", Name: "TikTok Ads"})

	useCase := trafficSourceUseCases.NewListUseCase(repository)

	result, err := useCase.Handle(t.Context(), "tenant-1")

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if len(result) != 2 {
		t.Fatalf("expected 2 traffic sources, got %d", len(result))
	}

	for _, trafficSource := range result {
		if trafficSource.TenantId != "tenant-1" {
			t.Errorf("got a traffic source belonging to %q, expected only tenant-1's", trafficSource.TenantId)
		}
	}
}

func TestListUseCase_Handle_NoTrafficSources(t *testing.T) {
	repository := newFakeTrafficSourceRepository()
	repository.Create(t.Context(), &entities.TrafficSource{ID: "ts-1", TenantId: "tenant-2"})

	useCase := trafficSourceUseCases.NewListUseCase(repository)

	result, err := useCase.Handle(t.Context(), "tenant-1")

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

	_, err := useCase.Handle(t.Context(), "tenant-1")

	if !errors.Is(err, repository.forcedFindAllErr) {
		t.Errorf("err = %v, expected %v", err, repository.forcedFindAllErr)
	}
}

func TestListUseCase_Handle_PropagatesContext(t *testing.T) {
	repository := newFakeTrafficSourceRepository()
	repository.Create(t.Context(), &entities.TrafficSource{ID: "ts-1", TenantId: "tenant-1"})
	repository.contexts = nil

	_, err := trafficSourceUseCases.NewListUseCase(repository).Handle(taggedContext(t), "tenant-1")

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	assertPropagated(t, repository.contexts, 1) // FindAll
}
