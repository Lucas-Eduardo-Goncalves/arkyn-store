package outgoingPathUseCases_test

import (
	"errors"
	"testing"

	outgoingPathUseCases "github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/app/useCases/outgoingPath"
	domainErrors "github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/errors"
)

func TestListByIdUseCase_Handle_Success(t *testing.T) {
	_, outgoingPathRepository := seedRepositories(t)
	outgoingPathRepository.Create(t.Context(), newOutgoingPath("op-2", "tenant-1", "oh-1", "/v1/customers"))

	result, err := outgoingPathUseCases.NewListByIdUseCase(outgoingPathRepository).Handle(t.Context(), "tenant-1", "op-2")

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if result.ID != "op-2" || result.Value != "/v1/customers" {
		t.Errorf("expected op-2 (/v1/customers), got %+v", result)
	}
}

func TestListByIdUseCase_Handle_NotFound(t *testing.T) {
	_, outgoingPathRepository := seedRepositories(t)

	_, err := outgoingPathUseCases.NewListByIdUseCase(outgoingPathRepository).Handle(t.Context(), "tenant-1", "does-not-exist")

	assertDomainErrorKind(t, err, domainErrors.KindNotFound)
}

// op-other exists, but in tenant-2: it must look exactly like it doesn't exist.
func TestListByIdUseCase_Handle_OtherTenant(t *testing.T) {
	_, outgoingPathRepository := seedRepositories(t)

	result, err := outgoingPathUseCases.NewListByIdUseCase(outgoingPathRepository).Handle(t.Context(), "tenant-1", "op-other")

	if result != nil {
		t.Errorf("expected nil result, got %+v", result)
	}

	assertDomainErrorKind(t, err, domainErrors.KindNotFound)
}

func TestListByIdUseCase_Handle_RepositoryFailure(t *testing.T) {
	_, outgoingPathRepository := seedRepositories(t)
	outgoingPathRepository.forcedFindByIdErr = errors.New("repository failure")

	_, err := outgoingPathUseCases.NewListByIdUseCase(outgoingPathRepository).Handle(t.Context(), "tenant-1", "op-1")

	if !errors.Is(err, outgoingPathRepository.forcedFindByIdErr) {
		t.Errorf("err = %v, expected %v", err, outgoingPathRepository.forcedFindByIdErr)
	}
}

func TestListByIdUseCase_Handle_PropagatesContext(t *testing.T) {
	_, outgoingPathRepository := seedRepositories(t)

	_, err := outgoingPathUseCases.NewListByIdUseCase(outgoingPathRepository).Handle(taggedContext(t), "tenant-1", "op-1")

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	assertPropagated(t, "outgoing path repository", outgoingPathRepository.contexts, 1) // FindById
}
