package webhookUseCases_test

import (
	"errors"
	"testing"
	"time"

	webhookUseCases "github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/app/useCases/webhook"
	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/constants"
	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/entities"
	domainErrors "github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/errors"
)

func TestCreateUseCase_Handle_Success(t *testing.T) {
	trafficSourceRepository := newFakeTrafficSourceRepository()
	trafficSourceRepository.Create(t.Context(), &entities.TrafficSource{ID: "ts-1", TenantId: "tenant-1"})

	webhookRepository := newFakeWebhookRepository()

	fakeId := "wh-1"
	fakeNow := time.Date(2024, 1, 1, 12, 0, 0, 0, time.UTC)

	useCase := webhookUseCases.NewCreateUseCase(
		trafficSourceRepository,
		webhookRepository,
		fakeDateGenerator{now: fakeNow},
		fakeUuidGenerator{id: fakeId},
	)

	result, err := useCase.Handle(t.Context(), &webhookUseCases.CreateInput{
		Level:           constants.WebhookLevelInfo,
		Type:            constants.WebhookTypeEmail,
		Value:           "https://example.com",
		TenantId:        "tenant-1",
		TrafficSourceId: "ts-1",
	})

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if result.ID != fakeId {
		t.Errorf("ID = %q, expected %q", result.ID, fakeId)
	}

	if result.Level != constants.WebhookLevelInfo {
		t.Errorf("Level = %q, expected %q", result.Level, constants.WebhookLevelInfo)
	}

	if result.Type != constants.WebhookTypeEmail {
		t.Errorf("Type = %q, expected %q", result.Type, constants.WebhookTypeEmail)
	}

	if !result.CreatedAt.Equal(fakeNow) {
		t.Errorf("CreatedAt = %v, expected %v", result.CreatedAt, fakeNow)
	}

	persisted, _ := webhookRepository.FindById(t.Context(), "tenant-1", fakeId)

	if persisted == nil {
		t.Error("expected webhook to be persisted, but it wasn't found")
	}
}

// The webhook must inherit tenant and parent from the traffic source that was
// loaded within the tenant -- never from anywhere else.
func TestCreateUseCase_Handle_InheritsTenantAndParentFromTrafficSource(t *testing.T) {
	trafficSourceRepository := newFakeTrafficSourceRepository()
	trafficSourceRepository.Create(t.Context(), &entities.TrafficSource{ID: "ts-1", TenantId: "tenant-1"})

	useCase := webhookUseCases.NewCreateUseCase(
		trafficSourceRepository,
		newFakeWebhookRepository(),
		fakeDateGenerator{now: time.Now()},
		fakeUuidGenerator{id: "wh-1"},
	)

	result, err := useCase.Handle(t.Context(), &webhookUseCases.CreateInput{
		Level:           constants.WebhookLevelInfo,
		Type:            constants.WebhookTypeEmail,
		Value:           "https://example.com",
		TenantId:        "tenant-1",
		TrafficSourceId: "ts-1",
	})

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if result.TenantId != "tenant-1" {
		t.Errorf("TenantId = %q, expected %q", result.TenantId, "tenant-1")
	}

	if result.TrafficSourceId != "ts-1" {
		t.Errorf("TrafficSourceId = %q, expected %q", result.TrafficSourceId, "ts-1")
	}
}

func TestCreateUseCase_Handle_TrafficSourceNotFound(t *testing.T) {
	trafficSourceRepository := newFakeTrafficSourceRepository()
	webhookRepository := newFakeWebhookRepository()

	useCase := webhookUseCases.NewCreateUseCase(
		trafficSourceRepository,
		webhookRepository,
		fakeDateGenerator{now: time.Now()},
		fakeUuidGenerator{id: "wh-1"},
	)

	_, err := useCase.Handle(t.Context(), &webhookUseCases.CreateInput{
		Level:           constants.WebhookLevelInfo,
		Type:            constants.WebhookTypeEmail,
		Value:           "https://example.com",
		TenantId:        "tenant-1",
		TrafficSourceId: "does-not-exist",
	})

	var domainErr *domainErrors.DomainError

	if !errors.As(err, &domainErr) {
		t.Fatalf("expected a domainErrors.DomainError, got %v", err)
	}

	if domainErr.Kind != domainErrors.KindNotFound {
		t.Errorf("Kind = %v, expected %v", domainErr.Kind, domainErrors.KindNotFound)
	}
}

