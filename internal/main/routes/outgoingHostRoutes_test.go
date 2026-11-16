package routes_test

import (
	"net/http"
	"testing"
)

func TestOutgoingHostAPI_Create(t *testing.T) {
	api := newTestAPI(t)
	trafficSourceId := api.createTrafficSource(joao, "A", "a.com")

	response := api.do(http.MethodPost, "/traffic-sources/"+trafficSourceId+"/outgoing-hosts", maria,
		`{"value":"  API.Stripe.com ","protocol":"HTTPS"}`)
	response.expectStatus(t, http.StatusCreated)

	body := response.object(t)

	expectKeys(t, body, "id", "value", "protocol", "createdAt")

	if body["value"] != "api.stripe.com" || body["protocol"] != "HTTPS" {
		t.Errorf("expected the normalized value api.stripe.com over HTTPS, got %v", body)
	}
}

func TestOutgoingHostAPI_Create_Rejections(t *testing.T) {
	api := newTestAPI(t)
	trafficSourceId := api.createTrafficSource(joao, "A", "a.com")
	api.createOutgoingHost(joao, trafficSourceId, "api.stripe.com")

	path := "/traffic-sources/" + trafficSourceId + "/outgoing-hosts"

	cases := []struct {
		name            string
		token           string
		path            string
		body            string
		expectedStatus  int
		expectedMessage string
	}{
		{"value with protocol", joao, path, `{"value":"https://api.github.com","protocol":"HTTPS"}`, http.StatusBadRequest, "outgoing host must not include the protocol, send it in the protocol field"},
		{"value with path", joao, path, `{"value":"api.github.com/repos","protocol":"HTTPS"}`, http.StatusBadRequest, "invalid outgoing host"},
		{"invalid protocol", joao, path, `{"value":"api.github.com","protocol":"FTP"}`, http.StatusBadRequest, "invalid outgoing host protocol"},
		{"duplicate after normalization", joao, path, `{"value":"API.STRIPE.COM","protocol":"HTTPS"}`, http.StatusConflict, "there is already an outgoing host for this protocol and value"},
		{"empty value", joao, path, `{"value":"   ","protocol":"HTTPS"}`, http.StatusBadRequest, "outgoing host value is required"},
		{"other organization", pedro, path, `{"value":"api.github.com","protocol":"HTTPS"}`, http.StatusNotFound, "traffic source not found"},
		{"traffic source does not exist", joao, "/traffic-sources/does-not-exist/outgoing-hosts", `{"value":"api.github.com","protocol":"HTTPS"}`, http.StatusNotFound, "traffic source not found"},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			response := api.do(http.MethodPost, c.path, c.token, c.body).expectStatus(t, c.expectedStatus)

			if c.expectedMessage != "" {
				response.expectMessage(t, c.expectedMessage)
			}
		})
	}

	// Missing required fields are rejected by the request validation.
	api.do(http.MethodPost, path, joao, `{"value":"api.github.com"}`).expectStatus(t, http.StatusBadRequest)
	api.do(http.MethodPost, path, joao, `{"protocol":"HTTPS"}`).expectStatus(t, http.StatusBadRequest)

	remaining := api.do(http.MethodGet, path, joao, "").expectStatus(t, http.StatusOK).list(t)

	if len(remaining) != 1 {
		t.Errorf("rejected requests must not create outgoing hosts, got %d", len(remaining))
	}
}

// The same host over HTTP and over HTTPS are two instances, each stored once.
func TestOutgoingHostAPI_HttpAndHttpsAreDistinctInstances(t *testing.T) {
	api := newTestAPI(t)
	trafficSourceId := api.createTrafficSource(joao, "A", "a.com")
	path := "/traffic-sources/" + trafficSourceId + "/outgoing-hosts"

	api.do(http.MethodPost, path, joao, `{"value":"api.stripe.com","protocol":"HTTPS"}`).expectStatus(t, http.StatusCreated)
	api.do(http.MethodPost, path, joao, `{"value":"api.stripe.com","protocol":"HTTP"}`).expectStatus(t, http.StatusCreated)

	api.do(http.MethodPost, path, maria, `{"value":"API.stripe.com","protocol":"HTTPS"}`).expectStatus(t, http.StatusConflict)
	api.do(http.MethodPost, path, maria, `{"value":"API.stripe.com","protocol":"HTTP"}`).expectStatus(t, http.StatusConflict)

	list := api.do(http.MethodGet, path, joao, "").expectStatus(t, http.StatusOK).list(t)

	protocols := map[any]int{}

	for _, host := range list {
		if host["value"] != "api.stripe.com" {
			t.Errorf("unexpected host in list: %v", host)
		}

		protocols[host["protocol"]]++
	}

	if len(list) != 2 || protocols["HTTPS"] != 1 || protocols["HTTP"] != 1 {
		t.Errorf("expected exactly one HTTPS and one HTTP instance, got %v", list)
	}
}

