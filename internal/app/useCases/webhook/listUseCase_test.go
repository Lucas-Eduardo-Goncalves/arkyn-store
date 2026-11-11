package webhookUseCases_test

import (
	"errors"
	"testing"

	webhookUseCases "github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/app/useCases/webhook"
	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/entities"
	domainErrors "github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/errors"
)

func TestListUseCase_Handle_ReturnsOnlyBelongingToTrafficSource(t *testing.T) {
	trafficSourceRepository := newFakeTrafficSourceRepository()
	trafficSourceRepository.Create(t.Context(), &entities.TrafficSource{ID: "ts-1", TenantId: "tenant-1"})

	webhookRepository := newFakeWebhookRepository()
	webhookRepository.Create(t.Context(), &entities.Webhook{ID: "wh-1", TenantId: "tenant-1", TrafficSourceId: "ts-1"})
	webhookRepository.Create(t.Context(), &entities.Webhook{ID: "wh-2", TenantId: "tenant-1", TrafficSourceId: "ts-1"})
	webhookRepository.Create(t.Context(), &entities.Webhook{ID: "wh-3", TenantId: "tenant-1", TrafficSourceId: "ts-2"})

	useCase := webhookUseCases.NewListUseCase(trafficSourceRepository, webhookRepository)

	result, err := useCase.Handle(t.Context(), "tenant-1", "ts-1")

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if len(result) != 2 {
		t.Fatalf("expected 2 webhooks, got %d", len(result))
	}

	for _, webhook := range result {
		if webhook.TrafficSourceId != "ts-1" {
			t.Errorf("got a webhook belonging to %q, expected only ts-1's", webhook.TrafficSourceId)
		}
	}
}

func TestListUseCase_Handle_NoWebhooks(t *testing.T) {
	trafficSourceRepository := newFakeTrafficSourceRepository()
	trafficSourceRepository.Create(t.Context(), &entities.TrafficSource{ID: "ts-1", TenantId: "tenant-1"})

	webhookRepository := newFakeWebhookRepository()

	useCase := webhookUseCases.NewListUseCase(trafficSourceRepository, webhookRepository)

	result, err := useCase.Handle(t.Context(), "tenant-1", "ts-1")

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if len(result) != 0 {
		t.Errorf("expected no webhooks, got %d", len(result))
	}
}

func TestListUseCase_Handle_TrafficSourceNotFound(t *testing.T) {
	trafficSourceRepository := newFakeTrafficSourceRepository()
	webhookRepository := newFakeWebhookRepository()

	useCase := webhookUseCases.NewListUseCase(trafficSourceRepository, webhookRepository)

	_, err := useCase.Handle(t.Context(), "tenant-1", "does-not-exist")

	var domainErr *domainErrors.DomainError

	if !errors.As(err, &domainErr) {
		t.Fatalf("expected a domainErrors.DomainError, got %v", err)
	}

	if domainErr.Kind != domainErrors.KindNotFound {
		t.Errorf("Kind = %v, expected %v", domainErr.Kind, domainErrors.KindNotFound)
	}
}

// The traffic source (and its webhooks) exist, but in another tenant: the
// caller must get NotFound, never the other tenant's webhooks.
func TestListUseCase_Handle_TrafficSourceFromOtherTenant(t *testing.T) {
	trafficSourceRepository := newFakeTrafficSourceRepository()
	trafficSourceRepository.Create(t.Context(), &entities.TrafficSource{ID: "ts-1", TenantId: "tenant-2"})

	webhookRepository := newFakeWebhookRepository()
	webhookRepository.Create(t.Context(), &entities.Webhook{ID: "wh-1", TenantId: "tenant-2", TrafficSourceId: "ts-1"})

	useCase := webhookUseCases.NewListUseCase(trafficSourceRepository, webhookRepository)

	result, err := useCase.Handle(t.Context(), "tenant-1", "ts-1")

	if result != nil {
		t.Errorf("expected nil result, got %v", result)
	}

	var domainErr *domainErrors.DomainError

	if !errors.As(err, &domainErr) {
		t.Fatalf("expected a domainErrors.DomainError, got %v", err)
	}

	if domainErr.Kind != domainErrors.KindNotFound {
		t.Errorf("Kind = %v, expected %v", domainErr.Kind, domainErrors.KindNotFound)
	}
}

func TestListUseCase_Handle_TrafficSourceFindByIdFailure(t *testing.T) {
	trafficSourceRepository := newFakeTrafficSourceRepository()
	trafficSourceRepository.forcedFindByIdErr = errors.New("repository failure")

	webhookRepository := newFakeWebhookRepository()

	useCase := webhookUseCases.NewListUseCase(trafficSourceRepository, webhookRepository)

	_, err := useCase.Handle(t.Context(), "tenant-1", "ts-1")

	if !errors.Is(err, trafficSourceRepository.forcedFindByIdErr) {
		t.Errorf("err = %v, expected %v", err, trafficSourceRepository.forcedFindByIdErr)
	}
}

func TestListUseCase_Handle_FindAllFailure(t *testing.T) {
	trafficSourceRepository := newFakeTrafficSourceRepository()
	trafficSourceRepository.Create(t.Context(), &entities.TrafficSource{ID: "ts-1", TenantId: "tenant-1"})

	webhookRepository := newFakeWebhookRepository()
	webhookRepository.forcedFindAllErr = errors.New("repository failure")

	useCase := webhookUseCases.NewListUseCase(trafficSourceRepository, webhookRepository)

	_, err := useCase.Handle(t.Context(), "tenant-1", "ts-1")

	if !errors.Is(err, webhookRepository.forcedFindAllErr) {
		t.Errorf("err = %v, expected %v", err, webhookRepository.forcedFindAllErr)
	}
}

func TestListUseCase_Handle_PropagatesContext(t *testing.T) {
	trafficSourceRepository, webhookRepository := seedWebhookRepositories(t)

	_, err := webhookUseCases.NewListUseCase(trafficSourceRepository, webhookRepository).Handle(taggedContext(t), "tenant-1", "ts-1")

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	assertPropagated(t, "traffic source repository", trafficSourceRepository.contexts, 1) // FindById
	assertPropagated(t, "webhook repository", webhookRepository.contexts, 1)              // FindAll
}