// The traffic source exists, but in another tenant: it must look exactly
// like it doesn't exist, and no webhook may be created under it.
func TestCreateUseCase_Handle_TrafficSourceFromOtherTenant(t *testing.T) {
	trafficSourceRepository := newFakeTrafficSourceRepository()
	trafficSourceRepository.Create(t.Context(), &entities.TrafficSource{ID: "ts-1", TenantId: "tenant-2"})

	webhookRepository := newFakeWebhookRepository()

	useCase := webhookUseCases.NewCreateUseCase(
		trafficSourceRepository,
		webhookRepository,
		fakeDateGenerator{now: time.Now()},
		fakeUuidGenerator{id: "wh-1"},
	)

	_, err := useCase.Handle(t.Context(), &webhookUseCases.CreateInput{
		Level:           constants.WebhookLevelInfo,
		Type:            constants.WebhookTypeEmail,
		Value:           "https://example.com",
		TenantId:        "tenant-1",
		TrafficSourceId: "ts-1",
	})

	var domainErr *domainErrors.DomainError

	if !errors.As(err, &domainErr) {
		t.Fatalf("expected a domainErrors.DomainError, got %v", err)
	}

	if domainErr.Kind != domainErrors.KindNotFound {
		t.Errorf("Kind = %v, expected %v", domainErr.Kind, domainErrors.KindNotFound)
	}

	if len(webhookRepository.data) != 0 {
		t.Errorf("expected no webhook to be created, got %d", len(webhookRepository.data))
	}
}

func TestCreateUseCase_Handle_TrafficSourceFindByIdFailure(t *testing.T) {
	trafficSourceRepository := newFakeTrafficSourceRepository()
	trafficSourceRepository.forcedFindByIdErr = errors.New("repository failure")

	webhookRepository := newFakeWebhookRepository()

	useCase := webhookUseCases.NewCreateUseCase(
		trafficSourceRepository,
		webhookRepository,
		fakeDateGenerator{now: time.Now()},
		fakeUuidGenerator{id: "wh-1"},
	)

	_, err := useCase.Handle(t.Context(), &webhookUseCases.CreateInput{
		Level:           constants.WebhookLevelInfo,
		Type:            constants.WebhookTypeEmail,
		Value:           "https://example.com",
		TenantId:        "tenant-1",
		TrafficSourceId: "ts-1",
	})

	if !errors.Is(err, trafficSourceRepository.forcedFindByIdErr) {
		t.Errorf("err = %v, expected %v", err, trafficSourceRepository.forcedFindByIdErr)
	}
}

func TestCreateUseCase_Handle_AlreadyExists(t *testing.T) {
	trafficSourceRepository := newFakeTrafficSourceRepository()
	trafficSourceRepository.Create(t.Context(), &entities.TrafficSource{ID: "ts-1", TenantId: "tenant-1"})

	webhookRepository := newFakeWebhookRepository()
	webhookRepository.Create(t.Context(), &entities.Webhook{
		ID:              "wh-existing",
		TenantId:        "tenant-1",
		TrafficSourceId: "ts-1",
		Level:           constants.WebhookLevelInfo,
		Type:            constants.WebhookTypeEmail,
	})

	useCase := webhookUseCases.NewCreateUseCase(
		trafficSourceRepository,
		webhookRepository,
		fakeDateGenerator{now: time.Now()},
		fakeUuidGenerator{id: "wh-new"},
	)

	result, err := useCase.Handle(t.Context(), &webhookUseCases.CreateInput{
		Level:           constants.WebhookLevelInfo,
		Type:            constants.WebhookTypeEmail,
		Value:           "https://example.com",
		TenantId:        "tenant-1",
		TrafficSourceId: "ts-1",
	})

	if result != nil {
		t.Errorf("expected nil result, got %v", result)
	}

	var domainErr *domainErrors.DomainError

	if !errors.As(err, &domainErr) {
		t.Fatalf("expected a domainErrors.DomainError, got %v", err)
	}

	if domainErr.Kind != domainErrors.KindAlreadyExists {
		t.Errorf("Kind = %v, expected %v", domainErr.Kind, domainErrors.KindAlreadyExists)
	}

	notCreated, _ := webhookRepository.FindById(t.Context(), "tenant-1", "wh-new")

	if notCreated != nil {
		t.Error("expected no new webhook to be created")
	}
}

