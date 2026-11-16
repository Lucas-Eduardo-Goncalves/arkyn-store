package repositories_test

import (
	"testing"
	"time"

	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/constants"
	domainErrors "github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/errors"
	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/infra/repositories"
	"gorm.io/gorm"
)

// seedTwoTenants creates one traffic source per tenant, so webhook tests
// always have a valid parent (the foreign key requires it).
func seedTwoTenants(t *testing.T, db *gorm.DB) {
	t.Helper()

	mustCreateTrafficSource(t, db, newTrafficSource("ts-1", "tenant-1", "a.com", baseTime))
	mustCreateTrafficSource(t, db, newTrafficSource("ts-2", "tenant-1", "b.com", baseTime))
	mustCreateTrafficSource(t, db, newTrafficSource("ts-other", "tenant-2", "a.com", baseTime))
}

func TestWebhookGormRepository_CreateAndFindById_RoundTrip(t *testing.T) {
	db := newTestDatabase(t)
	seedTwoTenants(t, db)
	repository := repositories.NewWebhookGormRepository(db)

	original := newWebhook("wh-1", "tenant-1", "ts-1", constants.WebhookLevelFatal, constants.WebhookTypeDiscord, baseTime)
	original.UpdatedAt = baseTime.Add(time.Hour)

	if err := repository.Create(t.Context(), original); err != nil {
		t.Fatalf("expected no error on create, got %v", err)
	}

	found, err := repository.FindById(t.Context(), "tenant-1", "wh-1")

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if found == nil {
		t.Fatal("expected webhook to be found, got nil")
	}

	if found.ID != original.ID ||
		found.Level != original.Level ||
		found.Type != original.Type ||
		found.Value != original.Value ||
		found.TrafficSourceId != original.TrafficSourceId ||
		found.TenantId != original.TenantId {
		t.Errorf("found = %+v, expected %+v", found, original)
	}

	if !found.CreatedAt.Equal(original.CreatedAt) {
		t.Errorf("CreatedAt = %v, expected %v", found.CreatedAt, original.CreatedAt)
	}

	if !found.UpdatedAt.Equal(original.UpdatedAt) {
		t.Errorf("UpdatedAt = %v, expected %v (must keep the domain's value, not GORM's)", found.UpdatedAt, original.UpdatedAt)
	}
}

// Proves the foreign_keys pragma is active: SQLite ships with it OFF.
func TestWebhookGormRepository_Create_WithoutExistingTrafficSource_Fails(t *testing.T) {
	db := newTestDatabase(t)
	repository := repositories.NewWebhookGormRepository(db)

	err := repository.Create(t.Context(), newWebhook("wh-1", "tenant-1", "does-not-exist", constants.WebhookLevelInfo, constants.WebhookTypeEmail, baseTime))

	if err == nil {
		t.Error("expected the foreign key to reject a webhook without a parent traffic source, got no error")
	}
}

// The unique index (traffic_source_id, level, type) is the safety net for the
// race between the use case's duplicate check and the insert.
func TestWebhookGormRepository_Create_DuplicateLevelAndType_Fails(t *testing.T) {
	db := newTestDatabase(t)
	seedTwoTenants(t, db)
	repository := repositories.NewWebhookGormRepository(db)

	mustCreateWebhook(t, db, newWebhook("wh-1", "tenant-1", "ts-1", constants.WebhookLevelInfo, constants.WebhookTypeEmail, baseTime))

	err := repository.Create(t.Context(), newWebhook("wh-2", "tenant-1", "ts-1", constants.WebhookLevelInfo, constants.WebhookTypeEmail, baseTime))

	assertDomainErrorKind(t, err, domainErrors.KindAlreadyExists)

	notCreated, _ := repository.FindById(t.Context(), "tenant-1", "wh-2")

	if notCreated != nil {
		t.Errorf("expected the duplicate not to be persisted, got %+v", notCreated)
	}
}

