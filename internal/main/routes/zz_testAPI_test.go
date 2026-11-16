package routes_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"slices"
	"testing"

	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/infra/database"
	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/infra/gateways"
	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/infra/repositories"
	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/main/routes"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// Tokens understood by MockAuthGateway: "<userId>:<tenantId>".
// joao and maria belong to the same organization; pedro does not.
const (
	joao  = "joao:loja-x"
	maria = "maria:loja-x"
	pedro = "pedro:loja-y"
)

// testAPI wires the real routes, factories, use cases and GORM repositories
// against a throwaway SQLite file -- the same graph main.go builds, minus the
// network listener. Requests go straight into the mux.
type testAPI struct {
	t   *testing.T
	mux *http.ServeMux
}

func newTestAPI(t *testing.T) *testAPI {
	t.Helper()

	db, err := database.NewSQliteConnection(filepath.Join(t.TempDir(), "api.db"))

	if err != nil {
		t.Fatalf("failed to open test database: %v", err)
	}

	db = db.Session(&gorm.Session{Logger: logger.Default.LogMode(logger.Silent)})

	if err := database.Migrate(db); err != nil {
		t.Fatalf("failed to migrate test database: %v", err)
	}

	t.Cleanup(func() {
		if sqlDB, err := db.DB(); err == nil {
			sqlDB.Close()
		}
	})

	trafficSourceRepository := repositories.NewTrafficSourceGormRepository(db)
	webhookRepository := repositories.NewWebhookGormRepository(db)
	outgoingHostRepository := repositories.NewOutgoingHostGormRepository(db)
	outgoingPathRepository := repositories.NewOutgoingPathGormRepository(db)
	authGateway := &gateways.MockAuthGateway{}

	mux := http.NewServeMux()
	routes.RegisterTrafficSourceRoutes(mux, trafficSourceRepository, authGateway)
	routes.RegisterWebhookRoutes(mux, trafficSourceRepository, webhookRepository, authGateway)
	routes.RegisterOutgoingHostRoutes(mux, trafficSourceRepository, outgoingHostRepository, authGateway)
	routes.RegisterOutgoingPathRoutes(mux, outgoingHostRepository, outgoingPathRepository, authGateway)

	return &testAPI{t: t, mux: mux}
}

type apiResponse struct {
	status int
	header http.Header
	body   []byte
}

// do sends a request. token == "" means no Authorization header at all;
// body == "" means no request body.
func (api *testAPI) do(method string, path string, token string, body string) apiResponse {
	api.t.Helper()

	return api.doWithContext(api.t.Context(), method, path, token, body)
}

// doWithContext sends a request carrying the given context, e.g. one that is
// already canceled, simulating a client that gave up.
func (api *testAPI) doWithContext(ctx context.Context, method string, path string, token string, body string) apiResponse {
	api.t.Helper()

	var reader *bytes.Reader

	if body == "" {
		reader = bytes.NewReader(nil)
	} else {
		reader = bytes.NewReader([]byte(body))
	}

	request := httptest.NewRequest(method, path, reader).WithContext(ctx)

	if token != "" {
		request.Header.Set("Authorization", "Bearer "+token)
	}

	if body != "" {
		request.Header.Set("Content-Type", "application/json")
	}

	recorder := httptest.NewRecorder()
	api.mux.ServeHTTP(recorder, request)

	return apiResponse{status: recorder.Code, header: recorder.Header(), body: recorder.Body.Bytes()}
}

func (r apiResponse) expectStatus(t *testing.T, expected int) apiResponse {
	t.Helper()

	if r.status != expected {
		t.Fatalf("status = %d, expected %d (body: %s)", r.status, expected, r.body)
	}

	return r
}

func (r apiResponse) object(t *testing.T) map[string]any {
	t.Helper()

	var object map[string]any

	if err := json.Unmarshal(r.body, &object); err != nil {
		t.Fatalf("expected a JSON object, got %s", r.body)
	}

	return object
}

func (r apiResponse) list(t *testing.T) []map[string]any {
	t.Helper()

	var list []map[string]any

	if err := json.Unmarshal(r.body, &list); err != nil {
		t.Fatalf("expected a JSON array, got %s", r.body)
	}

	return list
}

func (r apiResponse) expectMessage(t *testing.T, expected string) {
	t.Helper()

	if message := r.object(t)["message"]; message != expected {
		t.Errorf("message = %v, expected %q", message, expected)
	}
}

func expectKeys(t *testing.T, object map[string]any, expected ...string) {
	t.Helper()

	keys := make([]string, 0, len(object))

	for key := range object {
		keys = append(keys, key)
	}

	slices.Sort(keys)
	slices.Sort(expected)

	if !slices.Equal(keys, expected) {
		t.Errorf("JSON keys = %v, expected %v", keys, expected)
	}
}

func (api *testAPI) createTrafficSource(token string, name string, domain string) string {
	api.t.Helper()

	response := api.do(http.MethodPost, "/traffic-sources", token, `{"name":"`+name+`","trafficDomain":"`+domain+`"}`)
	response.expectStatus(api.t, http.StatusCreated)

	return response.object(api.t)["id"].(string)
}

func (api *testAPI) createOutgoingHost(token string, trafficSourceId string, value string) string {
	api.t.Helper()

	body := `{"value":"` + value + `","protocol":"HTTPS"}`
	response := api.do(http.MethodPost, "/traffic-sources/"+trafficSourceId+"/outgoing-hosts", token, body)
	response.expectStatus(api.t, http.StatusCreated)

	return response.object(api.t)["id"].(string)
}

func (api *testAPI) createOutgoingPath(token string, outgoingHostId string, value string) string {
	api.t.Helper()

	response := api.do(http.MethodPost, "/outgoing-hosts/"+outgoingHostId+"/outgoing-paths", token, `{"value":"`+value+`"}`)
	response.expectStatus(api.t, http.StatusCreated)

	return response.object(api.t)["id"].(string)
}

func (api *testAPI) createWebhook(token string, trafficSourceId string, level string, webhookType string) string {
	api.t.Helper()

	body := `{"level":"` + level + `","type":"` + webhookType + `","value":"https://example.com/hook"}`
	response := api.do(http.MethodPost, "/traffic-sources/"+trafficSourceId+"/webhooks", token, body)
	response.expectStatus(api.t, http.StatusCreated)

	return response.object(api.t)["id"].(string)
}

type canceledRequest struct {
	name   string
	method string
	path   string
	body   string
}

// expectCanceled sends each request with an already canceled context,
// simulating a client that gave up. The context must travel controller ->
// use case -> repository -> GORM, so the operation is aborted with 499. If any
// layer dropped the context, the operation would go through instead: callers
// then check that nothing changed in the database.
func (api *testAPI) expectCanceled(t *testing.T, requests []canceledRequest) {
	t.Helper()

	canceled, cancel := context.WithCancel(t.Context())
	cancel()

	for _, request := range requests {
		t.Run(request.name, func(t *testing.T) {
			api.doWithContext(canceled, request.method, request.path, joao, request.body).
				expectStatus(t, 499).
				expectMessage(t, "client closed request")
		})
	}
}
