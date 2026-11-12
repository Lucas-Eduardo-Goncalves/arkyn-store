package outgoingHostUseCases_test

import (
	"errors"
	"testing"

	outgoingHostUseCases "github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/app/useCases/outgoingHost"
	domainErrors "github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/errors"
)

func TestDeleteUseCase_Handle_Success(t *testing.T) {
	_, outgoingHostRepository := seedRepositories(t)

	err := outgoingHostUseCases.NewDeleteUseCase(outgoingHostRepository).Handle(t.Context(), "tenant-1", "oh-1")

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if deleted, _ := outgoingHostRepository.FindById(t.Context(), "tenant-1", "oh-1"); deleted != nil {
		t.Error("expected oh-1 to be deleted")
	}

	if untouched, _ := outgoingHostRepository.FindById(t.Context(), "tenant-2", "oh-other"); untouched == nil {
		t.Error("expected the other tenant's outgoing host to be untouched")
	}
}

func TestDeleteUseCase_Handle_NotFound(t *testing.T) {
	_, outgoingHostRepository := seedRepositories(t)

	err := outgoingHostUseCases.NewDeleteUseCase(outgoingHostRepository).Handle(t.Context(), "tenant-1", "does-not-exist")

	assertDomainErrorKind(t, err, domainErrors.KindNotFound)
}

// oh-other exists, but in tenant-2: NotFound, and it must not be deleted.
func TestDeleteUseCase_Handle_OtherTenant(t *testing.T) {
	_, outgoingHostRepository := seedRepositories(t)

	err := outgoingHostUseCases.NewDeleteUseCase(outgoingHostRepository).Handle(t.Context(), "tenant-1", "oh-other")

	assertDomainErrorKind(t, err, domainErrors.KindNotFound)

	if stillThere, _ := outgoingHostRepository.FindById(t.Context(), "tenant-2", "oh-other"); stillThere == nil {
		t.Error("expected the other tenant's outgoing host to survive")
	}
}

func TestDeleteUseCase_Handle_RepositoryFailures(t *testing.T) {
	failure := errors.New("repository failure")

	cases := map[string]func(*fakeOutgoingHostRepository){
		"FindById": func(oh *fakeOutgoingHostRepository) { oh.forcedFindByIdErr = failure },
		"Delete":   func(oh *fakeOutgoingHostRepository) { oh.forcedDeleteErr = failure },
	}

	for name, force := range cases {
		t.Run(name, func(t *testing.T) {
			_, outgoingHostRepository := seedRepositories(t)
			force(outgoingHostRepository)

			err := outgoingHostUseCases.NewDeleteUseCase(outgoingHostRepository).Handle(t.Context(), "tenant-1", "oh-1")

			if !errors.Is(err, failure) {
				t.Errorf("err = %v, expected %v", err, failure)
			}
		})
	}
}

func TestDeleteUseCase_Handle_PropagatesContext(t *testing.T) {
	_, outgoingHostRepository := seedRepositories(t)

	err := outgoingHostUseCases.NewDeleteUseCase(outgoingHostRepository).Handle(taggedContext(t), "tenant-1", "oh-1")

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	assertPropagated(t, "outgoing host repository", outgoingHostRepository.contexts, 2) // FindById, Delete
}
