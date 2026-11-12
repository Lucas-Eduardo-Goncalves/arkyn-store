package outgoingHostUseCases_test

import (
	"errors"
	"testing"
	"time"

	outgoingHostUseCases "github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/app/useCases/outgoingHost"
	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/constants"
	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/entities"
	domainErrors "github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/errors"
)

func newCreateUseCase(trafficSourceRepository *fakeTrafficSourceRepository, outgoingHostRepository *fakeOutgoingHostRepository) *outgoingHostUseCases.CreateUseCase {
	return outgoingHostUseCases.NewCreateUseCase(
		trafficSourceRepository,
		outgoingHostRepository,
		fakeDateGenerator{now: time.Date(2024, 1, 1, 12, 0, 0, 0, time.UTC)},
		fakeUuidGenerator{id: "oh-new"},
	)
}

func TestCreateUseCase_Handle_Success(t *testing.T) {
	trafficSourceRepository, outgoingHostRepository := seedRepositories(t)

	result, err := newCreateUseCase(trafficSourceRepository, outgoingHostRepository).Handle(t.Context(), &outgoingHostUseCases.CreateInput{
		Value:           "  API.GitHub.com ",
		Protocol:        constants.OutgoingHostProtocolHttps,
		TrafficSourceId: "ts-1",
		TenantId:        "tenant-1",
	})

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if result.ID != "oh-new" || result.Value != "api.github.com" {
		t.Errorf("result = %+v, expected id oh-new with the normalized value api.github.com", result)
	}

	if result.TenantId != "tenant-1" || result.TrafficSourceId != "ts-1" {
		t.Errorf("TenantId/TrafficSourceId = %q/%q, expected tenant-1/ts-1", result.TenantId, result.TrafficSourceId)
	}

	if persisted, _ := outgoingHostRepository.FindById(t.Context(), "tenant-1", "oh-new"); persisted == nil {
		t.Error("expected the outgoing host to be persisted")
	}
}

// "API.Stripe.com" is the same host as the existing "api.stripe.com": the
// duplicate check must compare normalized values.
func TestCreateUseCase_Handle_AlreadyExists_AfterNormalization(t *testing.T) {
	trafficSourceRepository, outgoingHostRepository := seedRepositories(t)

	result, err := newCreateUseCase(trafficSourceRepository, outgoingHostRepository).Handle(t.Context(), &outgoingHostUseCases.CreateInput{
		Value:           "API.Stripe.com",
		Protocol:        constants.OutgoingHostProtocolHttps,
		TrafficSourceId: "ts-1",
		TenantId:        "tenant-1",
	})

	if result != nil {
		t.Errorf("expected nil result, got %+v", result)
	}

	assertDomainErrorKind(t, err, domainErrors.KindAlreadyExists)

	if err.Error() != entities.OutgoingHostAlreadyExists().Error() {
		t.Errorf("message = %q, expected the shared duplicate message %q", err.Error(), entities.OutgoingHostAlreadyExists().Error())
	}

	if notCreated, _ := outgoingHostRepository.FindById(t.Context(), "tenant-1", "oh-new"); notCreated != nil {
		t.Error("expected no new outgoing host to be created")
	}
}

// HTTP and HTTPS are two distinct instances of the same host value: the seed
// holds api.stripe.com over HTTPS, so the HTTP one must be created as well.
func TestCreateUseCase_Handle_SameValueOtherProtocol_Succeeds(t *testing.T) {
	trafficSourceRepository, outgoingHostRepository := seedRepositories(t)

	result, err := newCreateUseCase(trafficSourceRepository, outgoingHostRepository).Handle(t.Context(), &outgoingHostUseCases.CreateInput{
		Value:           "api.stripe.com",
		Protocol:        constants.OutgoingHostProtocolHttp,
		TrafficSourceId: "ts-1",
		TenantId:        "tenant-1",
	})

	if err != nil {
		t.Fatalf("expected the HTTP instance to be created alongside the HTTPS one, got %v", err)
	}

	if result.Protocol != constants.OutgoingHostProtocolHttp || result.Value != "api.stripe.com" {
		t.Errorf("expected api.stripe.com over HTTP, got %+v", result)
	}

	hosts, _ := outgoingHostRepository.FindAll(t.Context(), "tenant-1", "ts-1")

	if len(hosts) != 2 {
		t.Errorf("expected both the HTTP and HTTPS instances to exist, got %d hosts", len(hosts))
	}
}

func TestCreateUseCase_Handle_SameValueOnOtherTrafficSource_Succeeds(t *testing.T) {
	trafficSourceRepository, outgoingHostRepository := seedRepositories(t)
	trafficSourceRepository.Create(t.Context(), newTrafficSourceForTenant("ts-2", "tenant-1"))

	_, err := newCreateUseCase(trafficSourceRepository, outgoingHostRepository).Handle(t.Context(), &outgoingHostUseCases.CreateInput{
		Value:           "api.stripe.com",
		Protocol:        constants.OutgoingHostProtocolHttps,
		TrafficSourceId: "ts-2",
		TenantId:        "tenant-1",
	})

	if err != nil {
		t.Errorf("expected the same host to be allowed on another traffic source, got %v", err)
	}
}

