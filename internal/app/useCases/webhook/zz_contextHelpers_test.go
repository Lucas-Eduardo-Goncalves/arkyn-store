package webhookUseCases_test

import (
	"context"
	"testing"

	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/constants"
	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/entities"
)

type contextTag struct{}

// taggedContext returns a context the test can recognize later, to prove the
// use case handed *this* context to the repositories instead of creating its own.
func taggedContext(t *testing.T) context.Context {
	return context.WithValue(t.Context(), contextTag{}, "from-the-caller")
}

// assertPropagated checks that a repository received exactly the expected
// number of calls, and that every one of them carried the caller's context.
// A cancellation test can't see this: it stops at the first call, so a later
// call using context.Background() would go unnoticed.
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

// seedWebhookRepositories returns fakes holding one traffic source (ts-1) and
// one webhook (wh-1) in tenant-1, with the recorded contexts cleared so only
// the use case's own calls are counted.
func seedWebhookRepositories(t *testing.T) (*fakeTrafficSourceRepository, *fakeWebhookRepository) {
	t.Helper()

	trafficSourceRepository := newFakeTrafficSourceRepository()
	trafficSourceRepository.Create(t.Context(), &entities.TrafficSource{ID: "ts-1", TenantId: "tenant-1"})

	webhookRepository := newFakeWebhookRepository()
	webhookRepository.Create(t.Context(), &entities.Webhook{
		ID:              "wh-1",
		TenantId:        "tenant-1",
		TrafficSourceId: "ts-1",
		Level:           constants.WebhookLevelInfo,
		Type:            constants.WebhookTypeEmail,
		Value:           "ops@example.com",
	})

	trafficSourceRepository.contexts = nil
	webhookRepository.contexts = nil

	return trafficSourceRepository, webhookRepository
}
