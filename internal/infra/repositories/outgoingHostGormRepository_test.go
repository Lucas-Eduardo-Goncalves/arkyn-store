package repositories_test

import (
	"testing"
	"time"

	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/constants"
	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/entities"
	domainErrors "github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/errors"
	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/infra/repositories"
)

func TestOutgoingHostGormRepository_CreateAndFindById_RoundTrip(t *testing.T) {
	db := newTestDatabase(t)
	seedTwoTenants(t, db)
	repository := repositories.NewOutgoingHostGormRepository(db)

	original := newOutgoingHost("oh-1", "tenant-1", "ts-1", "api.stripe.com", baseTime)
	original.Protocol = constants.OutgoingHostProtocolHttp

	if err := repository.Create(t.Context(), original); err != nil {
		t.Fatalf("expected no error on create, got %v", err)
	}

	found, err := repository.FindById(t.Context(), "tenant-1", "oh-1")

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if found == nil {
		t.Fatal("expected outgoing host to be found, got nil")
	}

	if found.ID != original.ID ||
		found.Value != original.Value ||
		found.Protocol != original.Protocol ||
		found.TrafficSourceId != original.TrafficSourceId ||
		found.TenantId != original.TenantId {
		t.Errorf("found = %+v, expected %+v", found, original)
	}

	if !found.CreatedAt.Equal(original.CreatedAt) {
		t.Errorf("CreatedAt = %v, expected %v", found.CreatedAt, original.CreatedAt)
	}
}

// Regression: FindById once filtered by a column that doesn't exist
// ("outgoing_host_id"), so every lookup by id failed with a 500.
func TestOutgoingHostGormRepository_FindById_ReturnsRequestedRowAmongMany(t *testing.T) {
	db := newTestDatabase(t)
	seedTwoTenants(t, db)
	repository := repositories.NewOutgoingHostGormRepository(db)

	mustCreateOutgoingHost(t, db, newOutgoingHost("oh-1", "tenant-1", "ts-1", "api.stripe.com", baseTime))
	mustCreateOutgoingHost(t, db, newOutgoingHost("oh-2", "tenant-1", "ts-1", "api.github.com", baseTime))

	for _, id := range []string{"oh-1", "oh-2"} {
		found, err := repository.FindById(t.Context(), "tenant-1", id)

		if err != nil {
			t.Fatalf("expected no error, got %v", err)
		}

		if found == nil || found.ID != id {
			t.Errorf("FindById(%q) returned %+v", id, found)
		}
	}
}