func TestOutgoingHostAPI_List(t *testing.T) {
	api := newTestAPI(t)
	trafficSourceId := api.createTrafficSource(joao, "A", "a.com")
	otherTrafficSourceId := api.createTrafficSource(joao, "B", "b.com")
	path := "/traffic-sources/" + trafficSourceId + "/outgoing-hosts"

	empty := api.do(http.MethodGet, path, joao, "").expectStatus(t, http.StatusOK)

	if string(empty.body) != "[]" {
		t.Errorf("empty list body = %s, expected []", empty.body)
	}

	api.createOutgoingHost(joao, trafficSourceId, "api.stripe.com")
	api.createOutgoingHost(joao, trafficSourceId, "api.github.com")
	api.createOutgoingHost(joao, otherTrafficSourceId, "api.stripe.com")

	list := api.do(http.MethodGet, path, maria, "").expectStatus(t, http.StatusOK).list(t)

	if len(list) != 2 {
		t.Errorf("expected only this traffic source's 2 outgoing hosts, got %d", len(list))
	}

	api.do(http.MethodGet, path, pedro, "").expectStatus(t, http.StatusNotFound)
	api.do(http.MethodGet, "/traffic-sources/does-not-exist/outgoing-hosts", joao, "").expectStatus(t, http.StatusNotFound)
}

// Regression: GET /outgoing-hosts/{id} used to answer 500 because the
// repository filtered by a column that doesn't exist.
func TestOutgoingHostAPI_GetById(t *testing.T) {
	api := newTestAPI(t)
	trafficSourceId := api.createTrafficSource(joao, "A", "a.com")
	api.createOutgoingHost(joao, trafficSourceId, "api.stripe.com")
	outgoingHostId := api.createOutgoingHost(joao, trafficSourceId, "api.github.com")

	body := api.do(http.MethodGet, "/outgoing-hosts/"+outgoingHostId, maria, "").expectStatus(t, http.StatusOK).object(t)

	if body["id"] != outgoingHostId || body["value"] != "api.github.com" {
		t.Errorf("expected outgoing host %s (api.github.com), got %v", outgoingHostId, body)
	}

	api.do(http.MethodGet, "/outgoing-hosts/"+outgoingHostId, pedro, "").
		expectStatus(t, http.StatusNotFound).
		expectMessage(t, "outgoing host not found")

	api.do(http.MethodGet, "/outgoing-hosts/does-not-exist", joao, "").expectStatus(t, http.StatusNotFound)
}

func TestOutgoingHostAPI_Delete(t *testing.T) {
	api := newTestAPI(t)
	trafficSourceId := api.createTrafficSource(joao, "A", "a.com")
	outgoingHostId := api.createOutgoingHost(joao, trafficSourceId, "api.stripe.com")
	path := "/outgoing-hosts/" + outgoingHostId

	api.do(http.MethodDelete, path, pedro, "").expectStatus(t, http.StatusNotFound)
	api.do(http.MethodGet, path, joao, "").expectStatus(t, http.StatusOK)

	deleted := api.do(http.MethodDelete, path, maria, "").expectStatus(t, http.StatusNoContent)

	if len(deleted.body) != 0 {
		t.Errorf("204 must have no body, got %s", deleted.body)
	}

	api.do(http.MethodGet, path, joao, "").expectStatus(t, http.StatusNotFound)
	api.do(http.MethodDelete, path, joao, "").expectStatus(t, http.StatusNotFound)

	// After deleting, the same host can be registered again.
	api.createOutgoingHost(joao, trafficSourceId, "api.stripe.com")
}

func TestOutgoingHostAPI_DeletingTrafficSourceDeletesItsHosts(t *testing.T) {
	api := newTestAPI(t)
	trafficSourceId := api.createTrafficSource(joao, "A", "a.com")
	outgoingHostId := api.createOutgoingHost(joao, trafficSourceId, "api.stripe.com")

	api.do(http.MethodDelete, "/traffic-sources/"+trafficSourceId, joao, "").expectStatus(t, http.StatusNoContent)
	api.do(http.MethodGet, "/outgoing-hosts/"+outgoingHostId, joao, "").expectStatus(t, http.StatusNotFound)
}

func TestOutgoingHostAPI_CanceledRequestChangesNothing(t *testing.T) {
	api := newTestAPI(t)
	trafficSourceId := api.createTrafficSource(joao, "A", "a.com")
	outgoingHostId := api.createOutgoingHost(joao, trafficSourceId, "api.stripe.com")

	api.expectCanceled(t, []canceledRequest{
		{"create", http.MethodPost, "/traffic-sources/" + trafficSourceId + "/outgoing-hosts", `{"value":"api.github.com","protocol":"HTTPS"}`},
		{"list", http.MethodGet, "/traffic-sources/" + trafficSourceId + "/outgoing-hosts", ""},
		{"get", http.MethodGet, "/outgoing-hosts/" + outgoingHostId, ""},
		{"delete", http.MethodDelete, "/outgoing-hosts/" + outgoingHostId, ""},
	})

	outgoingHosts := api.do(http.MethodGet, "/traffic-sources/"+trafficSourceId+"/outgoing-hosts", joao, "").expectStatus(t, http.StatusOK).list(t)

	if len(outgoingHosts) != 1 || outgoingHosts[0]["value"] != "api.stripe.com" {
		t.Errorf("outgoing hosts changed by canceled requests: %v", outgoingHosts)
	}
}