func TestCreateUseCase_Handle_FindByLevelFailure(t *testing.T) {
	trafficSourceRepository := newFakeTrafficSourceRepository()
	trafficSourceRepository.Create(t.Context(), &entities.TrafficSource{ID: "ts-1", TenantId: "tenant-1"})

	webhookRepository := newFakeWebhookRepository()
	webhookRepository.forcedFindByLevelErr = errors.New("repository failure")

	useCase := webhookUseCases.NewCreateUseCase(
		trafficSourceRepository,
		webhookRepository,
		fakeDateGenerator{now: time.Now()},
		fakeUuidGenerator{id: "wh-1"},
	)

	_, err := useCase.Handle(t.Context(), &webhookUseCases.CreateInput{
		Level:           constants.WebhookLevelInfo,
		Type:            constants.WebhookTypeEmail,
		Value:           "https://example.com",
		TenantId:        "tenant-1",
		TrafficSourceId: "ts-1",
	})

	if !errors.Is(err, webhookRepository.forcedFindByLevelErr) {
		t.Errorf("err = %v, expected %v", err, webhookRepository.forcedFindByLevelErr)
	}
}

func TestCreateUseCase_Handle_CreateFailure(t *testing.T) {
	trafficSourceRepository := newFakeTrafficSourceRepository()
	trafficSourceRepository.Create(t.Context(), &entities.TrafficSource{ID: "ts-1", TenantId: "tenant-1"})

	webhookRepository := newFakeWebhookRepository()
	webhookRepository.forcedCreateErr = errors.New("failed to persist")

	useCase := webhookUseCases.NewCreateUseCase(
		trafficSourceRepository,
		webhookRepository,
		fakeDateGenerator{now: time.Now()},
		fakeUuidGenerator{id: "wh-1"},
	)

	_, err := useCase.Handle(t.Context(), &webhookUseCases.CreateInput{
		Level:           constants.WebhookLevelInfo,
		Type:            constants.WebhookTypeEmail,
		Value:           "https://example.com",
		TenantId:        "tenant-1",
		TrafficSourceId: "ts-1",
	})

	if !errors.Is(err, webhookRepository.forcedCreateErr) {
		t.Errorf("err = %v, expected %v", err, webhookRepository.forcedCreateErr)
	}
}

// The entity rejects invalid input; the use case must surface that as
// InvalidInput and persist nothing.
func TestCreateUseCase_Handle_InvalidInput_PersistsNothing(t *testing.T) {
	cases := []struct {
		name  string
		input webhookUseCases.CreateInput
	}{
		{"invalid level", webhookUseCases.CreateInput{Level: "BANANA", Type: constants.WebhookTypeEmail, Value: "ops@example.com"}},
		{"invalid type", webhookUseCases.CreateInput{Level: constants.WebhookLevelInfo, Type: "WHATSAPP", Value: "ops@example.com"}},
		{"blank value", webhookUseCases.CreateInput{Level: constants.WebhookLevelInfo, Type: constants.WebhookTypeEmail, Value: "   "}},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			trafficSourceRepository := newFakeTrafficSourceRepository()
			trafficSourceRepository.Create(t.Context(), &entities.TrafficSource{ID: "ts-1", TenantId: "tenant-1"})

			webhookRepository := newFakeWebhookRepository()

			useCase := webhookUseCases.NewCreateUseCase(
				trafficSourceRepository,
				webhookRepository,
				fakeDateGenerator{now: time.Now()},
				fakeUuidGenerator{id: "wh-1"},
			)

			input := c.input
			input.TenantId = "tenant-1"
			input.TrafficSourceId = "ts-1"

			result, err := useCase.Handle(t.Context(), &input)

			if result != nil {
				t.Errorf("expected nil result, got %+v", result)
			}

			var domainErr *domainErrors.DomainError

			if !errors.As(err, &domainErr) {
				t.Fatalf("expected a domainErrors.DomainError, got %v", err)
			}

			if domainErr.Kind != domainErrors.KindInvalidInput {
				t.Errorf("Kind = %v, expected %v", domainErr.Kind, domainErrors.KindInvalidInput)
			}

			if len(webhookRepository.data) != 0 {
				t.Errorf("expected nothing to be persisted, got %d webhooks", len(webhookRepository.data))
			}
		})
	}
}

func TestCreateUseCase_Handle_PropagatesContext(t *testing.T) {
	trafficSourceRepository, webhookRepository := seedWebhookRepositories(t)

	useCase := webhookUseCases.NewCreateUseCase(trafficSourceRepository, webhookRepository, fakeDateGenerator{now: time.Now()}, fakeUuidGenerator{id: "wh-2"})

	_, err := useCase.Handle(taggedContext(t), &webhookUseCases.CreateInput{
		Level:           constants.WebhookLevelFatal,
		Type:            constants.WebhookTypeSms,
		Value:           "+5511999999999",
		TenantId:        "tenant-1",
		TrafficSourceId: "ts-1",
	})

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	assertPropagated(t, "traffic source repository", trafficSourceRepository.contexts, 1) // FindById
	assertPropagated(t, "webhook repository", webhookRepository.contexts, 2)              // FindByLevel, Create
}
