package repositories_test

import (
	"testing"
	"time"

	domainErrors "github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/errors"
	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/infra/repositories"
	"gorm.io/gorm"
)

// seedOutgoingHosts adds, on top of seedTwoTenants, the parent hosts every
// outgoing path test needs: oh-1 and oh-2 in tenant-1, oh-other in tenant-2.
func seedOutgoingHosts(t *testing.T, db *gorm.DB) {
	t.Helper()

	seedTwoTenants(t, db)
	mustCreateOutgoingHost(t, db, newOutgoingHost("oh-1", "tenant-1", "ts-1", "api.stripe.com", baseTime))
	mustCreateOutgoingHost(t, db, newOutgoingHost("oh-2", "tenant-1", "ts-1", "api.github.com", baseTime))
	mustCreateOutgoingHost(t, db, newOutgoingHost("oh-other", "tenant-2", "ts-other", "api.stripe.com", baseTime))
}

func TestOutgoingPathGormRepository_CreateAndFindById_RoundTrip(t *testing.T) {
	db := newTestDatabase(t)
	seedOutgoingHosts(t, db)
	repository := repositories.NewOutgoingPathGormRepository(db)

	original := newOutgoingPath("op-1", "tenant-1", "oh-1", "/v1/charges", baseTime)

	if err := repository.Create(t.Context(), original); err != nil {
		t.Fatalf("expected no error on create, got %v", err)
	}

	found, err := repository.FindById(t.Context(), "tenant-1", "op-1")

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if found == nil {
		t.Fatal("expected outgoing path to be found, got nil")
	}

	if found.ID != original.ID ||
		found.Value != original.Value ||
		found.OutgoingHostId != original.OutgoingHostId ||
		found.TenantId != original.TenantId {
		t.Errorf("found = %+v, expected %+v", found, original)
	}

	if !found.CreatedAt.Equal(original.CreatedAt) {
		t.Errorf("CreatedAt = %v, expected %v", found.CreatedAt, original.CreatedAt)
	}
}

func TestOutgoingPathGormRepository_FindById_ReturnsRequestedRowAmongMany(t *testing.T) {
	db := newTestDatabase(t)
	seedOutgoingHosts(t, db)
	repository := repositories.NewOutgoingPathGormRepository(db)

	mustCreateOutgoingPath(t, db, newOutgoingPath("op-1", "tenant-1", "oh-1", "/v1/charges", baseTime))
	mustCreateOutgoingPath(t, db, newOutgoingPath("op-2", "tenant-1", "oh-1", "/v1/customers", baseTime))

	for _, id := range []string{"op-1", "op-2"} {
		found, err := repository.FindById(t.Context(), "tenant-1", id)

		if err != nil {
			t.Fatalf("expected no error, got %v", err)
		}

		if found == nil || found.ID != id {
			t.Errorf("FindById(%q) returned %+v", id, found)
		}
	}
}

func TestOutgoingPathGormRepository_FindById_NotFoundAndOtherTenant(t *testing.T) {
	db := newTestDatabase(t)
	seedOutgoingHosts(t, db)
	repository := repositories.NewOutgoingPathGormRepository(db)

	mustCreateOutgoingPath(t, db, newOutgoingPath("op-other", "tenant-2", "oh-other", "/v1/charges", baseTime))

	for name, id := range map[string]string{"not found": "does-not-exist", "other tenant": "op-other"} {
		t.Run(name, func(t *testing.T) {
			found, err := repository.FindById(t.Context(), "tenant-1", id)

			if err != nil {
				t.Fatalf("expected no error, got %v", err)
			}

			if found != nil {
				t.Errorf("expected nil, got %+v", found)
			}
		})
	}
}

func TestOutgoingPathGormRepository_FindAll_OnlyOutgoingHostAndTenantNewestFirst(t *testing.T) {
	db := newTestDatabase(t)
	seedOutgoingHosts(t, db)
	repository := repositories.NewOutgoingPathGormRepository(db)

	mustCreateOutgoingPath(t, db, newOutgoingPath("op-old", "tenant-1", "oh-1", "/v1/charges", baseTime))
	mustCreateOutgoingPath(t, db, newOutgoingPath("op-new", "tenant-1", "oh-1", "/v1/customers", baseTime.Add(time.Hour)))
	mustCreateOutgoingPath(t, db, newOutgoingPath("op-sibling", "tenant-1", "oh-2", "/v1/charges", baseTime))
	mustCreateOutgoingPath(t, db, newOutgoingPath("op-other", "tenant-2", "oh-other", "/v1/charges", baseTime))

	result, err := repository.FindAll(t.Context(), "tenant-1", "oh-1")

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if len(result) != 2 {
		t.Fatalf("expected 2 outgoing paths, got %d", len(result))
	}

	if result[0].ID != "op-new" || result[1].ID != "op-old" {
		t.Errorf("order = [%s, %s], expected [op-new, op-old]", result[0].ID, result[1].ID)
	}

	// Even with the right outgoing host id, another tenant must see nothing.
	otherTenant, err := repository.FindAll(t.Context(), "tenant-1", "oh-other")

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if len(otherTenant) != 0 {
		t.Errorf("expected no outgoing paths from another tenant, got %d", len(otherTenant))
	}
}