func TestWebhookGormRepository_Create_UniquenessBoundaries(t *testing.T) {
	cases := []struct {
		name   string
		level  constants.WebhookLevel
		kind   constants.WebhookType
		parent string
	}{
		{name: "same level, other type", level: constants.WebhookLevelInfo, kind: constants.WebhookTypeSms, parent: "ts-1"},
		{name: "same type, other level", level: constants.WebhookLevelFatal, kind: constants.WebhookTypeEmail, parent: "ts-1"},
		{name: "same level and type, other traffic source", level: constants.WebhookLevelInfo, kind: constants.WebhookTypeEmail, parent: "ts-2"},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			db := newTestDatabase(t)
			seedTwoTenants(t, db)
			repository := repositories.NewWebhookGormRepository(db)

			mustCreateWebhook(t, db, newWebhook("wh-1", "tenant-1", "ts-1", constants.WebhookLevelInfo, constants.WebhookTypeEmail, baseTime))

			err := repository.Create(t.Context(), newWebhook("wh-2", "tenant-1", c.parent, c.level, c.kind, baseTime))

			if err != nil {
				t.Errorf("expected no error, got %v", err)
			}
		})
	}
}

func TestWebhookGormRepository_Update_IntoDuplicateLevelAndType_Fails(t *testing.T) {
	db := newTestDatabase(t)
	seedTwoTenants(t, db)
	repository := repositories.NewWebhookGormRepository(db)

	mustCreateWebhook(t, db, newWebhook("wh-1", "tenant-1", "ts-1", constants.WebhookLevelInfo, constants.WebhookTypeEmail, baseTime))
	mustCreateWebhook(t, db, newWebhook("wh-2", "tenant-1", "ts-1", constants.WebhookLevelInfo, constants.WebhookTypeSms, baseTime))

	// wh-2 tries to become INFO/EMAIL, which wh-1 already is.
	err := repository.Update(t.Context(), newWebhook("wh-2", "tenant-1", "ts-1", constants.WebhookLevelInfo, constants.WebhookTypeEmail, baseTime))

	assertDomainErrorKind(t, err, domainErrors.KindAlreadyExists)

	unchanged, _ := repository.FindById(t.Context(), "tenant-1", "wh-2")

	if unchanged.Type != constants.WebhookTypeSms {
		t.Errorf("Type = %q, expected %q (should not have changed)", unchanged.Type, constants.WebhookTypeSms)
	}
}

func TestWebhookGormRepository_FindById_NotFound(t *testing.T) {
	db := newTestDatabase(t)
	repository := repositories.NewWebhookGormRepository(db)

	found, err := repository.FindById(t.Context(), "tenant-1", "does-not-exist")

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if found != nil {
		t.Errorf("expected nil, got %+v", found)
	}
}

func TestWebhookGormRepository_FindById_OtherTenant(t *testing.T) {
	db := newTestDatabase(t)
	seedTwoTenants(t, db)
	repository := repositories.NewWebhookGormRepository(db)

	mustCreateWebhook(t, db, newWebhook("wh-1", "tenant-2", "ts-other", constants.WebhookLevelInfo, constants.WebhookTypeEmail, baseTime))

	found, err := repository.FindById(t.Context(), "tenant-1", "wh-1")

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if found != nil {
		t.Errorf("expected another tenant's row to be invisible, got %+v", found)
	}
}

func TestWebhookGormRepository_FindById_ReturnsRequestedRowAmongMany(t *testing.T) {
	db := newTestDatabase(t)
	seedTwoTenants(t, db)
	repository := repositories.NewWebhookGormRepository(db)

	mustCreateWebhook(t, db, newWebhook("wh-1", "tenant-1", "ts-1", constants.WebhookLevelInfo, constants.WebhookTypeEmail, baseTime))
	mustCreateWebhook(t, db, newWebhook("wh-2", "tenant-1", "ts-1", constants.WebhookLevelFatal, constants.WebhookTypeSms, baseTime))

	for _, id := range []string{"wh-1", "wh-2"} {
		found, err := repository.FindById(t.Context(), "tenant-1", id)

		if err != nil {
			t.Fatalf("expected no error, got %v", err)
		}

		if found == nil || found.ID != id {
			t.Errorf("FindById(%q) returned %+v", id, found)
		}
	}
}

