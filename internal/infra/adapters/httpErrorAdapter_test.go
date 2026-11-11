package adapters_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	domainErrors "github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/errors"
	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/infra/adapters"
)

func TestHandleError_MapsErrorsToStatus(t *testing.T) {
	cases := []struct {
		name            string
		err             error
		expectedStatus  int
		expectedMessage string
	}{
		{"domain not found", domainErrors.NotFound("thing not found"), http.StatusNotFound, "thing not found"},
		{"domain already exists", domainErrors.AlreadyExists("thing exists"), http.StatusConflict, "thing exists"},
		{"domain conflict", domainErrors.Conflict("thing conflicts"), http.StatusConflict, "thing conflicts"},
		{"domain invalid input", domainErrors.Invalid("bad thing"), http.StatusBadRequest, "bad thing"},
		{"domain forbidden", domainErrors.Forbidden("not yours"), http.StatusForbidden, "not yours"},
		{"wrapped domain error", fmt.Errorf("context: %w", domainErrors.NotFound("wrapped")), http.StatusNotFound, "wrapped"},
		{"http error passes through", adapters.NewUnauthorized("no token"), http.StatusUnauthorized, "no token"},
		// The client gave up: not a server failure, so it must not count as a 500.
		{"context canceled", context.Canceled, 499, "client closed request"},
		{"wrapped context canceled", fmt.Errorf("query: %w", context.Canceled), 499, "client closed request"},
		{"deadline exceeded", context.DeadlineExceeded, http.StatusGatewayTimeout, "request timeout"},
		{"wrapped deadline exceeded", fmt.Errorf("query: %w", context.DeadlineExceeded), http.StatusGatewayTimeout, "request timeout"},
		// Unknown errors (e.g. a database failure) must not leak internals.
		{"unknown error", errors.New("sql: connection refused at 10.0.0.5"), http.StatusInternalServerError, "Internal server error"},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			recorder := httptest.NewRecorder()

			adapters.HandleError(recorder, c.err)

			if recorder.Code != c.expectedStatus {
				t.Errorf("status = %d, expected %d", recorder.Code, c.expectedStatus)
			}

			if contentType := recorder.Header().Get("Content-Type"); contentType != "application/json" {
				t.Errorf("Content-Type = %q, expected %q", contentType, "application/json")
			}

			var body map[string]string

			if err := json.Unmarshal(recorder.Body.Bytes(), &body); err != nil {
				t.Fatalf("expected a JSON body, got %s", recorder.Body.String())
			}

			if body["message"] != c.expectedMessage {
				t.Errorf("message = %q, expected %q", body["message"], c.expectedMessage)
			}

			if len(body) != 1 {
				t.Errorf("expected only the message field, got %v", body)
			}
		})
	}
}
