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

func TestUpdateUseCase_Handle_Success(t *testing.T) {
	webhookRepository := newFakeWebhookRepository()
	originalUpdatedAt := time.Date(2023, 1, 1, 12, 0, 0, 0, time.UTC)
	webhookRepository.Create(t.Context(), &entities.Webhook{
		ID:              "wh-1",
		TenantId:        "tenant-1",
		TrafficSourceId: "ts-1",
		Level:           constants.WebhookLevelInfo,
		Type:            constants.WebhookTypeEmail,
		Value:           "old-value",
		UpdatedAt:       originalUpdatedAt,
	})

	fakeNow := time.Date(2024, 1, 1, 12, 0, 0, 0, time.UTC)
	newValue := "new-value"

	useCase := webhookUseCases.NewUpdateUseCase(webhookRepository, fakeDateGenerator{now: fakeNow})

	result, err := useCase.Handle(t.Context(), &webhookUseCases.UpdateInput{
		Value:     &newValue,
		TenantId:  "tenant-1",
		WebhookId: "wh-1",
	})

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if result.Value != newValue {
		t.Errorf("Value = %q, expected %q", result.Value, newValue)
	}

	if result.TenantId != "tenant-1" {
		t.Errorf("TenantId = %q, expected %q (should never change)", result.TenantId, "tenant-1")
	}

	if !result.UpdatedAt.Equal(fakeNow) {
		t.Errorf("UpdatedAt = %v, expected %v", result.UpdatedAt, fakeNow)
	}

	persisted, _ := webhookRepository.FindById(t.Context(), "tenant-1", "wh-1")

	if persisted.Value != newValue {
		t.Errorf("persisted Value = %q, expected %q", persisted.Value, newValue)
	}
}

func TestUpdateUseCase_Handle_WebhookNotFound(t *testing.T) {
	webhookRepository := newFakeWebhookRepository()

	useCase := webhookUseCases.NewUpdateUseCase(webhookRepository, fakeDateGenerator{now: time.Now()})

	newValue := "new-value"

	_, err := useCase.Handle(t.Context(), &webhookUseCases.UpdateInput{
		Value:     &newValue,
		TenantId:  "tenant-1",
		WebhookId: "does-not-exist",
	})

	var domainErr *domainErrors.DomainError

	if !errors.As(err, &domainErr) {
		t.Fatalf("expected a domainErrors.DomainError, got %v", err)
	}

	if domainErr.Kind != domainErrors.KindNotFound {
		t.Errorf("Kind = %v, expected %v", domainErr.Kind, domainErrors.KindNotFound)
	}
}

// The webhook exists, but in another tenant: it must look exactly like it
// doesn't exist, and must not be changed.
func TestUpdateUseCase_Handle_OtherTenant(t *testing.T) {
	webhookRepository := newFakeWebhookRepository()
	webhookRepository.Create(t.Context(), &entities.Webhook{
		ID:              "wh-1",
		TenantId:        "tenant-2",
		TrafficSourceId: "ts-1",
		Value:           "old-value",
	})

	useCase := webhookUseCases.NewUpdateUseCase(webhookRepository, fakeDateGenerator{now: time.Now()})

	newValue := "new-value"

	_, err := useCase.Handle(t.Context(), &webhookUseCases.UpdateInput{
		Value:     &newValue,
		TenantId:  "tenant-1",
		WebhookId: "wh-1",
	})

	var domainErr *domainErrors.DomainError

	if !errors.As(err, &domainErr) {
		t.Fatalf("expected a domainErrors.DomainError, got %v", err)
	}

	if domainErr.Kind != domainErrors.KindNotFound {
		t.Errorf("Kind = %v, expected %v", domainErr.Kind, domainErrors.KindNotFound)
	}

	stillOld, _ := webhookRepository.FindById(t.Context(), "tenant-2", "wh-1")

	if stillOld.Value != "old-value" {
		t.Errorf("Value = %q, expected %q (should not have changed)", stillOld.Value, "old-value")
	}
}

