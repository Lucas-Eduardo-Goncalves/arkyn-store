package trafficSourceUseCases_test

import (
	"context"
	"testing"
)

type contextTag struct{}

// taggedContext returns a context the test can recognize later, to prove the
// use case handed *this* context to the repository instead of creating its own.
func taggedContext(t *testing.T) context.Context {
	return context.WithValue(t.Context(), contextTag{}, "from-the-caller")
}

// assertPropagated checks that the repository received exactly the expected
// number of calls, and that every one of them carried the caller's context.
// A cancellation test can't see this: it stops at the first call, so a later
// call using context.Background() would go unnoticed.
func assertPropagated(t *testing.T, received []context.Context, expectedCalls int) {
	t.Helper()

	if len(received) != expectedCalls {
		t.Fatalf("repository received %d calls, expected %d", len(received), expectedCalls)
	}

	for i, ctx := range received {
		if ctx.Value(contextTag{}) != "from-the-caller" {
			t.Errorf("repository call #%d did not receive the caller's context", i+1)
		}
	}
}