func TestCreateUseCase_Handle_TrafficSourceNotFound(t *testing.T) {
	trafficSourceRepository, outgoingHostRepository := seedRepositories(t)

	_, err := newCreateUseCase(trafficSourceRepository, outgoingHostRepository).Handle(t.Context(), &outgoingHostUseCases.CreateInput{
		Value:           "api.github.com",
		Protocol:        constants.OutgoingHostProtocolHttps,
		TrafficSourceId: "does-not-exist",
		TenantId:        "tenant-1",
	})

	assertDomainErrorKind(t, err, domainErrors.KindNotFound)
}

// ts-other exists, but in tenant-2: it must look exactly like it doesn't exist.
func TestCreateUseCase_Handle_TrafficSourceFromOtherTenant(t *testing.T) {
	trafficSourceRepository, outgoingHostRepository := seedRepositories(t)

	_, err := newCreateUseCase(trafficSourceRepository, outgoingHostRepository).Handle(t.Context(), &outgoingHostUseCases.CreateInput{
		Value:           "api.github.com",
		Protocol:        constants.OutgoingHostProtocolHttps,
		TrafficSourceId: "ts-other",
		TenantId:        "tenant-1",
	})

	assertDomainErrorKind(t, err, domainErrors.KindNotFound)

	if len(outgoingHostRepository.data) != 2 {
		t.Errorf("expected nothing to be created, got %d outgoing hosts", len(outgoingHostRepository.data))
	}
}

func TestCreateUseCase_Handle_InvalidInput_PersistsNothing(t *testing.T) {
	cases := map[string]outgoingHostUseCases.CreateInput{
		"value with protocol": {Value: "https://api.github.com", Protocol: constants.OutgoingHostProtocolHttps},
		"value with path":     {Value: "api.github.com/repos", Protocol: constants.OutgoingHostProtocolHttps},
		"invalid protocol":    {Value: "api.github.com", Protocol: "FTP"},
	}

	for name, input := range cases {
		t.Run(name, func(t *testing.T) {
			trafficSourceRepository, outgoingHostRepository := seedRepositories(t)

			input.TrafficSourceId = "ts-1"
			input.TenantId = "tenant-1"

			result, err := newCreateUseCase(trafficSourceRepository, outgoingHostRepository).Handle(t.Context(), &input)

			if result != nil {
				t.Errorf("expected nil result, got %+v", result)
			}

			assertDomainErrorKind(t, err, domainErrors.KindInvalidInput)

			if len(outgoingHostRepository.data) != 2 {
				t.Errorf("expected nothing to be created, got %d outgoing hosts", len(outgoingHostRepository.data))
			}
		})
	}
}

func TestCreateUseCase_Handle_RepositoryFailures(t *testing.T) {
	failure := errors.New("repository failure")

	cases := map[string]func(*fakeTrafficSourceRepository, *fakeOutgoingHostRepository){
		"traffic source FindById": func(ts *fakeTrafficSourceRepository, _ *fakeOutgoingHostRepository) { ts.forcedFindByIdErr = failure },
		"outgoing host FindByProtocolAndValue": func(_ *fakeTrafficSourceRepository, oh *fakeOutgoingHostRepository) {
			oh.forcedFindByProtocolAndValueErr = failure
		},
		"outgoing host Create": func(_ *fakeTrafficSourceRepository, oh *fakeOutgoingHostRepository) { oh.forcedCreateErr = failure },
	}

	for name, force := range cases {
		t.Run(name, func(t *testing.T) {
			trafficSourceRepository, outgoingHostRepository := seedRepositories(t)
			force(trafficSourceRepository, outgoingHostRepository)

			_, err := newCreateUseCase(trafficSourceRepository, outgoingHostRepository).Handle(t.Context(), &outgoingHostUseCases.CreateInput{
				Value:           "api.github.com",
				Protocol:        constants.OutgoingHostProtocolHttps,
				TrafficSourceId: "ts-1",
				TenantId:        "tenant-1",
			})

			if !errors.Is(err, failure) {
				t.Errorf("err = %v, expected %v", err, failure)
			}
		})
	}
}

func TestCreateUseCase_Handle_PropagatesContext(t *testing.T) {
	trafficSourceRepository, outgoingHostRepository := seedRepositories(t)

	_, err := newCreateUseCase(trafficSourceRepository, outgoingHostRepository).Handle(taggedContext(t), &outgoingHostUseCases.CreateInput{
		Value:           "api.github.com",
		Protocol:        constants.OutgoingHostProtocolHttps,
		TrafficSourceId: "ts-1",
		TenantId:        "tenant-1",
	})

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	assertPropagated(t, "traffic source repository", trafficSourceRepository.contexts, 1) // FindById
	assertPropagated(t, "outgoing host repository", outgoingHostRepository.contexts, 2)   // FindByProtocolAndValue, Create
}
