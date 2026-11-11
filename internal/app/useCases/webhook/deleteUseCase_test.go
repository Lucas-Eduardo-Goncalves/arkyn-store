package webhookUseCases_test

import (
	"errors"
	"testing"

	webhookUseCases "github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/app/useCases/webhook"
	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/entities"
	domainErrors "github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/errors"
)

func TestDeleteUseCase_Handle_Success(t *testing.T) {
	webhookRepository := newFakeWebhookRepository()
	webhookRepository.Create(t.Context(), &entities.Webhook{ID: "wh-1", TenantId: "tenant-1"})

	useCase := webhookUseCases.NewDeleteUseCase(webhookRepository)

	err := useCase.Handle(t.Context(), "tenant-1", "wh-1")

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	deleted, _ := webhookRepository.FindById(t.Context(), "tenant-1", "wh-1")

	if deleted != nil {
		t.Error("expected webhook to be deleted, but it still exists")
	}
}

func TestDeleteUseCase_Handle_NotFound(t *testing.T) {
	webhookRepository := newFakeWebhookRepository()
	useCase := webhookUseCases.NewDeleteUseCase(webhookRepository)

	err := useCase.Handle(t.Context(), "tenant-1", "does-not-exist")

	var domainErr *domainErrors.DomainError

	if !errors.As(err, &domainErr) {
		t.Fatalf("expected a domainErrors.DomainError, got %v", err)
	}

	if domainErr.Kind != domainErrors.KindNotFound {
		t.Errorf("Kind = %v, expected %v", domainErr.Kind, domainErrors.KindNotFound)
	}
}

// The webhook exists, but in another tenant: it must look exactly like it
// doesn't exist, and must not be deleted.
func TestDeleteUseCase_Handle_OtherTenant(t *testing.T) {
	webhookRepository := newFakeWebhookRepository()
	webhookRepository.Create(t.Context(), &entities.Webhook{ID: "wh-1", TenantId: "tenant-2"})

	useCase := webhookUseCases.NewDeleteUseCase(webhookRepository)

	err := useCase.Handle(t.Context(), "tenant-1", "wh-1")

	var domainErr *domainErrors.DomainError

	if !errors.As(err, &domainErr) {
		t.Fatalf("expected a domainErrors.DomainError, got %v", err)
	}

	if domainErr.Kind != domainErrors.KindNotFound {
		t.Errorf("Kind = %v, expected %v", domainErr.Kind, domainErrors.KindNotFound)
	}

	stillThere, _ := webhookRepository.FindById(t.Context(), "tenant-2", "wh-1")

	if stillThere == nil {
		t.Error("expected webhook to still exist in its own tenant, but it was deleted")
	}
}

func TestDeleteUseCase_Handle_FindByIdFailure(t *testing.T) {
	webhookRepository := newFakeWebhookRepository()
	webhookRepository.forcedFindByIdErr = errors.New("repository failure")

	useCase := webhookUseCases.NewDeleteUseCase(webhookRepository)

	err := useCase.Handle(t.Context(), "tenant-1", "wh-1")

	if !errors.Is(err, webhookRepository.forcedFindByIdErr) {
		t.Errorf("err = %v, expected %v", err, webhookRepository.forcedFindByIdErr)
	}
}

func TestDeleteUseCase_Handle_DeleteFailure(t *testing.T) {
	webhookRepository := newFakeWebhookRepository()
	webhookRepository.Create(t.Context(), &entities.Webhook{ID: "wh-1", TenantId: "tenant-1"})
	webhookRepository.forcedDeleteErr = errors.New("failed to delete")

	useCase := webhookUseCases.NewDeleteUseCase(webhookRepository)

	err := useCase.Handle(t.Context(), "tenant-1", "wh-1")

	if !errors.Is(err, webhookRepository.forcedDeleteErr) {
		t.Errorf("err = %v, expected %v", err, webhookRepository.forcedDeleteErr)
	}
}

func TestDeleteUseCase_Handle_PropagatesContext(t *testing.T) {
	_, webhookRepository := seedWebhookRepositories(t)

	err := webhookUseCases.NewDeleteUseCase(webhookRepository).Handle(taggedContext(t), "tenant-1", "wh-1")

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	assertPropagated(t, "webhook repository", webhookRepository.contexts, 2) // FindById, Delete
}