// Regression test for the self-conflict bug: updating a webhook without
// touching Level/Type must never collide with itself.
func TestUpdateUseCase_Handle_ValueOnlyChange_DoesNotConflictWithItself(t *testing.T) {
	webhookRepository := newFakeWebhookRepository()
	webhookRepository.Create(t.Context(), &entities.Webhook{
		ID:              "wh-1",
		TenantId:        "tenant-1",
		TrafficSourceId: "ts-1",
		Level:           constants.WebhookLevelInfo,
		Type:            constants.WebhookTypeEmail,
		Value:           "old-value",
	})

	useCase := webhookUseCases.NewUpdateUseCase(webhookRepository, fakeDateGenerator{now: time.Now()})

	newValue := "new-value"

	_, err := useCase.Handle(t.Context(), &webhookUseCases.UpdateInput{
		Value:     &newValue,
		TenantId:  "tenant-1",
		WebhookId: "wh-1",
	})

	if err != nil {
		t.Fatalf("expected no error when Level/Type don't change, got %v", err)
	}
}

// Same regression, but resending the same Level/Type explicitly instead of
// omitting them.
func TestUpdateUseCase_Handle_SameLevelAndType_DoesNotConflictWithItself(t *testing.T) {
	webhookRepository := newFakeWebhookRepository()
	webhookRepository.Create(t.Context(), &entities.Webhook{
		ID:              "wh-1",
		TenantId:        "tenant-1",
		TrafficSourceId: "ts-1",
		Level:           constants.WebhookLevelInfo,
		Type:            constants.WebhookTypeEmail,
	})

	useCase := webhookUseCases.NewUpdateUseCase(webhookRepository, fakeDateGenerator{now: time.Now()})

	sameLevel := constants.WebhookLevelInfo
	sameType := constants.WebhookTypeEmail

	_, err := useCase.Handle(t.Context(), &webhookUseCases.UpdateInput{
		Level:     &sameLevel,
		Type:      &sameType,
		TenantId:  "tenant-1",
		WebhookId: "wh-1",
	})

	if err != nil {
		t.Fatalf("expected no error when resending the same Level/Type, got %v", err)
	}
}

func TestUpdateUseCase_Handle_AlreadyExists(t *testing.T) {
	webhookRepository := newFakeWebhookRepository()
	webhookRepository.Create(t.Context(), &entities.Webhook{
		ID:              "wh-1",
		TenantId:        "tenant-1",
		TrafficSourceId: "ts-1",
		Level:           constants.WebhookLevelInfo,
		Type:            constants.WebhookTypeEmail,
	})
	webhookRepository.Create(t.Context(), &entities.Webhook{
		ID:              "wh-2",
		TenantId:        "tenant-1",
		TrafficSourceId: "ts-1",
		Level:           constants.WebhookLevelInfo,
		Type:            constants.WebhookTypeSms,
	})

	useCase := webhookUseCases.NewUpdateUseCase(webhookRepository, fakeDateGenerator{now: time.Now()})

	takenType := constants.WebhookTypeSms

	_, err := useCase.Handle(t.Context(), &webhookUseCases.UpdateInput{
		Type:      &takenType, // wh-1 tries to take wh-2's (Level, Type)
		TenantId:  "tenant-1",
		WebhookId: "wh-1",
	})

	var domainErr *domainErrors.DomainError

	if !errors.As(err, &domainErr) {
		t.Fatalf("expected a domainErrors.DomainError, got %v", err)
	}

	if domainErr.Kind != domainErrors.KindAlreadyExists {
		t.Errorf("Kind = %v, expected %v", domainErr.Kind, domainErrors.KindAlreadyExists)
	}

	stillOld, _ := webhookRepository.FindById(t.Context(), "tenant-1", "wh-1")

	if stillOld.Type != constants.WebhookTypeEmail {
		t.Errorf("Type = %q, expected %q (should not have changed)", stillOld.Type, constants.WebhookTypeEmail)
	}
}

func TestUpdateUseCase_Handle_WebhookFindByIdFailure(t *testing.T) {
	webhookRepository := newFakeWebhookRepository()
	webhookRepository.forcedFindByIdErr = errors.New("repository failure")

	useCase := webhookUseCases.NewUpdateUseCase(webhookRepository, fakeDateGenerator{now: time.Now()})

	newValue := "new-value"

	_, err := useCase.Handle(t.Context(), &webhookUseCases.UpdateInput{
		Value:     &newValue,
		TenantId:  "tenant-1",
		WebhookId: "wh-1",
	})

	if !errors.Is(err, webhookRepository.forcedFindByIdErr) {
		t.Errorf("err = %v, expected %v", err, webhookRepository.forcedFindByIdErr)
	}
}

