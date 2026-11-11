package adapters_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/infra/adapters"
)

func TestWriteJSON_WritesStatusHeaderAndBody(t *testing.T) {
	recorder := httptest.NewRecorder()

	err := adapters.WriteJSON(recorder, http.StatusCreated, map[string]string{"id": "ts-1"})

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if recorder.Code != http.StatusCreated {
		t.Errorf("status = %d, expected %d", recorder.Code, http.StatusCreated)
	}

	if contentType := recorder.Header().Get("Content-Type"); contentType != "application/json" {
		t.Errorf("Content-Type = %q, expected %q", contentType, "application/json")
	}

	if body := recorder.Body.String(); body != `{"id":"ts-1"}` {
		t.Errorf("body = %s, expected %s", body, `{"id":"ts-1"}`)
	}
}

// spyResponseWriter records whether anything was sent to the client.
type spyResponseWriter struct {
	header        http.Header
	wroteHeader   bool
	wroteBodySize int
}

func (s *spyResponseWriter) Header() http.Header {
	if s.header == nil {
		s.header = http.Header{}
	}

	return s.header
}

func (s *spyResponseWriter) WriteHeader(int) {
	s.wroteHeader = true
}

func (s *spyResponseWriter) Write(body []byte) (int, error) {
	s.wroteBodySize += len(body)
	return len(body), nil
}

// If serialization fails, nothing may have been sent yet -- otherwise the
// client would get a success status that the error handler can no longer fix.
func TestWriteJSON_MarshalFailure_WritesNothing(t *testing.T) {
	spy := &spyResponseWriter{}

	err := adapters.WriteJSON(spy, http.StatusOK, make(chan int))

	if err == nil {
		t.Fatal("expected a marshal error for an unserializable payload, got nil")
	}

	if spy.wroteHeader || spy.wroteBodySize > 0 {
		t.Errorf("expected nothing to be written, got header=%v body=%d bytes", spy.wroteHeader, spy.wroteBodySize)
	}
}
