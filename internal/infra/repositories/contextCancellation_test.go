package repositories_test

import (
	"context"
	"errors"
	"testing"

	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/constants"
	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/infra/repositories"
)

func canceledContext(t *testing.T) context.Context {
	t.Helper()

	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	return ctx
}

func assertCanceled(t *testing.T, err error) {
	t.Helper()

	if !errors.Is(err, context.Canceled) {
		t.Errorf("err = %v, expected context.Canceled", err)
	}
}

// Every operation must hand the context to GORM (db.WithContext): a canceled
// context aborts the query, and writes leave the database untouched.
func TestTrafficSourceGormRepository_CanceledContext(t *testing.T) {
	db := newTestDatabase(t)
	repository := repositories.NewTrafficSourceGormRepository(db)

	existing := newTrafficSource("ts-1", "tenant-1", "a.com", baseTime)
	mustCreateTrafficSource(t, db, existing)

	ctx := canceledContext(t)

	t.Run("FindAll", func(t *testing.T) {
		_, err := repository.FindAll(ctx, "tenant-1")
		assertCanceled(t, err)
	})

	t.Run("FindById", func(t *testing.T) {
		_, err := repository.FindById(ctx, "tenant-1", "ts-1")
		assertCanceled(t, err)
	})

	t.Run("FindByDomain", func(t *testing.T) {
		_, err := repository.FindByDomain(ctx, "tenant-1", "a.com")
		assertCanceled(t, err)
	})

	t.Run("Create", func(t *testing.T) {
		err := repository.Create(ctx, newTrafficSource("ts-2", "tenant-1", "b.com", baseTime))
		assertCanceled(t, err)

		if notCreated, _ := repository.FindById(t.Context(), "tenant-1", "ts-2"); notCreated != nil {
			t.Errorf("expected nothing to be inserted, got %+v", notCreated)
		}
	})

	t.Run("Update", func(t *testing.T) {
		changed := newTrafficSource("ts-1", "tenant-1", "changed.com", baseTime)
		err := repository.Update(ctx, changed)
		assertCanceled(t, err)

		if current, _ := repository.FindById(t.Context(), "tenant-1", "ts-1"); current.TrafficDomain != "a.com" {
			t.Errorf("expected the row to stay unchanged, got %+v", current)
		}
	})

	t.Run("Delete", func(t *testing.T) {
		err := repository.Delete(ctx, existing)
		assertCanceled(t, err)

		if current, _ := repository.FindById(t.Context(), "tenant-1", "ts-1"); current == nil {
			t.Error("expected the row to survive a canceled delete")
		}
	})
}

func TestWebhookGormRepository_CanceledContext(t *testing.T) {
	db := newTestDatabase(t)
	seedTwoTenants(t, db)
	repository := repositories.NewWebhookGormRepository(db)

	existing := newWebhook("wh-1", "tenant-1", "ts-1", constants.WebhookLevelInfo, constants.WebhookTypeEmail, baseTime)
	mustCreateWebhook(t, db, existing)

	ctx := canceledContext(t)

	t.Run("FindAll", func(t *testing.T) {
		_, err := repository.FindAll(ctx, "tenant-1", "ts-1")
		assertCanceled(t, err)
	})

	t.Run("FindById", func(t *testing.T) {
		_, err := repository.FindById(ctx, "tenant-1", "wh-1")
		assertCanceled(t, err)
	})

	t.Run("FindByLevel", func(t *testing.T) {
		_, err := repository.FindByLevel(ctx, "tenant-1", "ts-1", constants.WebhookLevelInfo)
		assertCanceled(t, err)
	})

	t.Run("Create", func(t *testing.T) {
		err := repository.Create(ctx, newWebhook("wh-2", "tenant-1", "ts-1", constants.WebhookLevelFatal, constants.WebhookTypeSms, baseTime))
		assertCanceled(t, err)

		if notCreated, _ := repository.FindById(t.Context(), "tenant-1", "wh-2"); notCreated != nil {
			t.Errorf("expected nothing to be inserted, got %+v", notCreated)
		}
	})

	t.Run("Update", func(t *testing.T) {
		changed := newWebhook("wh-1", "tenant-1", "ts-1", constants.WebhookLevelFatal, constants.WebhookTypeSms, baseTime)
		err := repository.Update(ctx, changed)
		assertCanceled(t, err)

		if current, _ := repository.FindById(t.Context(), "tenant-1", "wh-1"); current.Level != constants.WebhookLevelInfo {
			t.Errorf("expected the row to stay unchanged, got %+v", current)
		}
	})

	t.Run("Delete", func(t *testing.T) {
		err := repository.Delete(ctx, existing)
		assertCanceled(t, err)

		if current, _ := repository.FindById(t.Context(), "tenant-1", "wh-1"); current == nil {
			t.Error("expected the row to survive a canceled delete")
		}
	})
}
