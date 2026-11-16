package outgoingPathUseCases_test

import (
	"errors"
	"testing"

	outgoingPathUseCases "github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/app/useCases/outgoingPath"
	domainErrors "github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/errors"
)

func TestDeleteUseCase_Handle_Success(t *testing.T) {
	_, outgoingPathRepository := seedRepositories(t)

	err := outgoingPathUseCases.NewDeleteUseCase(outgoingPathRepository).Handle(t.Context(), "tenant-1", "op-1")

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if deleted, _ := outgoingPathRepository.FindById(t.Context(), "tenant-1", "op-1"); deleted != nil {
		t.Error("expected op-1 to be deleted")
	}

	if untouched, _ := outgoingPathRepository.FindById(t.Context(), "tenant-2", "op-other"); untouched == nil {
		t.Error("expected the other tenant's outgoing path to be untouched")
	}
}

func TestDeleteUseCase_Handle_NotFound(t *testing.T) {
	_, outgoingPathRepository := seedRepositories(t)

	err := outgoingPathUseCases.NewDeleteUseCase(outgoingPathRepository).Handle(t.Context(), "tenant-1", "does-not-exist")

	assertDomainErrorKind(t, err, domainErrors.KindNotFound)
}

// op-other exists, but in tenant-2: NotFound, and it must not be deleted.
func TestDeleteUseCase_Handle_OtherTenant(t *testing.T) {
	_, outgoingPathRepository := seedRepositories(t)

	err := outgoingPathUseCases.NewDeleteUseCase(outgoingPathRepository).Handle(t.Context(), "tenant-1", "op-other")

	assertDomainErrorKind(t, err, domainErrors.KindNotFound)

	if stillThere, _ := outgoingPathRepository.FindById(t.Context(), "tenant-2", "op-other"); stillThere == nil {
		t.Error("expected the other tenant's outgoing path to survive")
	}
}

// Regression: the Delete error used to be ignored, so a failed delete still
// answered 204 to the client.
func TestDeleteUseCase_Handle_RepositoryFailures(t *testing.T) {
	failure := errors.New("repository failure")

	cases := map[string]func(*fakeOutgoingPathRepository){
		"FindById": func(op *fakeOutgoingPathRepository) { op.forcedFindByIdErr = failure },
		"Delete":   func(op *fakeOutgoingPathRepository) { op.forcedDeleteErr = failure },
	}

	for name, force := range cases {
		t.Run(name, func(t *testing.T) {
			_, outgoingPathRepository := seedRepositories(t)
			force(outgoingPathRepository)

			err := outgoingPathUseCases.NewDeleteUseCase(outgoingPathRepository).Handle(t.Context(), "tenant-1", "op-1")

			if !errors.Is(err, failure) {
				t.Errorf("err = %v, expected %v", err, failure)
			}
		})
	}
}

func TestDeleteUseCase_Handle_PropagatesContext(t *testing.T) {
	_, outgoingPathRepository := seedRepositories(t)

	err := outgoingPathUseCases.NewDeleteUseCase(outgoingPathRepository).Handle(taggedContext(t), "tenant-1", "op-1")

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	assertPropagated(t, "outgoing path repository", outgoingPathRepository.contexts, 2) // FindById, Delete
}