func TestOutgoingHostGormRepository_FindById_NotFoundAndOtherTenant(t *testing.T) {
	db := newTestDatabase(t)
	seedTwoTenants(t, db)
	repository := repositories.NewOutgoingHostGormRepository(db)

	mustCreateOutgoingHost(t, db, newOutgoingHost("oh-other", "tenant-2", "ts-other", "api.stripe.com", baseTime))

	for name, id := range map[string]string{"not found": "does-not-exist", "other tenant": "oh-other"} {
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

func TestOutgoingHostGormRepository_FindAll_OnlyTrafficSourceAndTenantNewestFirst(t *testing.T) {
	db := newTestDatabase(t)
	seedTwoTenants(t, db)
	repository := repositories.NewOutgoingHostGormRepository(db)

	mustCreateOutgoingHost(t, db, newOutgoingHost("oh-old", "tenant-1", "ts-1", "api.stripe.com", baseTime))
	mustCreateOutgoingHost(t, db, newOutgoingHost("oh-new", "tenant-1", "ts-1", "api.github.com", baseTime.Add(time.Hour)))
	mustCreateOutgoingHost(t, db, newOutgoingHost("oh-sibling", "tenant-1", "ts-2", "api.stripe.com", baseTime))
	mustCreateOutgoingHost(t, db, newOutgoingHost("oh-other", "tenant-2", "ts-other", "api.stripe.com", baseTime))

	result, err := repository.FindAll(t.Context(), "tenant-1", "ts-1")

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if len(result) != 2 {
		t.Fatalf("expected 2 outgoing hosts, got %d", len(result))
	}

	if result[0].ID != "oh-new" || result[1].ID != "oh-old" {
		t.Errorf("order = [%s, %s], expected [oh-new, oh-old]", result[0].ID, result[1].ID)
	}

	// Even with the right traffic source id, another tenant must see nothing.
	otherTenant, err := repository.FindAll(t.Context(), "tenant-1", "ts-other")

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if len(otherTenant) != 0 {
		t.Errorf("expected no outgoing hosts from another tenant, got %d", len(otherTenant))
	}
}

func TestOutgoingHostGormRepository_FindByProtocolAndValue(t *testing.T) {
	db := newTestDatabase(t)
	seedTwoTenants(t, db)
	repository := repositories.NewOutgoingHostGormRepository(db)

	https := constants.OutgoingHostProtocolHttps
	http := constants.OutgoingHostProtocolHttp

	httpsInstance := newOutgoingHost("oh-https", "tenant-1", "ts-1", "api.stripe.com", baseTime)
	httpInstance := newOutgoingHost("oh-http", "tenant-1", "ts-1", "api.stripe.com", baseTime)
	httpInstance.Protocol = http

	mustCreateOutgoingHost(t, db, httpsInstance)
	mustCreateOutgoingHost(t, db, httpInstance)
	mustCreateOutgoingHost(t, db, newOutgoingHost("oh-2", "tenant-1", "ts-2", "api.stripe.com", baseTime))
	mustCreateOutgoingHost(t, db, newOutgoingHost("oh-other", "tenant-2", "ts-other", "api.stripe.com", baseTime))

	// Same value, different protocol: each lookup must return its own instance.
	for protocol, expectedId := range map[constants.OutgoingHostProtocol]string{https: "oh-https", http: "oh-http"} {
		found, err := repository.FindByProtocolAndValue(t.Context(), "tenant-1", "ts-1", protocol, "api.stripe.com")

		if err != nil {
			t.Fatalf("expected no error, got %v", err)
		}

		if found == nil || found.ID != expectedId || found.Protocol != protocol {
			t.Errorf("FindByProtocolAndValue(%s) = %+v, expected %s", protocol, found, expectedId)
		}
	}

	cases := map[string]struct {
		tenantId, trafficSourceId string
		protocol                  constants.OutgoingHostProtocol
		value                     string
	}{
		"unknown value":                      {"tenant-1", "ts-1", https, "api.github.com"},
		"value exists only over HTTPS":       {"tenant-1", "ts-2", http, "api.stripe.com"},
		"other tenant's traffic source":      {"tenant-1", "ts-other", https, "api.stripe.com"},
		"right traffic source, wrong tenant": {"tenant-2", "ts-1", https, "api.stripe.com"},
	}

	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			found, err := repository.FindByProtocolAndValue(t.Context(), c.tenantId, c.trafficSourceId, c.protocol, c.value)

			if err != nil {
				t.Fatalf("expected no error, got %v", err)
			}

			if found != nil {
				t.Errorf("expected nil, got %+v", found)
			}
		})
	}
}

// The unique index (traffic_source_id, protocol, value) is the safety net for
// the race between the use case's duplicate check and the insert.
func TestOutgoingHostGormRepository_Create_DuplicateProtocolAndValue_Fails(t *testing.T) {
	db := newTestDatabase(t)
	seedTwoTenants(t, db)
	repository := repositories.NewOutgoingHostGormRepository(db)

	mustCreateOutgoingHost(t, db, newOutgoingHost("oh-1", "tenant-1", "ts-1", "api.stripe.com", baseTime))

	err := repository.Create(t.Context(), newOutgoingHost("oh-2", "tenant-1", "ts-1", "api.stripe.com", baseTime))

	assertDomainErrorKind(t, err, domainErrors.KindAlreadyExists)

	if err.Error() != entities.OutgoingHostAlreadyExists().Error() {
		t.Errorf("message = %q, expected the shared duplicate message %q", err.Error(), entities.OutgoingHostAlreadyExists().Error())
	}

	if notCreated, _ := repository.FindById(t.Context(), "tenant-1", "oh-2"); notCreated != nil {
		t.Errorf("expected the duplicate not to be persisted, got %+v", notCreated)
	}
}

