package outgoingPathUseCases_test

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

// seedRepositories returns fakes holding outgoing host oh-1 (tenant-1) with
// outgoing path op-1 ("/v1/charges"), plus oh-other / op-other in tenant-2.
// Recorded contexts are cleared so only the use case's own calls are counted.
func seedRepositories(t *testing.T) (*fakeOutgoingHostRepository, *fakeOutgoingPathRepository) {
	t.Helper()

	outgoingHostRepository := newFakeOutgoingHostRepository()
	outgoingHostRepository.Create(t.Context(), newOutgoingHost("oh-1", "tenant-1"))
	outgoingHostRepository.Create(t.Context(), newOutgoingHost("oh-other", "tenant-2"))

	outgoingPathRepository := newFakeOutgoingPathRepository()
	outgoingPathRepository.Create(t.Context(), newOutgoingPath("op-1", "tenant-1", "oh-1", "/v1/charges"))
	outgoingPathRepository.Create(t.Context(), newOutgoingPath("op-other", "tenant-2", "oh-other", "/v1/charges"))

	outgoingHostRepository.contexts = nil
	outgoingPathRepository.contexts = nil

	return outgoingHostRepository, outgoingPathRepository
}

func newOutgoingHost(id string, tenantId string) *entities.OutgoingHost {
	return &entities.OutgoingHost{
		ID:              id,
		Value:           "api.stripe.com",
		Protocol:        constants.OutgoingHostProtocolHttps,
		TrafficSourceId: "ts-" + id,
		TenantId:        tenantId,
		CreatedAt:       time.Date(2024, 1, 1, 12, 0, 0, 0, time.UTC),
	}
}

func newOutgoingPath(id string, tenantId string, outgoingHostId string, value string) *entities.OutgoingPath {
	return &entities.OutgoingPath{
		ID:             id,
		Value:          value,
		OutgoingHostId: outgoingHostId,
		TenantId:       tenantId,
		CreatedAt:      time.Date(2024, 1, 1, 12, 0, 0, 0, time.UTC),
	}
}