func TestWebhookGormRepository_FindAll_OnlyTrafficSourceAndTenantNewestFirst(t *testing.T) {
	db := newTestDatabase(t)
	seedTwoTenants(t, db)
	repository := repositories.NewWebhookGormRepository(db)

	mustCreateWebhook(t, db, newWebhook("wh-old", "tenant-1", "ts-1", constants.WebhookLevelInfo, constants.WebhookTypeEmail, baseTime))
	mustCreateWebhook(t, db, newWebhook("wh-new", "tenant-1", "ts-1", constants.WebhookLevelFatal, constants.WebhookTypeSms, baseTime.Add(time.Hour)))
	mustCreateWebhook(t, db, newWebhook("wh-sibling", "tenant-1", "ts-2", constants.WebhookLevelInfo, constants.WebhookTypeEmail, baseTime))
	mustCreateWebhook(t, db, newWebhook("wh-other", "tenant-2", "ts-other", constants.WebhookLevelInfo, constants.WebhookTypeEmail, baseTime))

	result, err := repository.FindAll(t.Context(), "tenant-1", "ts-1")

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if len(result) != 2 {
		t.Fatalf("expected 2 webhooks, got %d", len(result))
	}

	if result[0].ID != "wh-new" || result[1].ID != "wh-old" {
		t.Errorf("order = [%s, %s], expected [wh-new, wh-old]", result[0].ID, result[1].ID)
	}
}

// Even with the right traffic source id, a different tenant must see nothing.
func TestWebhookGormRepository_FindAll_OtherTenant(t *testing.T) {
	db := newTestDatabase(t)
	seedTwoTenants(t, db)
	repository := repositories.NewWebhookGormRepository(db)

	mustCreateWebhook(t, db, newWebhook("wh-1", "tenant-2", "ts-other", constants.WebhookLevelInfo, constants.WebhookTypeEmail, baseTime))

	result, err := repository.FindAll(t.Context(), "tenant-1", "ts-other")

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if len(result) != 0 {
		t.Errorf("expected no webhooks from another tenant, got %d", len(result))
	}
}

func TestWebhookGormRepository_FindByLevel_FiltersByTenantTrafficSourceAndLevel(t *testing.T) {
	db := newTestDatabase(t)
	seedTwoTenants(t, db)
	repository := repositories.NewWebhookGormRepository(db)

	mustCreateWebhook(t, db, newWebhook("wh-info-email", "tenant-1", "ts-1", constants.WebhookLevelInfo, constants.WebhookTypeEmail, baseTime))
	mustCreateWebhook(t, db, newWebhook("wh-info-sms", "tenant-1", "ts-1", constants.WebhookLevelInfo, constants.WebhookTypeSms, baseTime))
	mustCreateWebhook(t, db, newWebhook("wh-fatal", "tenant-1", "ts-1", constants.WebhookLevelFatal, constants.WebhookTypeEmail, baseTime))
	mustCreateWebhook(t, db, newWebhook("wh-sibling", "tenant-1", "ts-2", constants.WebhookLevelInfo, constants.WebhookTypeEmail, baseTime))
	mustCreateWebhook(t, db, newWebhook("wh-other", "tenant-2", "ts-other", constants.WebhookLevelInfo, constants.WebhookTypeEmail, baseTime))

	result, err := repository.FindByLevel(t.Context(), "tenant-1", "ts-1", constants.WebhookLevelInfo)

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if len(result) != 2 {
		t.Fatalf("expected 2 INFO webhooks on ts-1, got %d", len(result))
	}

	for _, webhook := range result {
		if webhook.Level != constants.WebhookLevelInfo || webhook.TrafficSourceId != "ts-1" || webhook.TenantId != "tenant-1" {
			t.Errorf("unexpected webhook in result: %+v", webhook)
		}
	}
}

func TestWebhookGormRepository_Update_PersistsAllFields(t *testing.T) {
	db := newTestDatabase(t)
	seedTwoTenants(t, db)
	repository := repositories.NewWebhookGormRepository(db)

	mustCreateWebhook(t, db, newWebhook("wh-1", "tenant-1", "ts-1", constants.WebhookLevelInfo, constants.WebhookTypeEmail, baseTime))

	updated := newWebhook("wh-1", "tenant-1", "ts-1", constants.WebhookLevelFatal, constants.WebhookTypeSms, baseTime)
	updated.Value = ""
	updated.UpdatedAt = baseTime.Add(time.Hour)

	if err := repository.Update(t.Context(), updated); err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	persisted, _ := repository.FindById(t.Context(), "tenant-1", "wh-1")

	if persisted.Level != constants.WebhookLevelFatal || persisted.Type != constants.WebhookTypeSms {
		t.Errorf("Level/Type = %q/%q, expected FATAL/SMS", persisted.Level, persisted.Type)
	}

	if persisted.Value != "" {
		t.Errorf("Value = %q, expected empty (zero values must be persisted too)", persisted.Value)
	}

	if !persisted.UpdatedAt.Equal(updated.UpdatedAt) {
		t.Errorf("UpdatedAt = %v, expected %v", persisted.UpdatedAt, updated.UpdatedAt)
	}

	if !persisted.CreatedAt.Equal(baseTime) {
		t.Errorf("CreatedAt = %v, expected %v (should stay unchanged)", persisted.CreatedAt, baseTime)
	}
}

