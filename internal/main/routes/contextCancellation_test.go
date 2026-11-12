package routes_test

import (
	"context"
	"net/http"
	"testing"
)

// A request whose context is already canceled simulates a client that gave
// up. The context must travel controller -> use case -> repository -> GORM,
// so the operation is aborted (499) and nothing changes in the database.
// If any layer dropped the context, the operation would go through and these
// tests would fail.
func TestAPI_CanceledRequestChangesNothing(t *testing.T) {
	api := newTestAPI(t)

	trafficSourceId := api.createTrafficSource(joao, "A", "a.com")
	webhookId := api.createWebhook(joao, trafficSourceId, "INFO", "EMAIL")
	outgoingHostId := api.createOutgoingHost(joao, trafficSourceId, "api.stripe.com")

	canceled, cancel := context.WithCancel(t.Context())
	cancel()

	requests := []struct {
		name   string
		method string
		path   string
		body   string
	}{
		{"create traffic source", http.MethodPost, "/traffic-sources", `{"name":"B","trafficDomain":"b.com"}`},
		{"update traffic source", http.MethodPut, "/traffic-sources/" + trafficSourceId, `{"name":"Changed"}`},
		{"delete traffic source", http.MethodDelete, "/traffic-sources/" + trafficSourceId, ""},
		{"list traffic sources", http.MethodGet, "/traffic-sources", ""},
		{"create webhook", http.MethodPost, "/traffic-sources/" + trafficSourceId + "/webhooks", `{"level":"FATAL","type":"SMS","value":"+5511999999999"}`},
		{"update webhook", http.MethodPut, "/webhooks/" + webhookId, `{"value":"https://changed.example"}`},
		{"delete webhook", http.MethodDelete, "/webhooks/" + webhookId, ""},
		{"get webhook", http.MethodGet, "/webhooks/" + webhookId, ""},
		{"create outgoing host", http.MethodPost, "/traffic-sources/" + trafficSourceId + "/outgoing-hosts", `{"value":"api.github.com","protocol":"HTTPS"}`},
		{"list outgoing hosts", http.MethodGet, "/traffic-sources/" + trafficSourceId + "/outgoing-hosts", ""},
		{"get outgoing host", http.MethodGet, "/outgoing-hosts/" + outgoingHostId, ""},
		{"delete outgoing host", http.MethodDelete, "/outgoing-hosts/" + outgoingHostId, ""},
	}

	for _, request := range requests {
		t.Run(request.name, func(t *testing.T) {
			api.doWithContext(canceled, request.method, request.path, joao, request.body).
				expectStatus(t, 499).
				expectMessage(t, "client closed request")
		})
	}

	trafficSources := api.do(http.MethodGet, "/traffic-sources", joao, "").expectStatus(t, http.StatusOK).list(t)

	if len(trafficSources) != 1 || trafficSources[0]["name"] != "A" {
		t.Errorf("traffic sources changed by canceled requests: %v", trafficSources)
	}

	webhooks := api.do(http.MethodGet, "/traffic-sources/"+trafficSourceId+"/webhooks", joao, "").expectStatus(t, http.StatusOK).list(t)

	if len(webhooks) != 1 || webhooks[0]["value"] != "https://example.com/hook" {
		t.Errorf("webhooks changed by canceled requests: %v", webhooks)
	}

	outgoingHosts := api.do(http.MethodGet, "/traffic-sources/"+trafficSourceId+"/outgoing-hosts", joao, "").expectStatus(t, http.StatusOK).list(t)

	if len(outgoingHosts) != 1 || outgoingHosts[0]["value"] != "api.stripe.com" {
		t.Errorf("outgoing hosts changed by canceled requests: %v", outgoingHosts)
	}
}
