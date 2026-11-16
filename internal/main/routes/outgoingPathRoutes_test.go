package routes_test

import (
	"net/http"
	"testing"
)

func TestOutgoingPathAPI_Create(t *testing.T) {
	api := newTestAPI(t)
	trafficSourceId := api.createTrafficSource(joao, "A", "a.com")
	outgoingHostId := api.createOutgoingHost(joao, trafficSourceId, "api.stripe.com")

	response := api.do(http.MethodPost, "/outgoing-hosts/"+outgoingHostId+"/outgoing-paths", maria, `{"value":"  /v1/charges/ "}`)
	response.expectStatus(t, http.StatusCreated)

	body := response.object(t)

	expectKeys(t, body, "id", "value", "createdAt")

	if body["value"] != "/v1/charges" {
		t.Errorf("expected the normalized value /v1/charges, got %v", body)
	}
}

func TestOutgoingPathAPI_Create_Rejections(t *testing.T) {
	api := newTestAPI(t)
	trafficSourceId := api.createTrafficSource(joao, "A", "a.com")
	outgoingHostId := api.createOutgoingHost(joao, trafficSourceId, "api.stripe.com")
	api.createOutgoingPath(joao, outgoingHostId, "/v1/charges")

	path := "/outgoing-hosts/" + outgoingHostId + "/outgoing-paths"

	cases := []struct {
		name            string
		token           string
		path            string
		body            string
		expectedStatus  int
		expectedMessage string
	}{
		{"without leading /", joao, path, `{"value":"v1/customers"}`, http.StatusBadRequest, "outgoing path must start with /"},
		{"full url", joao, path, `{"value":"https://api.stripe.com/v1/customers"}`, http.StatusBadRequest, "outgoing path must start with /"},
		{"with query", joao, path, `{"value":"/v1/customers?limit=10"}`, http.StatusBadRequest, "outgoing path must not include query string or fragment"},
		{"empty value", joao, path, `{"value":"   "}`, http.StatusBadRequest, "outgoing path value is required"},
		{"duplicate after normalization", joao, path, `{"value":"/v1/charges/"}`, http.StatusConflict, "there is already an outgoing path for this value"},
		{"other organization", pedro, path, `{"value":"/v1/customers"}`, http.StatusNotFound, "outgoing host not found"},
		{"outgoing host does not exist", joao, "/outgoing-hosts/does-not-exist/outgoing-paths", `{"value":"/v1/customers"}`, http.StatusNotFound, "outgoing host not found"},
		{"missing value", joao, path, `{}`, http.StatusBadRequest, ""},
		{"unknown field", joao, path, `{"value":"/v1/customers","method":"GET"}`, http.StatusBadRequest, "invalid request body"},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			response := api.do(http.MethodPost, c.path, c.token, c.body).expectStatus(t, c.expectedStatus)

			if c.expectedMessage != "" {
				response.expectMessage(t, c.expectedMessage)
			}
		})
	}

	remaining := api.do(http.MethodGet, path, joao, "").expectStatus(t, http.StatusOK).list(t)

	if len(remaining) != 1 {
		t.Errorf("rejected requests must not create outgoing paths, got %d", len(remaining))
	}
}

// The same path can exist under the HTTP and the HTTPS instance of a host.
func TestOutgoingPathAPI_SameValueOnHttpAndHttpsHosts(t *testing.T) {
	api := newTestAPI(t)
	trafficSourceId := api.createTrafficSource(joao, "A", "a.com")
	hostsPath := "/traffic-sources/" + trafficSourceId + "/outgoing-hosts"

	httpsHostId := api.do(http.MethodPost, hostsPath, joao, `{"value":"api.stripe.com","protocol":"HTTPS"}`).
		expectStatus(t, http.StatusCreated).object(t)["id"].(string)
	httpHostId := api.do(http.MethodPost, hostsPath, joao, `{"value":"api.stripe.com","protocol":"HTTP"}`).
		expectStatus(t, http.StatusCreated).object(t)["id"].(string)

	api.createOutgoingPath(joao, httpsHostId, "/v1/charges")
	api.createOutgoingPath(joao, httpHostId, "/v1/charges")
}

func TestOutgoingPathAPI_List(t *testing.T) {
	api := newTestAPI(t)
	trafficSourceId := api.createTrafficSource(joao, "A", "a.com")
	outgoingHostId := api.createOutgoingHost(joao, trafficSourceId, "api.stripe.com")
	otherOutgoingHostId := api.createOutgoingHost(joao, trafficSourceId, "api.github.com")
	path := "/outgoing-hosts/" + outgoingHostId + "/outgoing-paths"

	empty := api.do(http.MethodGet, path, joao, "").expectStatus(t, http.StatusOK)

	if string(empty.body) != "[]" {
		t.Errorf("empty list body = %s, expected []", empty.body)
	}

	api.createOutgoingPath(joao, outgoingHostId, "/v1/charges")
	api.createOutgoingPath(joao, outgoingHostId, "/v1/customers")
	api.createOutgoingPath(joao, otherOutgoingHostId, "/v1/charges")

	list := api.do(http.MethodGet, path, maria, "").expectStatus(t, http.StatusOK).list(t)

	if len(list) != 2 {
		t.Errorf("expected only this outgoing host's 2 outgoing paths, got %d", len(list))
	}

	api.do(http.MethodGet, path, pedro, "").expectStatus(t, http.StatusNotFound)
	api.do(http.MethodGet, "/outgoing-hosts/does-not-exist/outgoing-paths", joao, "").expectStatus(t, http.StatusNotFound)
}

