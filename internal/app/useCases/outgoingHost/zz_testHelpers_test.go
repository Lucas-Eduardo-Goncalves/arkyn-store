package outgoingHostUseCases_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/constants"
	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/entities"
	domainErrors "github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/errors"
)

type contextTag struct{}

// taggedContext returns a context the test can recognize later, to prove the
// use case handed *this* context to the repositories instead of creating its own.
func taggedContext(t *testing.T) context.Context {
	return context.WithValue(t.Context(), contextTag{}, "from-the-caller")
}

// assertPropagated checks that a repository received exactly the expected
// number of calls, and that every one of them carried the caller's context.
func assertPropagated(t *testing.T, repository string, received []context.Context, expectedCalls int) {
	t.Helper()

	if len(received) != expectedCalls {
		t.Fatalf("%s received %d calls, expected %d", repository, len(received), expectedCalls)
	}

	for i, ctx := range received {
		if ctx.Value(contextTag{}) != "from-the-caller" {
			t.Errorf("%s call #%d did not receive the caller's context", repository, i+1)
		}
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

// seedRepositories returns fakes holding traffic source ts-1 (tenant-1) with
// outgoing host oh-1 ("api.stripe.com"), plus ts-other / oh-other in tenant-2.
// Recorded contexts are cleared so only the use case's own calls are counted.
func seedRepositories(t *testing.T) (*fakeTrafficSourceRepository, *fakeOutgoingHostRepository) {
	t.Helper()

	trafficSourceRepository := newFakeTrafficSourceRepository()
	trafficSourceRepository.Create(t.Context(), &entities.TrafficSource{ID: "ts-1", TenantId: "tenant-1"})
	trafficSourceRepository.Create(t.Context(), &entities.TrafficSource{ID: "ts-other", TenantId: "tenant-2"})

	outgoingHostRepository := newFakeOutgoingHostRepository()
	outgoingHostRepository.Create(t.Context(), newOutgoingHost("oh-1", "tenant-1", "ts-1", "api.stripe.com"))
	outgoingHostRepository.Create(t.Context(), newOutgoingHost("oh-other", "tenant-2", "ts-other", "api.stripe.com"))

	trafficSourceRepository.contexts = nil
	outgoingHostRepository.contexts = nil

	return trafficSourceRepository, outgoingHostRepository
}

func newTrafficSourceForTenant(id string, tenantId string) *entities.TrafficSource {
	return &entities.TrafficSource{ID: id, TenantId: tenantId}
}

func newOutgoingHost(id string, tenantId string, trafficSourceId string, value string) *entities.OutgoingHost {
	return &entities.OutgoingHost{
		ID:              id,
		Value:           value,
		Protocol:        constants.OutgoingHostProtocolHttps,
		TrafficSourceId: trafficSourceId,
		TenantId:        tenantId,
		CreatedAt:       time.Date(2024, 1, 1, 12, 0, 0, 0, time.UTC),
	}
}