func TestOutgoingPathGormRepository_FindByValue(t *testing.T) {
	db := newTestDatabase(t)
	seedOutgoingHosts(t, db)
	repository := repositories.NewOutgoingPathGormRepository(db)

	mustCreateOutgoingPath(t, db, newOutgoingPath("op-1", "tenant-1", "oh-1", "/v1/charges", baseTime))
	mustCreateOutgoingPath(t, db, newOutgoingPath("op-2", "tenant-1", "oh-2", "/v1/charges", baseTime))
	mustCreateOutgoingPath(t, db, newOutgoingPath("op-other", "tenant-2", "oh-other", "/v1/charges", baseTime))

	// Same value on two hosts: each lookup must return its own path.
	for outgoingHostId, expectedId := range map[string]string{"oh-1": "op-1", "oh-2": "op-2"} {
		found, err := repository.FindByValue(t.Context(), "tenant-1", outgoingHostId, "/v1/charges")

		if err != nil {
			t.Fatalf("expected no error, got %v", err)
		}

		if found == nil || found.ID != expectedId {
			t.Errorf("FindByValue(%s) = %+v, expected %s", outgoingHostId, found, expectedId)
		}
	}

	cases := map[string]struct {
		tenantId, outgoingHostId, value string
	}{
		"unknown value":                     {"tenant-1", "oh-1", "/v1/customers"},
		"different case":                    {"tenant-1", "oh-1", "/V1/Charges"},
		"other tenant's outgoing host":      {"tenant-1", "oh-other", "/v1/charges"},
		"right outgoing host, wrong tenant": {"tenant-2", "oh-1", "/v1/charges"},
	}

	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			found, err := repository.FindByValue(t.Context(), c.tenantId, c.outgoingHostId, c.value)

			if err != nil {
				t.Fatalf("expected no error, got %v", err)
			}

			if found != nil {
				t.Errorf("expected nil, got %+v", found)
			}
		})
	}
}

// The unique index (outgoing_host_id, value) is the safety net for the race
// between the use case's duplicate check and the insert.
func TestOutgoingPathGormRepository_Create_DuplicateValue_Fails(t *testing.T) {
	db := newTestDatabase(t)
	seedOutgoingHosts(t, db)
	repository := repositories.NewOutgoingPathGormRepository(db)

	mustCreateOutgoingPath(t, db, newOutgoingPath("op-1", "tenant-1", "oh-1", "/v1/charges", baseTime))

	err := repository.Create(t.Context(), newOutgoingPath("op-2", "tenant-1", "oh-1", "/v1/charges", baseTime))

	assertDomainErrorKind(t, err, domainErrors.KindAlreadyExists)

	if notCreated, _ := repository.FindById(t.Context(), "tenant-1", "op-2"); notCreated != nil {
		t.Errorf("expected the duplicate not to be persisted, got %+v", notCreated)
	}
}

func TestOutgoingPathGormRepository_Create_SameValueOnOtherOutgoingHost_Succeeds(t *testing.T) {
	db := newTestDatabase(t)
	seedOutgoingHosts(t, db)
	repository := repositories.NewOutgoingPathGormRepository(db)

	mustCreateOutgoingPath(t, db, newOutgoingPath("op-1", "tenant-1", "oh-1", "/v1/charges", baseTime))

	if err := repository.Create(t.Context(), newOutgoingPath("op-2", "tenant-1", "oh-2", "/v1/charges", baseTime)); err != nil {
		t.Errorf("expected the same value to be allowed on another outgoing host, got %v", err)
	}
}

// Proves the foreign key exists: a path can't point to a missing outgoing host.
func TestOutgoingPathGormRepository_Create_WithoutExistingOutgoingHost_Fails(t *testing.T) {
	db := newTestDatabase(t)
	repository := repositories.NewOutgoingPathGormRepository(db)

	err := repository.Create(t.Context(), newOutgoingPath("op-1", "tenant-1", "does-not-exist", "/v1/charges", baseTime))

	if err == nil {
		t.Error("expected the foreign key to reject an outgoing path without an outgoing host, got no error")
	}
}

