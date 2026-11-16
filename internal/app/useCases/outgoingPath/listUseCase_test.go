package outgoingPathUseCases_test

import (
	"errors"
	"testing"

	outgoingPathUseCases "github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/app/useCases/outgoingPath"
	domainErrors "github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/errors"
)

func TestListUseCase_Handle_ReturnsOnlyOutgoingHostPaths(t *testing.T) {
	outgoingHostRepository, outgoingPathRepository := seedRepositories(t)
	outgoingHostRepository.Create(t.Context(), newOutgoingHost("oh-2", "tenant-1"))
	outgoingPathRepository.Create(t.Context(), newOutgoingPath("op-2", "tenant-1", "oh-1", "/v1/customers"))
	outgoingPathRepository.Create(t.Context(), newOutgoingPath("op-3", "tenant-1", "oh-2", "/v1/customers"))

	result, err := outgoingPathUseCases.NewListUseCase(outgoingHostRepository, outgoingPathRepository).Handle(t.Context(), "tenant-1", "oh-1")

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if len(result) != 2 {
		t.Fatalf("expected oh-1's 2 outgoing paths, got %d", len(result))
	}

	for _, outgoingPath := range result {
		if outgoingPath.OutgoingHostId != "oh-1" || outgoingPath.TenantId != "tenant-1" {
			t.Errorf("unexpected outgoing path in result: %+v", outgoingPath)
		}
	}
}

func TestListUseCase_Handle_OutgoingHostNotFound(t *testing.T) {
	outgoingHostRepository, outgoingPathRepository := seedRepositories(t)

	_, err := outgoingPathUseCases.NewListUseCase(outgoingHostRepository, outgoingPathRepository).Handle(t.Context(), "tenant-1", "does-not-exist")

	assertDomainErrorKind(t, err, domainErrors.KindNotFound)
}

// oh-other and its paths exist, but in tenant-2: NotFound, never their data.
func TestListUseCase_Handle_OutgoingHostFromOtherTenant(t *testing.T) {
	outgoingHostRepository, outgoingPathRepository := seedRepositories(t)

	result, err := outgoingPathUseCases.NewListUseCase(outgoingHostRepository, outgoingPathRepository).Handle(t.Context(), "tenant-1", "oh-other")

	if result != nil {
		t.Errorf("expected nil result, got %v", result)
	}

	assertDomainErrorKind(t, err, domainErrors.KindNotFound)
}

func TestListUseCase_Handle_RepositoryFailures(t *testing.T) {
	failure := errors.New("repository failure")

	cases := map[string]func(*fakeOutgoingHostRepository, *fakeOutgoingPathRepository){
		"outgoing host FindById": func(oh *fakeOutgoingHostRepository, _ *fakeOutgoingPathRepository) { oh.forcedFindByIdErr = failure },
		"outgoing path FindAll":  func(_ *fakeOutgoingHostRepository, op *fakeOutgoingPathRepository) { op.forcedFindAllErr = failure },
	}

	for name, force := range cases {
		t.Run(name, func(t *testing.T) {
			outgoingHostRepository, outgoingPathRepository := seedRepositories(t)
			force(outgoingHostRepository, outgoingPathRepository)

			_, err := outgoingPathUseCases.NewListUseCase(outgoingHostRepository, outgoingPathRepository).Handle(t.Context(), "tenant-1", "oh-1")

			if !errors.Is(err, failure) {
				t.Errorf("err = %v, expected %v", err, failure)
			}
		})
	}
}

func TestListUseCase_Handle_PropagatesContext(t *testing.T) {
	outgoingHostRepository, outgoingPathRepository := seedRepositories(t)

	_, err := outgoingPathUseCases.NewListUseCase(outgoingHostRepository, outgoingPathRepository).Handle(taggedContext(t), "tenant-1", "oh-1")

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	assertPropagated(t, "outgoing host repository", outgoingHostRepository.contexts, 1) // FindById
	assertPropagated(t, "outgoing path repository", outgoingPathRepository.contexts, 1) // FindAll
}