// HTTP and HTTPS are two instances of the same host: each is stored once.
func TestOutgoingHostGormRepository_Create_SameValueOtherProtocol_Succeeds(t *testing.T) {
	db := newTestDatabase(t)
	seedTwoTenants(t, db)
	repository := repositories.NewOutgoingHostGormRepository(db)

	mustCreateOutgoingHost(t, db, newOutgoingHost("oh-https", "tenant-1", "ts-1", "api.stripe.com", baseTime))

	httpInstance := newOutgoingHost("oh-http", "tenant-1", "ts-1", "api.stripe.com", baseTime)
	httpInstance.Protocol = constants.OutgoingHostProtocolHttp

	if err := repository.Create(t.Context(), httpInstance); err != nil {
		t.Fatalf("expected the HTTP instance to be allowed next to the HTTPS one, got %v", err)
	}

	secondHttp := newOutgoingHost("oh-http-2", "tenant-1", "ts-1", "api.stripe.com", baseTime)
	secondHttp.Protocol = constants.OutgoingHostProtocolHttp

	assertDomainErrorKind(t, repository.Create(t.Context(), secondHttp), domainErrors.KindAlreadyExists)

	hosts, _ := repository.FindAll(t.Context(), "tenant-1", "ts-1")

	if len(hosts) != 2 {
		t.Errorf("expected exactly one HTTP and one HTTPS instance, got %d hosts", len(hosts))
	}
}

func TestOutgoingHostGormRepository_Create_SameValueOnOtherTrafficSource_Succeeds(t *testing.T) {
	db := newTestDatabase(t)
	seedTwoTenants(t, db)
	repository := repositories.NewOutgoingHostGormRepository(db)

	mustCreateOutgoingHost(t, db, newOutgoingHost("oh-1", "tenant-1", "ts-1", "api.stripe.com", baseTime))

	if err := repository.Create(t.Context(), newOutgoingHost("oh-2", "tenant-1", "ts-2", "api.stripe.com", baseTime)); err != nil {
		t.Errorf("expected the same value to be allowed on another traffic source, got %v", err)
	}
}

// Proves the foreign key exists: a host can't point to a missing traffic source.
func TestOutgoingHostGormRepository_Create_WithoutExistingTrafficSource_Fails(t *testing.T) {
	db := newTestDatabase(t)
	repository := repositories.NewOutgoingHostGormRepository(db)

	err := repository.Create(t.Context(), newOutgoingHost("oh-1", "tenant-1", "does-not-exist", "api.stripe.com", baseTime))

	if err == nil {
		t.Error("expected the foreign key to reject an outgoing host without a traffic source, got no error")
	}
}

