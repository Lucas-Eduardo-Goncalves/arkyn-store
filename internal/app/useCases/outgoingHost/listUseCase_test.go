package outgoingHostUseCases_test

import (
	"errors"
	"testing"

	outgoingHostUseCases "github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/app/useCases/outgoingHost"
	domainErrors "github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/errors"
)

func TestListUseCase_Handle_ReturnsOnlyTrafficSourceHosts(t *testing.T) {
	trafficSourceRepository, outgoingHostRepository := seedRepositories(t)
	trafficSourceRepository.Create(t.Context(), newTrafficSourceForTenant("ts-2", "tenant-1"))
	outgoingHostRepository.Create(t.Context(), newOutgoingHost("oh-2", "tenant-1", "ts-1", "api.github.com"))
	outgoingHostRepository.Create(t.Context(), newOutgoingHost("oh-3", "tenant-1", "ts-2", "api.github.com"))

	result, err := outgoingHostUseCases.NewListUseCase(trafficSourceRepository, outgoingHostRepository).Handle(t.Context(), "tenant-1", "ts-1")

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if len(result) != 2 {
		t.Fatalf("expected ts-1's 2 outgoing hosts, got %d", len(result))
	}

	for _, outgoingHost := range result {
		if outgoingHost.TrafficSourceId != "ts-1" || outgoingHost.TenantId != "tenant-1" {
			t.Errorf("unexpected outgoing host in result: %+v", outgoingHost)
		}
	}
}

func TestListUseCase_Handle_TrafficSourceNotFound(t *testing.T) {
	trafficSourceRepository, outgoingHostRepository := seedRepositories(t)

	_, err := outgoingHostUseCases.NewListUseCase(trafficSourceRepository, outgoingHostRepository).Handle(t.Context(), "tenant-1", "does-not-exist")

	assertDomainErrorKind(t, err, domainErrors.KindNotFound)
}

// ts-other and its hosts exist, but in tenant-2: NotFound, never their data.
func TestListUseCase_Handle_TrafficSourceFromOtherTenant(t *testing.T) {
	trafficSourceRepository, outgoingHostRepository := seedRepositories(t)

	result, err := outgoingHostUseCases.NewListUseCase(trafficSourceRepository, outgoingHostRepository).Handle(t.Context(), "tenant-1", "ts-other")

	if result != nil {
		t.Errorf("expected nil result, got %v", result)
	}

	assertDomainErrorKind(t, err, domainErrors.KindNotFound)
}

func TestListUseCase_Handle_RepositoryFailures(t *testing.T) {
	failure := errors.New("repository failure")

	cases := map[string]func(*fakeTrafficSourceRepository, *fakeOutgoingHostRepository){
		"traffic source FindById": func(ts *fakeTrafficSourceRepository, _ *fakeOutgoingHostRepository) { ts.forcedFindByIdErr = failure },
		"outgoing host FindAll":   func(_ *fakeTrafficSourceRepository, oh *fakeOutgoingHostRepository) { oh.forcedFindAllErr = failure },
	}

	for name, force := range cases {
		t.Run(name, func(t *testing.T) {
			trafficSourceRepository, outgoingHostRepository := seedRepositories(t)
			force(trafficSourceRepository, outgoingHostRepository)

			_, err := outgoingHostUseCases.NewListUseCase(trafficSourceRepository, outgoingHostRepository).Handle(t.Context(), "tenant-1", "ts-1")

			if !errors.Is(err, failure) {
				t.Errorf("err = %v, expected %v", err, failure)
			}
		})
	}
}

func TestListUseCase_Handle_PropagatesContext(t *testing.T) {
	trafficSourceRepository, outgoingHostRepository := seedRepositories(t)

	_, err := outgoingHostUseCases.NewListUseCase(trafficSourceRepository, outgoingHostRepository).Handle(taggedContext(t), "tenant-1", "ts-1")

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	assertPropagated(t, "traffic source repository", trafficSourceRepository.contexts, 1) // FindById
	assertPropagated(t, "outgoing host repository", outgoingHostRepository.contexts, 1)   // FindAll
}
