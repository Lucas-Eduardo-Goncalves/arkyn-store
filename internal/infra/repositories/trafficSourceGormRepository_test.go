package repositories_test

import (
	"testing"
	"time"

	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/constants"
	domainErrors "github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/errors"
	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/infra/repositories"
)

func TestTrafficSourceGormRepository_CreateAndFindById_RoundTrip(t *testing.T) {
	db := newTestDatabase(t)
	repository := repositories.NewTrafficSourceGormRepository(db)

	original := newTrafficSource("ts-1", "tenant-1", "a.com", baseTime)
	original.UpdatedAt = baseTime.Add(time.Hour)

	if err := repository.Create(t.Context(), original); err != nil {
		t.Fatalf("expected no error on create, got %v", err)
	}

	found, err := repository.FindById(t.Context(), "tenant-1", "ts-1")

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if found == nil {
		t.Fatal("expected traffic source to be found, got nil")
	}

	if found.ID != original.ID || found.Name != original.Name || found.TrafficDomain != original.TrafficDomain || found.TenantId != original.TenantId {
		t.Errorf("found = %+v, expected %+v", found, original)
	}

	if !found.CreatedAt.Equal(original.CreatedAt) {
		t.Errorf("CreatedAt = %v, expected %v", found.CreatedAt, original.CreatedAt)
	}

	if !found.UpdatedAt.Equal(original.UpdatedAt) {
		t.Errorf("UpdatedAt = %v, expected %v (must keep the domain's value, not GORM's)", found.UpdatedAt, original.UpdatedAt)
	}
}

// Regression: FindById once ignored the id and returned the tenant's first row.
func TestTrafficSourceGormRepository_FindById_ReturnsRequestedRowAmongMany(t *testing.T) {
	db := newTestDatabase(t)
	repository := repositories.NewTrafficSourceGormRepository(db)

	mustCreateTrafficSource(t, db, newTrafficSource("ts-1", "tenant-1", "a.com", baseTime))
	mustCreateTrafficSource(t, db, newTrafficSource("ts-2", "tenant-1", "b.com", baseTime.Add(time.Minute)))
	mustCreateTrafficSource(t, db, newTrafficSource("ts-3", "tenant-1", "c.com", baseTime.Add(2*time.Minute)))

	for _, id := range []string{"ts-1", "ts-2", "ts-3"} {
		found, err := repository.FindById(t.Context(), "tenant-1", id)

		if err != nil {
			t.Fatalf("expected no error, got %v", err)
		}

		if found == nil || found.ID != id {
			t.Errorf("FindById(%q) returned %+v", id, found)
		}
	}
}

func TestTrafficSourceGormRepository_FindById_NotFound(t *testing.T) {
	db := newTestDatabase(t)
	repository := repositories.NewTrafficSourceGormRepository(db)

	found, err := repository.FindById(t.Context(), "tenant-1", "does-not-exist")

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if found != nil {
		t.Errorf("expected nil, got %+v", found)
	}
}

func TestTrafficSourceGormRepository_FindById_OtherTenant(t *testing.T) {
	db := newTestDatabase(t)
	repository := repositories.NewTrafficSourceGormRepository(db)

	mustCreateTrafficSource(t, db, newTrafficSource("ts-1", "tenant-2", "a.com", baseTime))

	found, err := repository.FindById(t.Context(), "tenant-1", "ts-1")

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if found != nil {
		t.Errorf("expected another tenant's row to be invisible, got %+v", found)
	}
}

func TestTrafficSourceGormRepository_FindAll_OnlyTenantRowsNewestFirst(t *testing.T) {
	db := newTestDatabase(t)
	repository := repositories.NewTrafficSourceGormRepository(db)

	mustCreateTrafficSource(t, db, newTrafficSource("ts-old", "tenant-1", "a.com", baseTime))
	mustCreateTrafficSource(t, db, newTrafficSource("ts-new", "tenant-1", "b.com", baseTime.Add(time.Hour)))
	mustCreateTrafficSource(t, db, newTrafficSource("ts-other", "tenant-2", "c.com", baseTime.Add(2*time.Hour)))

	result, err := repository.FindAll(t.Context(), "tenant-1")

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if len(result) != 2 {
		t.Fatalf("expected 2 traffic sources, got %d", len(result))
	}

	if result[0].ID != "ts-new" || result[1].ID != "ts-old" {
		t.Errorf("order = [%s, %s], expected [ts-new, ts-old]", result[0].ID, result[1].ID)
	}
}

func TestTrafficSourceGormRepository_FindAll_Empty(t *testing.T) {
	db := newTestDatabase(t)
	repository := repositories.NewTrafficSourceGormRepository(db)

	result, err := repository.FindAll(t.Context(), "tenant-1")

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if result == nil || len(result) != 0 {
		t.Errorf("expected an empty, non-nil slice, got %#v", result)
	}
}

