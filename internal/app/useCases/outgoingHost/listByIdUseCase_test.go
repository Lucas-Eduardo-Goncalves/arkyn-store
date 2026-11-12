package outgoingHostUseCases_test

import (
	"errors"
	"testing"

	outgoingHostUseCases "github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/app/useCases/outgoingHost"
	domainErrors "github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/errors"
)

func TestListByIdUseCase_Handle_Success(t *testing.T) {
	_, outgoingHostRepository := seedRepositories(t)
	outgoingHostRepository.Create(t.Context(), newOutgoingHost("oh-2", "tenant-1", "ts-1", "api.github.com"))

	result, err := outgoingHostUseCases.NewListByIdUseCase(outgoingHostRepository).Handle(t.Context(), "tenant-1", "oh-2")

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if result.ID != "oh-2" || result.Value != "api.github.com" {
		t.Errorf("expected oh-2 (api.github.com), got %+v", result)
	}
}

func TestListByIdUseCase_Handle_NotFound(t *testing.T) {
	_, outgoingHostRepository := seedRepositories(t)

	_, err := outgoingHostUseCases.NewListByIdUseCase(outgoingHostRepository).Handle(t.Context(), "tenant-1", "does-not-exist")

	assertDomainErrorKind(t, err, domainErrors.KindNotFound)
}

// oh-other exists, but in tenant-2: it must look exactly like it doesn't exist.
func TestListByIdUseCase_Handle_OtherTenant(t *testing.T) {
	_, outgoingHostRepository := seedRepositories(t)

	result, err := outgoingHostUseCases.NewListByIdUseCase(outgoingHostRepository).Handle(t.Context(), "tenant-1", "oh-other")

	if result != nil {
		t.Errorf("expected nil result, got %+v", result)
	}

	assertDomainErrorKind(t, err, domainErrors.KindNotFound)
}

func TestListByIdUseCase_Handle_RepositoryFailure(t *testing.T) {
	_, outgoingHostRepository := seedRepositories(t)
	outgoingHostRepository.forcedFindByIdErr = errors.New("repository failure")

	_, err := outgoingHostUseCases.NewListByIdUseCase(outgoingHostRepository).Handle(t.Context(), "tenant-1", "oh-1")

	if !errors.Is(err, outgoingHostRepository.forcedFindByIdErr) {
		t.Errorf("err = %v, expected %v", err, outgoingHostRepository.forcedFindByIdErr)
	}
}

func TestListByIdUseCase_Handle_PropagatesContext(t *testing.T) {
	_, outgoingHostRepository := seedRepositories(t)

	_, err := outgoingHostUseCases.NewListByIdUseCase(outgoingHostRepository).Handle(taggedContext(t), "tenant-1", "oh-1")

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	assertPropagated(t, "outgoing host repository", outgoingHostRepository.contexts, 1) // FindById
}