func TestWebhookGormRepository_Update_OtherTenant_DoesNotTouchRow(t *testing.T) {
	db := newTestDatabase(t)
	seedTwoTenants(t, db)
	repository := repositories.NewWebhookGormRepository(db)

	mustCreateWebhook(t, db, newWebhook("wh-1", "tenant-1", "ts-1", constants.WebhookLevelInfo, constants.WebhookTypeEmail, baseTime))

	hijack := newWebhook("wh-1", "tenant-2", "ts-other", constants.WebhookLevelFatal, constants.WebhookTypeSms, baseTime)
	hijack.Value = "https://attacker.example"

	err := repository.Update(t.Context(), hijack)

	assertDomainErrorKind(t, err, domainErrors.KindNotFound)

	persisted, _ := repository.FindById(t.Context(), "tenant-1", "wh-1")

	if persisted == nil || persisted.Value != "https://example.com/wh-1" || persisted.TenantId != "tenant-1" {
		t.Errorf("row was modified by another tenant: %+v", persisted)
	}
}

// Regression: Save() used to INSERT when the row didn't exist.
func TestWebhookGormRepository_Update_NonExistent_DoesNotInsert(t *testing.T) {
	db := newTestDatabase(t)
	seedTwoTenants(t, db)
	repository := repositories.NewWebhookGormRepository(db)

	err := repository.Update(t.Context(), newWebhook("ghost", "tenant-1", "ts-1", constants.WebhookLevelInfo, constants.WebhookTypeEmail, baseTime))

	assertDomainErrorKind(t, err, domainErrors.KindNotFound)

	found, _ := repository.FindById(t.Context(), "tenant-1", "ghost")

	if found != nil {
		t.Errorf("expected Update to never insert, but found %+v", found)
	}
}

func TestWebhookGormRepository_Delete_Success(t *testing.T) {
	db := newTestDatabase(t)
	seedTwoTenants(t, db)
	repository := repositories.NewWebhookGormRepository(db)

	webhook := newWebhook("wh-1", "tenant-1", "ts-1", constants.WebhookLevelInfo, constants.WebhookTypeEmail, baseTime)
	mustCreateWebhook(t, db, webhook)
	mustCreateWebhook(t, db, newWebhook("wh-2", "tenant-1", "ts-1", constants.WebhookLevelFatal, constants.WebhookTypeSms, baseTime))

	if err := repository.Delete(t.Context(), webhook); err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	deleted, _ := repository.FindById(t.Context(), "tenant-1", "wh-1")

	if deleted != nil {
		t.Error("expected wh-1 to be deleted")
	}

	untouched, _ := repository.FindById(t.Context(), "tenant-1", "wh-2")

	if untouched == nil {
		t.Error("expected wh-2 to still exist")
	}
}

func TestWebhookGormRepository_Delete_OtherTenant_DoesNotTouchRow(t *testing.T) {
	db := newTestDatabase(t)
	seedTwoTenants(t, db)
	repository := repositories.NewWebhookGormRepository(db)

	mustCreateWebhook(t, db, newWebhook("wh-1", "tenant-1", "ts-1", constants.WebhookLevelInfo, constants.WebhookTypeEmail, baseTime))

	err := repository.Delete(t.Context(), newWebhook("wh-1", "tenant-2", "ts-other", constants.WebhookLevelInfo, constants.WebhookTypeEmail, baseTime))

	assertDomainErrorKind(t, err, domainErrors.KindNotFound)

	stillThere, _ := repository.FindById(t.Context(), "tenant-1", "wh-1")

	if stillThere == nil {
		t.Error("expected the row to survive a delete from another tenant")
	}
}

func TestWebhookGormRepository_Delete_NonExistent(t *testing.T) {
	db := newTestDatabase(t)
	repository := repositories.NewWebhookGormRepository(db)

	err := repository.Delete(t.Context(), newWebhook("ghost", "tenant-1", "ts-1", constants.WebhookLevelInfo, constants.WebhookTypeEmail, baseTime))

	assertDomainErrorKind(t, err, domainErrors.KindNotFound)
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