func TestUpdateUseCase_Handle_FindByLevelFailure(t *testing.T) {
	webhookRepository := newFakeWebhookRepository()
	webhookRepository.Create(t.Context(), &entities.Webhook{
		ID:              "wh-1",
		TenantId:        "tenant-1",
		TrafficSourceId: "ts-1",
		Level:           constants.WebhookLevelInfo,
		Type:            constants.WebhookTypeEmail,
	})
	webhookRepository.forcedFindByLevelErr = errors.New("repository failure")

	useCase := webhookUseCases.NewUpdateUseCase(webhookRepository, fakeDateGenerator{now: time.Now()})

	// Type must actually change here -- if Level/Type stayed the same, the
	// duplicate check (and this forced failure) would never even run.
	newType := constants.WebhookTypeSms

	_, err := useCase.Handle(t.Context(), &webhookUseCases.UpdateInput{
		Type:      &newType,
		TenantId:  "tenant-1",
		WebhookId: "wh-1",
	})

	if !errors.Is(err, webhookRepository.forcedFindByLevelErr) {
		t.Errorf("err = %v, expected %v", err, webhookRepository.forcedFindByLevelErr)
	}
}

func TestUpdateUseCase_Handle_UpdateFailure(t *testing.T) {
	webhookRepository := newFakeWebhookRepository()
	webhookRepository.Create(t.Context(), &entities.Webhook{ID: "wh-1", TenantId: "tenant-1", TrafficSourceId: "ts-1"})
	webhookRepository.forcedUpdateErr = errors.New("failed to persist")

	useCase := webhookUseCases.NewUpdateUseCase(webhookRepository, fakeDateGenerator{now: time.Now()})

	newValue := "new-value"

	_, err := useCase.Handle(t.Context(), &webhookUseCases.UpdateInput{
		Value:     &newValue,
		TenantId:  "tenant-1",
		WebhookId: "wh-1",
	})

	if !errors.Is(err, webhookRepository.forcedUpdateErr) {
		t.Errorf("err = %v, expected %v", err, webhookRepository.forcedUpdateErr)
	}
}

// The entity rejects invalid input atomically; the use case must surface that
// as InvalidInput and leave the stored webhook exactly as it was.
func TestUpdateUseCase_Handle_InvalidInput_ChangesNothing(t *testing.T) {
	newValue := "https://new-value.com"
	invalidLevel := constants.WebhookLevel("BANANA")
	invalidType := constants.WebhookType("WHATSAPP")
	blankValue := "   "

	cases := []struct {
		name  string
		input webhookUseCases.UpdateInput
	}{
		{"valid value with invalid level", webhookUseCases.UpdateInput{Value: &newValue, Level: &invalidLevel}},
		{"invalid type", webhookUseCases.UpdateInput{Type: &invalidType}},
		{"blank value", webhookUseCases.UpdateInput{Value: &blankValue}},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			originalUpdatedAt := time.Date(2023, 1, 1, 12, 0, 0, 0, time.UTC)

			webhookRepository := newFakeWebhookRepository()
			webhookRepository.Create(t.Context(), &entities.Webhook{
				ID:              "wh-1",
				TenantId:        "tenant-1",
				TrafficSourceId: "ts-1",
				Level:           constants.WebhookLevelInfo,
				Type:            constants.WebhookTypeEmail,
				Value:           "old-value",
				UpdatedAt:       originalUpdatedAt,
			})

			useCase := webhookUseCases.NewUpdateUseCase(webhookRepository, fakeDateGenerator{now: time.Now()})

			input := c.input
			input.TenantId = "tenant-1"
			input.WebhookId = "wh-1"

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

			stored, _ := webhookRepository.FindById(t.Context(), "tenant-1", "wh-1")

			if stored.Level != constants.WebhookLevelInfo || stored.Type != constants.WebhookTypeEmail || stored.Value != "old-value" {
				t.Errorf("stored webhook was modified: %+v", stored)
			}

			if !stored.UpdatedAt.Equal(originalUpdatedAt) {
				t.Errorf("UpdatedAt = %v, expected %v (should stay unchanged)", stored.UpdatedAt, originalUpdatedAt)
			}
		})
	}
}

func TestUpdateUseCase_Handle_PropagatesContext(t *testing.T) {
	_, webhookRepository := seedWebhookRepositories(t)

	newType := constants.WebhookTypeSms

	_, err := webhookUseCases.NewUpdateUseCase(webhookRepository, fakeDateGenerator{now: time.Now()}).Handle(
		taggedContext(t),
		&webhookUseCases.UpdateInput{Type: &newType, TenantId: "tenant-1", WebhookId: "wh-1"},
	)

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	assertPropagated(t, "webhook repository", webhookRepository.contexts, 3) // FindById, FindByLevel, Update
}