func TestTrafficSourceGormRepository_FindByDomain_ScopedByTenant(t *testing.T) {
	db := newTestDatabase(t)
	repository := repositories.NewTrafficSourceGormRepository(db)

	mustCreateTrafficSource(t, db, newTrafficSource("ts-1", "tenant-1", "same.com", baseTime))
	mustCreateTrafficSource(t, db, newTrafficSource("ts-2", "tenant-2", "same.com", baseTime))

	found, err := repository.FindByDomain(t.Context(), "tenant-2", "same.com")

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if found == nil || found.ID != "ts-2" {
		t.Errorf("expected ts-2, got %+v", found)
	}

	notFound, err := repository.FindByDomain(t.Context(), "tenant-3", "same.com")

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if notFound != nil {
		t.Errorf("expected nil for a tenant without the domain, got %+v", notFound)
	}
}

func TestTrafficSourceGormRepository_Create_DuplicateDomainInSameTenant_Fails(t *testing.T) {
	db := newTestDatabase(t)
	repository := repositories.NewTrafficSourceGormRepository(db)

	mustCreateTrafficSource(t, db, newTrafficSource("ts-1", "tenant-1", "a.com", baseTime))

	err := repository.Create(t.Context(), newTrafficSource("ts-2", "tenant-1", "a.com", baseTime))

	// The unique index (tenant_id, traffic_domain) rejects it, and the
	// repository translates the database error into a domain error (409).
	assertDomainErrorKind(t, err, domainErrors.KindAlreadyExists)

	notCreated, _ := repository.FindById(t.Context(), "tenant-1", "ts-2")

	if notCreated != nil {
		t.Errorf("expected the duplicate not to be persisted, got %+v", notCreated)
	}
}

func TestTrafficSourceGormRepository_Update_DuplicateDomainInSameTenant_Fails(t *testing.T) {
	db := newTestDatabase(t)
	repository := repositories.NewTrafficSourceGormRepository(db)

	mustCreateTrafficSource(t, db, newTrafficSource("ts-1", "tenant-1", "a.com", baseTime))
	mustCreateTrafficSource(t, db, newTrafficSource("ts-2", "tenant-1", "b.com", baseTime))

	err := repository.Update(t.Context(), newTrafficSource("ts-2", "tenant-1", "a.com", baseTime))

	assertDomainErrorKind(t, err, domainErrors.KindAlreadyExists)

	unchanged, _ := repository.FindById(t.Context(), "tenant-1", "ts-2")

	if unchanged.TrafficDomain != "b.com" {
		t.Errorf("TrafficDomain = %q, expected %q (should not have changed)", unchanged.TrafficDomain, "b.com")
	}
}

func TestTrafficSourceGormRepository_Create_SameDomainInOtherTenant_Succeeds(t *testing.T) {
	db := newTestDatabase(t)
	repository := repositories.NewTrafficSourceGormRepository(db)

	mustCreateTrafficSource(t, db, newTrafficSource("ts-1", "tenant-1", "a.com", baseTime))

	if err := repository.Create(t.Context(), newTrafficSource("ts-2", "tenant-2", "a.com", baseTime)); err != nil {
		t.Errorf("expected the same domain to be allowed in another tenant, got %v", err)
	}
}

func TestTrafficSourceGormRepository_Update_PersistsAllFields(t *testing.T) {
	db := newTestDatabase(t)
	repository := repositories.NewTrafficSourceGormRepository(db)

	mustCreateTrafficSource(t, db, newTrafficSource("ts-1", "tenant-1", "old.com", baseTime))

	updated := newTrafficSource("ts-1", "tenant-1", "new.com", baseTime)
	updated.Name = ""
	updated.UpdatedAt = baseTime.Add(time.Hour)

	if err := repository.Update(t.Context(), updated); err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	persisted, _ := repository.FindById(t.Context(), "tenant-1", "ts-1")

	if persisted.TrafficDomain != "new.com" {
		t.Errorf("TrafficDomain = %q, expected %q", persisted.TrafficDomain, "new.com")
	}

	if persisted.Name != "" {
		t.Errorf("Name = %q, expected empty (zero values must be persisted too)", persisted.Name)
	}

	if !persisted.UpdatedAt.Equal(updated.UpdatedAt) {
		t.Errorf("UpdatedAt = %v, expected %v", persisted.UpdatedAt, updated.UpdatedAt)
	}

	if !persisted.CreatedAt.Equal(baseTime) {
		t.Errorf("CreatedAt = %v, expected %v (should stay unchanged)", persisted.CreatedAt, baseTime)
	}
}

