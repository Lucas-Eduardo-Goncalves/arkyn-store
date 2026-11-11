package webhookUseCases_test

import (
	"errors"
	"testing"

	webhookUseCases "github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/app/useCases/webhook"
	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/constants"
	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/entities"
	domainErrors "github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/errors"
)

func TestListByIdUseCase_Handle_Success(t *testing.T) {
	webhookRepository := newFakeWebhookRepository()
	webhookRepository.Create(t.Context(), &entities.Webhook{
		ID:       "wh-1",
		TenantId: "tenant-1",
		Type:     constants.WebhookTypeEmail,
		Value:    "https://example.com",
	})

	useCase := webhookUseCases.NewListByIdUseCase(webhookRepository)

	result, err := useCase.Handle(t.Context(), "tenant-1", "wh-1")

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if result.ID != "wh-1" {
		t.Errorf("ID = %q, expected %q", result.ID, "wh-1")
	}

	if result.Type != constants.WebhookTypeEmail {
		t.Errorf("Type = %q, expected %q", result.Type, constants.WebhookTypeEmail)
	}
}

func TestListByIdUseCase_Handle_NotFound(t *testing.T) {
	webhookRepository := newFakeWebhookRepository()
	useCase := webhookUseCases.NewListByIdUseCase(webhookRepository)

	_, err := useCase.Handle(t.Context(), "tenant-1", "does-not-exist")

	var domainErr *domainErrors.DomainError

	if !errors.As(err, &domainErr) {
		t.Fatalf("expected a domainErrors.DomainError, got %v", err)
	}

	if domainErr.Kind != domainErrors.KindNotFound {
		t.Errorf("Kind = %v, expected %v", domainErr.Kind, domainErrors.KindNotFound)
	}
}

// The webhook exists, but in another tenant: it must look exactly like it
// doesn't exist.
func TestListByIdUseCase_Handle_OtherTenant(t *testing.T) {
	webhookRepository := newFakeWebhookRepository()
	webhookRepository.Create(t.Context(), &entities.Webhook{ID: "wh-1", TenantId: "tenant-2"})

	useCase := webhookUseCases.NewListByIdUseCase(webhookRepository)

	result, err := useCase.Handle(t.Context(), "tenant-1", "wh-1")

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

func TestListByIdUseCase_Handle_RepositoryFailure(t *testing.T) {
	webhookRepository := newFakeWebhookRepository()
	webhookRepository.forcedFindByIdErr = errors.New("repository failure")

	useCase := webhookUseCases.NewListByIdUseCase(webhookRepository)

	_, err := useCase.Handle(t.Context(), "tenant-1", "wh-1")

	if !errors.Is(err, webhookRepository.forcedFindByIdErr) {
		t.Errorf("err = %v, expected %v", err, webhookRepository.forcedFindByIdErr)
	}
}

func TestListByIdUseCase_Handle_PropagatesContext(t *testing.T) {
	_, webhookRepository := seedWebhookRepositories(t)

	_, err := webhookUseCases.NewListByIdUseCase(webhookRepository).Handle(taggedContext(t), "tenant-1", "wh-1")

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	assertPropagated(t, "webhook repository", webhookRepository.contexts, 1) // FindById
}
