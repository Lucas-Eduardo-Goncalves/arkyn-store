package repositories_test

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
	"time"

	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/constants"
	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/entities"
	domainErrors "github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/errors"
	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/infra/database"
	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/infra/repositories"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// newTestDatabase opens a brand-new SQLite file inside a per-test temporary
// directory, using the real connection function (so the same pragmas apply,
// including foreign_keys) and the real migrations. Every test gets its own
// isolated database, and it is removed automatically when the test ends.
func newTestDatabase(t *testing.T) *gorm.DB {
	t.Helper()

	db, err := database.NewSQliteConnection(filepath.Join(t.TempDir(), "test.db"))

	if err != nil {
		t.Fatalf("failed to open test database: %v", err)
	}

	db = db.Session(&gorm.Session{Logger: logger.Default.LogMode(logger.Silent)})

	if err := database.Migrate(db); err != nil {
		t.Fatalf("failed to migrate test database: %v", err)
	}

	t.Cleanup(func() {
		sqlDB, err := db.DB()

		if err == nil {
			sqlDB.Close()
		}
	})

	return db
}

var baseTime = time.Date(2024, 1, 1, 12, 0, 0, 0, time.UTC)

func newTrafficSource(id string, tenantId string, trafficDomain string, createdAt time.Time) *entities.TrafficSource {
	return &entities.TrafficSource{
		ID:            id,
		Name:          "Traffic source " + id,
		TrafficDomain: trafficDomain,
		TenantId:      tenantId,
		CreatedAt:     createdAt,
		UpdatedAt:     createdAt,
	}
}

func newWebhook(
	id string,
	tenantId string,
	trafficSourceId string,
	level constants.WebhookLevel,
	webhookType constants.WebhookType,
	createdAt time.Time,
) *entities.Webhook {
	return &entities.Webhook{
		ID:              id,
		Level:           level,
		Type:            webhookType,
		Value:           "https://example.com/" + id,
		TrafficSourceId: trafficSourceId,
		TenantId:        tenantId,
		CreatedAt:       createdAt,
		UpdatedAt:       createdAt,
	}
}

func newOutgoingHost(id string, tenantId string, trafficSourceId string, value string, createdAt time.Time) *entities.OutgoingHost {
	return &entities.OutgoingHost{
		ID:              id,
		Value:           value,
		Protocol:        constants.OutgoingHostProtocolHttps,
		TrafficSourceId: trafficSourceId,
		TenantId:        tenantId,
		CreatedAt:       createdAt,
	}
}

func mustCreateOutgoingHost(t *testing.T, db *gorm.DB, outgoingHost *entities.OutgoingHost) {
	t.Helper()

	if err := repositories.NewOutgoingHostGormRepository(db).Create(t.Context(), outgoingHost); err != nil {
		t.Fatalf("failed to create outgoing host %q: %v", outgoingHost.ID, err)
	}
}

func newOutgoingPath(id string, tenantId string, outgoingHostId string, value string, createdAt time.Time) *entities.OutgoingPath {
	return &entities.OutgoingPath{
		ID:             id,
		Value:          value,
		OutgoingHostId: outgoingHostId,
		TenantId:       tenantId,
		CreatedAt:      createdAt,
	}
}

func mustCreateOutgoingPath(t *testing.T, db *gorm.DB, outgoingPath *entities.OutgoingPath) {
	t.Helper()

	if err := repositories.NewOutgoingPathGormRepository(db).Create(t.Context(), outgoingPath); err != nil {
		t.Fatalf("failed to create outgoing path %q: %v", outgoingPath.ID, err)
	}
}

func mustCreateTrafficSource(t *testing.T, db *gorm.DB, trafficSource *entities.TrafficSource) {
	t.Helper()

	if err := repositories.NewTrafficSourceGormRepository(db).Create(t.Context(), trafficSource); err != nil {
		t.Fatalf("failed to create traffic source %q: %v", trafficSource.ID, err)
	}
}

func mustCreateWebhook(t *testing.T, db *gorm.DB, webhook *entities.Webhook) {
	t.Helper()

	if err := repositories.NewWebhookGormRepository(db).Create(t.Context(), webhook); err != nil {
		t.Fatalf("failed to create webhook %q: %v", webhook.ID, err)
	}
}

func assertDomainErrorKind(t *testing.T, err error, expected domainErrors.Kind) {
	t.Helper()

	var domainErr *domainErrors.DomainError

	if !errors.As(err, &domainErr) {
		t.Fatalf("expected a domainErrors.DomainError, got %v", err)
	}

	if domainErr.Kind != expected {
		t.Errorf("Kind = %v, expected %v", domainErr.Kind, expected)
	}
}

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