// Regression: the controller used to swallow the use case error, so a missing
// path crashed on a nil entity instead of answering 404.
func TestOutgoingPathAPI_GetById(t *testing.T) {
	api := newTestAPI(t)
	trafficSourceId := api.createTrafficSource(joao, "A", "a.com")
	outgoingHostId := api.createOutgoingHost(joao, trafficSourceId, "api.stripe.com")
	api.createOutgoingPath(joao, outgoingHostId, "/v1/charges")
	outgoingPathId := api.createOutgoingPath(joao, outgoingHostId, "/v1/customers")

	body := api.do(http.MethodGet, "/outgoing-paths/"+outgoingPathId, maria, "").expectStatus(t, http.StatusOK).object(t)

	if body["id"] != outgoingPathId || body["value"] != "/v1/customers" {
		t.Errorf("expected outgoing path %s (/v1/customers), got %v", outgoingPathId, body)
	}

	api.do(http.MethodGet, "/outgoing-paths/"+outgoingPathId, pedro, "").
		expectStatus(t, http.StatusNotFound).
		expectMessage(t, "outgoing path not found")

	api.do(http.MethodGet, "/outgoing-paths/does-not-exist", joao, "").
		expectStatus(t, http.StatusNotFound).
		expectMessage(t, "outgoing path not found")
}

func TestOutgoingPathAPI_Delete(t *testing.T) {
	api := newTestAPI(t)
	trafficSourceId := api.createTrafficSource(joao, "A", "a.com")
	outgoingHostId := api.createOutgoingHost(joao, trafficSourceId, "api.stripe.com")
	outgoingPathId := api.createOutgoingPath(joao, outgoingHostId, "/v1/charges")
	path := "/outgoing-paths/" + outgoingPathId

	api.do(http.MethodDelete, path, pedro, "").expectStatus(t, http.StatusNotFound)
	api.do(http.MethodGet, path, joao, "").expectStatus(t, http.StatusOK)

	deleted := api.do(http.MethodDelete, path, maria, "").expectStatus(t, http.StatusNoContent)

	if len(deleted.body) != 0 {
		t.Errorf("204 must have no body, got %s", deleted.body)
	}

	if contentType := deleted.header.Get("Content-Type"); contentType != "" {
		t.Errorf("204 must have no Content-Type, got %q", contentType)
	}

	api.do(http.MethodGet, path, joao, "").expectStatus(t, http.StatusNotFound)
	api.do(http.MethodDelete, path, joao, "").expectStatus(t, http.StatusNotFound)

	// After deleting, the same path can be registered again.
	api.createOutgoingPath(joao, outgoingHostId, "/v1/charges")
}

func TestOutgoingPathAPI_DeletingParentsDeletesPaths(t *testing.T) {
	api := newTestAPI(t)
	trafficSourceId := api.createTrafficSource(joao, "A", "a.com")
	outgoingHostId := api.createOutgoingHost(joao, trafficSourceId, "api.stripe.com")
	otherOutgoingHostId := api.createOutgoingHost(joao, trafficSourceId, "api.github.com")
	outgoingPathId := api.createOutgoingPath(joao, outgoingHostId, "/v1/charges")
	otherOutgoingPathId := api.createOutgoingPath(joao, otherOutgoingHostId, "/v1/charges")

	api.do(http.MethodDelete, "/outgoing-hosts/"+outgoingHostId, joao, "").expectStatus(t, http.StatusNoContent)
	api.do(http.MethodGet, "/outgoing-paths/"+outgoingPathId, joao, "").expectStatus(t, http.StatusNotFound)
	api.do(http.MethodGet, "/outgoing-paths/"+otherOutgoingPathId, joao, "").expectStatus(t, http.StatusOK)

	api.do(http.MethodDelete, "/traffic-sources/"+trafficSourceId, joao, "").expectStatus(t, http.StatusNoContent)
	api.do(http.MethodGet, "/outgoing-paths/"+otherOutgoingPathId, joao, "").expectStatus(t, http.StatusNotFound)
}

func TestOutgoingPathAPI_CanceledRequestChangesNothing(t *testing.T) {
	api := newTestAPI(t)
	trafficSourceId := api.createTrafficSource(joao, "A", "a.com")
	outgoingHostId := api.createOutgoingHost(joao, trafficSourceId, "api.stripe.com")
	outgoingPathId := api.createOutgoingPath(joao, outgoingHostId, "/v1/charges")

	api.expectCanceled(t, []canceledRequest{
		{"create", http.MethodPost, "/outgoing-hosts/" + outgoingHostId + "/outgoing-paths", `{"value":"/v1/customers"}`},
		{"list", http.MethodGet, "/outgoing-hosts/" + outgoingHostId + "/outgoing-paths", ""},
		{"get", http.MethodGet, "/outgoing-paths/" + outgoingPathId, ""},
		{"delete", http.MethodDelete, "/outgoing-paths/" + outgoingPathId, ""},
	})

	outgoingPaths := api.do(http.MethodGet, "/outgoing-hosts/"+outgoingHostId+"/outgoing-paths", joao, "").expectStatus(t, http.StatusOK).list(t)

	if len(outgoingPaths) != 1 || outgoingPaths[0]["value"] != "/v1/charges" {
		t.Errorf("outgoing paths changed by canceled requests: %v", outgoingPaths)
	}
}