func TestTrafficSourceGormRepository_Update_OtherTenant_DoesNotTouchRow(t *testing.T) {
	db := newTestDatabase(t)
	repository := repositories.NewTrafficSourceGormRepository(db)

	mustCreateTrafficSource(t, db, newTrafficSource("ts-1", "tenant-1", "a.com", baseTime))

	hijack := newTrafficSource("ts-1", "tenant-2", "hijacked.com", baseTime)

	err := repository.Update(t.Context(), hijack)

	assertDomainErrorKind(t, err, domainErrors.KindNotFound)

	persisted, _ := repository.FindById(t.Context(), "tenant-1", "ts-1")

	if persisted == nil || persisted.TrafficDomain != "a.com" || persisted.TenantId != "tenant-1" {
		t.Errorf("row was modified by another tenant: %+v", persisted)
	}
}

// Regression: Save() used to INSERT when the row didn't exist.
func TestTrafficSourceGormRepository_Update_NonExistent_DoesNotInsert(t *testing.T) {
	db := newTestDatabase(t)
	repository := repositories.NewTrafficSourceGormRepository(db)

	err := repository.Update(t.Context(), newTrafficSource("ghost", "tenant-1", "ghost.com", baseTime))

	assertDomainErrorKind(t, err, domainErrors.KindNotFound)

	found, _ := repository.FindById(t.Context(), "tenant-1", "ghost")

	if found != nil {
		t.Errorf("expected Update to never insert, but found %+v", found)
	}
}

func TestTrafficSourceGormRepository_Delete_Success(t *testing.T) {
	db := newTestDatabase(t)
	repository := repositories.NewTrafficSourceGormRepository(db)

	trafficSource := newTrafficSource("ts-1", "tenant-1", "a.com", baseTime)
	mustCreateTrafficSource(t, db, trafficSource)
	mustCreateTrafficSource(t, db, newTrafficSource("ts-2", "tenant-1", "b.com", baseTime))

	if err := repository.Delete(t.Context(), trafficSource); err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	deleted, _ := repository.FindById(t.Context(), "tenant-1", "ts-1")

	if deleted != nil {
		t.Error("expected ts-1 to be deleted")
	}

	untouched, _ := repository.FindById(t.Context(), "tenant-1", "ts-2")

	if untouched == nil {
		t.Error("expected ts-2 to still exist")
	}
}

func TestTrafficSourceGormRepository_Delete_OtherTenant_DoesNotTouchRow(t *testing.T) {
	db := newTestDatabase(t)
	repository := repositories.NewTrafficSourceGormRepository(db)

	mustCreateTrafficSource(t, db, newTrafficSource("ts-1", "tenant-1", "a.com", baseTime))

	err := repository.Delete(t.Context(), newTrafficSource("ts-1", "tenant-2", "a.com", baseTime))

	assertDomainErrorKind(t, err, domainErrors.KindNotFound)

	stillThere, _ := repository.FindById(t.Context(), "tenant-1", "ts-1")

	if stillThere == nil {
		t.Error("expected the row to survive a delete from another tenant")
	}
}

func TestTrafficSourceGormRepository_Delete_NonExistent(t *testing.T) {
	db := newTestDatabase(t)
	repository := repositories.NewTrafficSourceGormRepository(db)

	err := repository.Delete(t.Context(), newTrafficSource("ghost", "tenant-1", "ghost.com", baseTime))

	assertDomainErrorKind(t, err, domainErrors.KindNotFound)
}

func TestTrafficSourceGormRepository_Delete_CascadesToWebhooks(t *testing.T) {
	db := newTestDatabase(t)
	trafficSourceRepository := repositories.NewTrafficSourceGormRepository(db)
	webhookRepository := repositories.NewWebhookGormRepository(db)

	trafficSource := newTrafficSource("ts-1", "tenant-1", "a.com", baseTime)
	mustCreateTrafficSource(t, db, trafficSource)
	mustCreateTrafficSource(t, db, newTrafficSource("ts-2", "tenant-1", "b.com", baseTime))

	mustCreateWebhook(t, db, newWebhook("wh-1", "tenant-1", "ts-1", constants.WebhookLevelInfo, constants.WebhookTypeEmail, baseTime))
	mustCreateWebhook(t, db, newWebhook("wh-2", "tenant-1", "ts-1", constants.WebhookLevelFatal, constants.WebhookTypeSms, baseTime))
	mustCreateWebhook(t, db, newWebhook("wh-3", "tenant-1", "ts-2", constants.WebhookLevelInfo, constants.WebhookTypeEmail, baseTime))

	if err := trafficSourceRepository.Delete(t.Context(), trafficSource); err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	orphans, _ := webhookRepository.FindAll(t.Context(), "tenant-1", "ts-1")

	if len(orphans) != 0 {
		t.Errorf("expected ON DELETE CASCADE to remove ts-1's webhooks, got %d", len(orphans))
	}

	others, _ := webhookRepository.FindAll(t.Context(), "tenant-1", "ts-2")

	if len(others) != 1 {
		t.Errorf("expected ts-2's webhook to be untouched, got %d", len(others))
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