func TestOutgoingPathGormRepository_Delete(t *testing.T) {
	db := newTestDatabase(t)
	seedOutgoingHosts(t, db)
	repository := repositories.NewOutgoingPathGormRepository(db)

	target := newOutgoingPath("op-1", "tenant-1", "oh-1", "/v1/charges", baseTime)
	mustCreateOutgoingPath(t, db, target)
	mustCreateOutgoingPath(t, db, newOutgoingPath("op-2", "tenant-1", "oh-1", "/v1/customers", baseTime))

	t.Run("other tenant does not touch the row", func(t *testing.T) {
		hijack := newOutgoingPath("op-1", "tenant-2", "oh-other", "/v1/charges", baseTime)

		assertDomainErrorKind(t, repository.Delete(t.Context(), hijack), domainErrors.KindNotFound)

		if stillThere, _ := repository.FindById(t.Context(), "tenant-1", "op-1"); stillThere == nil {
			t.Error("expected the row to survive a delete from another tenant")
		}
	})

	t.Run("success removes only the target", func(t *testing.T) {
		if err := repository.Delete(t.Context(), target); err != nil {
			t.Fatalf("expected no error, got %v", err)
		}

		if deleted, _ := repository.FindById(t.Context(), "tenant-1", "op-1"); deleted != nil {
			t.Error("expected op-1 to be deleted")
		}

		if untouched, _ := repository.FindById(t.Context(), "tenant-1", "op-2"); untouched == nil {
			t.Error("expected op-2 to still exist")
		}
	})

	t.Run("non existent", func(t *testing.T) {
		assertDomainErrorKind(t, repository.Delete(t.Context(), target), domainErrors.KindNotFound)
	})
}

func TestOutgoingPathGormRepository_DeletingOutgoingHostCascades(t *testing.T) {
	db := newTestDatabase(t)
	seedOutgoingHosts(t, db)
	repository := repositories.NewOutgoingPathGormRepository(db)

	mustCreateOutgoingPath(t, db, newOutgoingPath("op-1", "tenant-1", "oh-1", "/v1/charges", baseTime))
	mustCreateOutgoingPath(t, db, newOutgoingPath("op-2", "tenant-1", "oh-2", "/v1/charges", baseTime))

	if err := repositories.NewOutgoingHostGormRepository(db).Delete(t.Context(), newOutgoingHost("oh-1", "tenant-1", "ts-1", "api.stripe.com", baseTime)); err != nil {
		t.Fatalf("expected no error deleting the outgoing host, got %v", err)
	}

	if orphan, _ := repository.FindById(t.Context(), "tenant-1", "op-1"); orphan != nil {
		t.Error("expected ON DELETE CASCADE to remove oh-1's outgoing paths")
	}

	if sibling, _ := repository.FindById(t.Context(), "tenant-1", "op-2"); sibling == nil {
		t.Error("expected oh-2's outgoing path to be untouched")
	}
}

// The cascade goes all the way down: traffic source -> outgoing hosts -> outgoing paths.
func TestOutgoingPathGormRepository_DeletingTrafficSourceCascades(t *testing.T) {
	db := newTestDatabase(t)
	seedOutgoingHosts(t, db)
	repository := repositories.NewOutgoingPathGormRepository(db)

	mustCreateOutgoingPath(t, db, newOutgoingPath("op-1", "tenant-1", "oh-1", "/v1/charges", baseTime))
	mustCreateOutgoingPath(t, db, newOutgoingPath("op-other", "tenant-2", "oh-other", "/v1/charges", baseTime))

	if err := repositories.NewTrafficSourceGormRepository(db).Delete(t.Context(), newTrafficSource("ts-1", "tenant-1", "a.com", baseTime)); err != nil {
		t.Fatalf("expected no error deleting the traffic source, got %v", err)
	}

	if orphan, _ := repository.FindById(t.Context(), "tenant-1", "op-1"); orphan != nil {
		t.Error("expected the cascade to remove ts-1's outgoing paths")
	}

	if untouched, _ := repository.FindById(t.Context(), "tenant-2", "op-other"); untouched == nil {
		t.Error("expected the other tenant's outgoing path to be untouched")
	}
}

func TestOutgoingPathGormRepository_CanceledContext(t *testing.T) {
	db := newTestDatabase(t)
	seedOutgoingHosts(t, db)
	repository := repositories.NewOutgoingPathGormRepository(db)

	existing := newOutgoingPath("op-1", "tenant-1", "oh-1", "/v1/charges", baseTime)
	mustCreateOutgoingPath(t, db, existing)

	ctx := canceledContext(t)

	t.Run("FindAll", func(t *testing.T) {
		_, err := repository.FindAll(ctx, "tenant-1", "oh-1")
		assertCanceled(t, err)
	})

	t.Run("FindById", func(t *testing.T) {
		_, err := repository.FindById(ctx, "tenant-1", "op-1")
		assertCanceled(t, err)
	})

	t.Run("FindByValue", func(t *testing.T) {
		_, err := repository.FindByValue(ctx, "tenant-1", "oh-1", "/v1/charges")
		assertCanceled(t, err)
	})

	t.Run("Create", func(t *testing.T) {
		assertCanceled(t, repository.Create(ctx, newOutgoingPath("op-2", "tenant-1", "oh-1", "/v1/customers", baseTime)))

		if notCreated, _ := repository.FindById(t.Context(), "tenant-1", "op-2"); notCreated != nil {
			t.Errorf("expected nothing to be inserted, got %+v", notCreated)
		}
	})

	t.Run("Delete", func(t *testing.T) {
		assertCanceled(t, repository.Delete(ctx, existing))

		if stillThere, _ := repository.FindById(t.Context(), "tenant-1", "op-1"); stillThere == nil {
			t.Error("expected the row to survive a canceled delete")
		}
	})
}
