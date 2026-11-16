package outgoingPathUseCases_test

import (
	"errors"
	"testing"
	"time"

	outgoingPathUseCases "github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/app/useCases/outgoingPath"
	domainErrors "github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/errors"
)

func newCreateUseCase(outgoingHostRepository *fakeOutgoingHostRepository, outgoingPathRepository *fakeOutgoingPathRepository) *outgoingPathUseCases.CreateUseCase {
	return outgoingPathUseCases.NewCreateUseCase(
		outgoingHostRepository,
		outgoingPathRepository,
		fakeUuidGenerator{id: "op-new"},
		fakeDateGenerator{now: time.Date(2024, 1, 1, 12, 0, 0, 0, time.UTC)},
	)
}

func TestCreateUseCase_Handle_Success(t *testing.T) {
	outgoingHostRepository, outgoingPathRepository := seedRepositories(t)

	result, err := newCreateUseCase(outgoingHostRepository, outgoingPathRepository).Handle(t.Context(), &outgoingPathUseCases.CreateInput{
		Value:          "  /v1/customers/ ",
		OutgoingHostId: "oh-1",
		TenantId:       "tenant-1",
	})

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if result.ID != "op-new" || result.Value != "/v1/customers" {
		t.Errorf("result = %+v, expected id op-new with the normalized value /v1/customers", result)
	}

	if result.TenantId != "tenant-1" || result.OutgoingHostId != "oh-1" {
		t.Errorf("TenantId/OutgoingHostId = %q/%q, expected tenant-1/oh-1", result.TenantId, result.OutgoingHostId)
	}

	if persisted, _ := outgoingPathRepository.FindById(t.Context(), "tenant-1", "op-new"); persisted == nil {
		t.Error("expected the outgoing path to be persisted")
	}
}

// "/v1/charges/" is the same path as the existing "/v1/charges": the
// duplicate check must compare normalized values.
func TestCreateUseCase_Handle_AlreadyExists_AfterNormalization(t *testing.T) {
	outgoingHostRepository, outgoingPathRepository := seedRepositories(t)

	result, err := newCreateUseCase(outgoingHostRepository, outgoingPathRepository).Handle(t.Context(), &outgoingPathUseCases.CreateInput{
		Value:          " /v1/charges/ ",
		OutgoingHostId: "oh-1",
		TenantId:       "tenant-1",
	})

	if result != nil {
		t.Errorf("expected nil result, got %+v", result)
	}

	assertDomainErrorKind(t, err, domainErrors.KindAlreadyExists)

	if notCreated, _ := outgoingPathRepository.FindById(t.Context(), "tenant-1", "op-new"); notCreated != nil {
		t.Error("expected no new outgoing path to be created")
	}
}

// Paths are case sensitive: "/V1/Charges" is a different path than "/v1/charges".
func TestCreateUseCase_Handle_DifferentCase_IsAnotherPath(t *testing.T) {
	outgoingHostRepository, outgoingPathRepository := seedRepositories(t)

	result, err := newCreateUseCase(outgoingHostRepository, outgoingPathRepository).Handle(t.Context(), &outgoingPathUseCases.CreateInput{
		Value:          "/V1/Charges",
		OutgoingHostId: "oh-1",
		TenantId:       "tenant-1",
	})

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if result.Value != "/V1/Charges" {
		t.Errorf("Value = %q, expected the case to be preserved", result.Value)
	}
}

func TestCreateUseCase_Handle_SameValueOnOtherOutgoingHost_Succeeds(t *testing.T) {
	outgoingHostRepository, outgoingPathRepository := seedRepositories(t)
	outgoingHostRepository.Create(t.Context(), newOutgoingHost("oh-2", "tenant-1"))

	_, err := newCreateUseCase(outgoingHostRepository, outgoingPathRepository).Handle(t.Context(), &outgoingPathUseCases.CreateInput{
		Value:          "/v1/charges",
		OutgoingHostId: "oh-2",
		TenantId:       "tenant-1",
	})

	if err != nil {
		t.Errorf("expected the same path to be allowed on another outgoing host, got %v", err)
	}
}