func TestOutgoingHostGormRepository_Delete(t *testing.T) {
	db := newTestDatabase(t)
	seedTwoTenants(t, db)
	repository := repositories.NewOutgoingHostGormRepository(db)

	target := newOutgoingHost("oh-1", "tenant-1", "ts-1", "api.stripe.com", baseTime)
	mustCreateOutgoingHost(t, db, target)
	mustCreateOutgoingHost(t, db, newOutgoingHost("oh-2", "tenant-1", "ts-1", "api.github.com", baseTime))

	t.Run("other tenant does not touch the row", func(t *testing.T) {
		hijack := newOutgoingHost("oh-1", "tenant-2", "ts-other", "api.stripe.com", baseTime)

		assertDomainErrorKind(t, repository.Delete(t.Context(), hijack), domainErrors.KindNotFound)

		if stillThere, _ := repository.FindById(t.Context(), "tenant-1", "oh-1"); stillThere == nil {
			t.Error("expected the row to survive a delete from another tenant")
		}
	})

	t.Run("success removes only the target", func(t *testing.T) {
		if err := repository.Delete(t.Context(), target); err != nil {
			t.Fatalf("expected no error, got %v", err)
		}

		if deleted, _ := repository.FindById(t.Context(), "tenant-1", "oh-1"); deleted != nil {
			t.Error("expected oh-1 to be deleted")
		}

		if untouched, _ := repository.FindById(t.Context(), "tenant-1", "oh-2"); untouched == nil {
			t.Error("expected oh-2 to still exist")
		}
	})

	t.Run("non existent", func(t *testing.T) {
		assertDomainErrorKind(t, repository.Delete(t.Context(), target), domainErrors.KindNotFound)
	})
}

func TestOutgoingHostGormRepository_DeletingTrafficSourceCascades(t *testing.T) {
	db := newTestDatabase(t)
	seedTwoTenants(t, db)
	repository := repositories.NewOutgoingHostGormRepository(db)

	mustCreateOutgoingHost(t, db, newOutgoingHost("oh-1", "tenant-1", "ts-1", "api.stripe.com", baseTime))
	mustCreateOutgoingHost(t, db, newOutgoingHost("oh-2", "tenant-1", "ts-2", "api.stripe.com", baseTime))

	if err := repositories.NewTrafficSourceGormRepository(db).Delete(t.Context(), newTrafficSource("ts-1", "tenant-1", "a.com", baseTime)); err != nil {
		t.Fatalf("expected no error deleting the traffic source, got %v", err)
	}

	if orphan, _ := repository.FindById(t.Context(), "tenant-1", "oh-1"); orphan != nil {
		t.Error("expected ON DELETE CASCADE to remove ts-1's outgoing hosts")
	}

	if sibling, _ := repository.FindById(t.Context(), "tenant-1", "oh-2"); sibling == nil {
		t.Error("expected ts-2's outgoing host to be untouched")
	}
}

func TestOutgoingHostGormRepository_CanceledContext(t *testing.T) {
	db := newTestDatabase(t)
	seedTwoTenants(t, db)
	repository := repositories.NewOutgoingHostGormRepository(db)

	existing := newOutgoingHost("oh-1", "tenant-1", "ts-1", "api.stripe.com", baseTime)
	mustCreateOutgoingHost(t, db, existing)

	ctx := canceledContext(t)

	t.Run("FindAll", func(t *testing.T) {
		_, err := repository.FindAll(ctx, "tenant-1", "ts-1")
		assertCanceled(t, err)
	})

	t.Run("FindById", func(t *testing.T) {
		_, err := repository.FindById(ctx, "tenant-1", "oh-1")
		assertCanceled(t, err)
	})

	t.Run("FindByProtocolAndValue", func(t *testing.T) {
		_, err := repository.FindByProtocolAndValue(ctx, "tenant-1", "ts-1", constants.OutgoingHostProtocolHttps, "api.stripe.com")
		assertCanceled(t, err)
	})

	t.Run("Create", func(t *testing.T) {
		assertCanceled(t, repository.Create(ctx, newOutgoingHost("oh-2", "tenant-1", "ts-1", "api.github.com", baseTime)))

		if notCreated, _ := repository.FindById(t.Context(), "tenant-1", "oh-2"); notCreated != nil {
			t.Errorf("expected nothing to be inserted, got %+v", notCreated)
		}
	})

	t.Run("Delete", func(t *testing.T) {
		assertCanceled(t, repository.Delete(ctx, existing))

		if stillThere, _ := repository.FindById(t.Context(), "tenant-1", "oh-1"); stillThere == nil {
			t.Error("expected the row to survive a canceled delete")
		}
	})
}