func TestCreateUseCase_Handle_OutgoingHostNotFound(t *testing.T) {
	outgoingHostRepository, outgoingPathRepository := seedRepositories(t)

	_, err := newCreateUseCase(outgoingHostRepository, outgoingPathRepository).Handle(t.Context(), &outgoingPathUseCases.CreateInput{
		Value:          "/v1/customers",
		OutgoingHostId: "does-not-exist",
		TenantId:       "tenant-1",
	})

	assertDomainErrorKind(t, err, domainErrors.KindNotFound)
}

// oh-other exists, but in tenant-2: it must look exactly like it doesn't exist.
func TestCreateUseCase_Handle_OutgoingHostFromOtherTenant(t *testing.T) {
	outgoingHostRepository, outgoingPathRepository := seedRepositories(t)

	_, err := newCreateUseCase(outgoingHostRepository, outgoingPathRepository).Handle(t.Context(), &outgoingPathUseCases.CreateInput{
		Value:          "/v1/customers",
		OutgoingHostId: "oh-other",
		TenantId:       "tenant-1",
	})

	assertDomainErrorKind(t, err, domainErrors.KindNotFound)

	if len(outgoingPathRepository.data) != 2 {
		t.Errorf("expected nothing to be created, got %d outgoing paths", len(outgoingPathRepository.data))
	}
}

func TestCreateUseCase_Handle_InvalidInput_PersistsNothing(t *testing.T) {
	cases := map[string]string{
		"empty value":       "   ",
		"without leading /": "v1/customers",
		"full url":          "https://api.stripe.com/v1/customers",
		"with query":        "/v1/customers?limit=10",
	}

	for name, value := range cases {
		t.Run(name, func(t *testing.T) {
			outgoingHostRepository, outgoingPathRepository := seedRepositories(t)

			result, err := newCreateUseCase(outgoingHostRepository, outgoingPathRepository).Handle(t.Context(), &outgoingPathUseCases.CreateInput{
				Value:          value,
				OutgoingHostId: "oh-1",
				TenantId:       "tenant-1",
			})

			if result != nil {
				t.Errorf("expected nil result, got %+v", result)
			}

			assertDomainErrorKind(t, err, domainErrors.KindInvalidInput)

			if len(outgoingPathRepository.data) != 2 {
				t.Errorf("expected nothing to be created, got %d outgoing paths", len(outgoingPathRepository.data))
			}
		})
	}
}

func TestCreateUseCase_Handle_RepositoryFailures(t *testing.T) {
	failure := errors.New("repository failure")

	cases := map[string]func(*fakeOutgoingHostRepository, *fakeOutgoingPathRepository){
		"outgoing host FindById":    func(oh *fakeOutgoingHostRepository, _ *fakeOutgoingPathRepository) { oh.forcedFindByIdErr = failure },
		"outgoing path FindByValue": func(_ *fakeOutgoingHostRepository, op *fakeOutgoingPathRepository) { op.forcedFindByValueErr = failure },
		"outgoing path Create":      func(_ *fakeOutgoingHostRepository, op *fakeOutgoingPathRepository) { op.forcedCreateErr = failure },
	}

	for name, force := range cases {
		t.Run(name, func(t *testing.T) {
			outgoingHostRepository, outgoingPathRepository := seedRepositories(t)
			force(outgoingHostRepository, outgoingPathRepository)

			_, err := newCreateUseCase(outgoingHostRepository, outgoingPathRepository).Handle(t.Context(), &outgoingPathUseCases.CreateInput{
				Value:          "/v1/customers",
				OutgoingHostId: "oh-1",
				TenantId:       "tenant-1",
			})

			if !errors.Is(err, failure) {
				t.Errorf("err = %v, expected %v", err, failure)
			}
		})
	}
}

func TestCreateUseCase_Handle_PropagatesContext(t *testing.T) {
	outgoingHostRepository, outgoingPathRepository := seedRepositories(t)

	_, err := newCreateUseCase(outgoingHostRepository, outgoingPathRepository).Handle(taggedContext(t), &outgoingPathUseCases.CreateInput{
		Value:          "/v1/customers",
		OutgoingHostId: "oh-1",
		TenantId:       "tenant-1",
	})

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	assertPropagated(t, "outgoing host repository", outgoingHostRepository.contexts, 1) // FindById
	assertPropagated(t, "outgoing path repository", outgoingPathRepository.contexts, 2) // FindByValue, Create
}
