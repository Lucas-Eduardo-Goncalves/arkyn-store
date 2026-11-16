package routes_test

import (
	"net/http"
	"testing"
)

func TestWebhookAPI_Create(t *testing.T) {
	api := newTestAPI(t)
	trafficSourceId := api.createTrafficSource(joao, "A", "a.com")

	response := api.do(http.MethodPost, "/traffic-sources/"+trafficSourceId+"/webhooks", maria,
		`{"level":"FATAL","type":"DISCORD","value":"https://discord.com/x"}`)
	response.expectStatus(t, http.StatusCreated)

	body := response.object(t)

	expectKeys(t, body, "id", "level", "type", "value", "createdAt", "updatedAt")

	if body["level"] != "FATAL" || body["type"] != "DISCORD" || body["value"] != "https://discord.com/x" {
		t.Errorf("unexpected body: %v", body)
	}
}

func TestWebhookAPI_Create_Rejections(t *testing.T) {
	api := newTestAPI(t)
	trafficSourceId := api.createTrafficSource(joao, "A", "a.com")
	api.createWebhook(joao, trafficSourceId, "INFO", "EMAIL")

	path := "/traffic-sources/" + trafficSourceId + "/webhooks"

	cases := []struct {
		name            string
		token           string
		path            string
		body            string
		expectedStatus  int
		expectedMessage string
	}{
		{"invalid level", joao, path, `{"level":"BANANA","type":"EMAIL","value":"a@b.com"}`, http.StatusBadRequest, "invalid webhook level"},
		{"invalid type", joao, path, `{"level":"INFO","type":"WHATSAPP","value":"a@b.com"}`, http.StatusBadRequest, "invalid webhook type"},
		{"blank value", joao, path, `{"level":"FATAL","type":"EMAIL","value":"   "}`, http.StatusBadRequest, "webhook value is required"},
		{"duplicate level and type", joao, path, `{"level":"INFO","type":"EMAIL","value":"other@b.com"}`, http.StatusConflict, "webhook already exists for this type"},
		{"other organization", pedro, path, `{"level":"FATAL","type":"SMS","value":"+5511999999999"}`, http.StatusNotFound, "traffic source not found"},
		{"traffic source does not exist", joao, "/traffic-sources/does-not-exist/webhooks", `{"level":"FATAL","type":"SMS","value":"+5511999999999"}`, http.StatusNotFound, "traffic source not found"},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			api.do(http.MethodPost, c.path, c.token, c.body).
				expectStatus(t, c.expectedStatus).
				expectMessage(t, c.expectedMessage)
		})
	}

	// Missing required fields are rejected by the request validation.
	api.do(http.MethodPost, path, joao, `{"type":"EMAIL","value":"a@b.com"}`).expectStatus(t, http.StatusBadRequest)

	remaining := api.do(http.MethodGet, path, joao, "").expectStatus(t, http.StatusOK).list(t)

	if len(remaining) != 1 {
		t.Errorf("rejected requests must not create webhooks, got %d", len(remaining))
	}
}

func TestWebhookAPI_List(t *testing.T) {
	api := newTestAPI(t)
	trafficSourceId := api.createTrafficSource(joao, "A", "a.com")
	otherTrafficSourceId := api.createTrafficSource(joao, "B", "b.com")
	path := "/traffic-sources/" + trafficSourceId + "/webhooks"

	empty := api.do(http.MethodGet, path, joao, "").expectStatus(t, http.StatusOK)

	if string(empty.body) != "[]" {
		t.Errorf("empty list body = %s, expected []", empty.body)
	}

	api.createWebhook(joao, trafficSourceId, "INFO", "EMAIL")
	api.createWebhook(joao, trafficSourceId, "FATAL", "SMS")
	api.createWebhook(joao, otherTrafficSourceId, "INFO", "EMAIL")

	list := api.do(http.MethodGet, path, maria, "").expectStatus(t, http.StatusOK).list(t)

	if len(list) != 2 {
		t.Errorf("expected only this traffic source's 2 webhooks, got %d", len(list))
	}

	api.do(http.MethodGet, path, pedro, "").expectStatus(t, http.StatusNotFound)
	api.do(http.MethodGet, "/traffic-sources/does-not-exist/webhooks", joao, "").expectStatus(t, http.StatusNotFound)
}

func TestWebhookAPI_GetById(t *testing.T) {
	api := newTestAPI(t)
	trafficSourceId := api.createTrafficSource(joao, "A", "a.com")
	webhookId := api.createWebhook(joao, trafficSourceId, "INFO", "EMAIL")

	// Reads must answer 200, never 201.
	body := api.do(http.MethodGet, "/webhooks/"+webhookId, maria, "").expectStatus(t, http.StatusOK).object(t)

	if body["id"] != webhookId {
		t.Errorf("expected webhook %s, got %v", webhookId, body)
	}

	api.do(http.MethodGet, "/webhooks/"+webhookId, pedro, "").
		expectStatus(t, http.StatusNotFound).
		expectMessage(t, "webhook not found")
}

func TestWebhookAPI_Update(t *testing.T) {
	api := newTestAPI(t)
	trafficSourceId := api.createTrafficSource(joao, "A", "a.com")
	webhookId := api.createWebhook(joao, trafficSourceId, "INFO", "EMAIL")
	api.createWebhook(joao, trafficSourceId, "WARNING", "EMAIL")
	path := "/webhooks/" + webhookId

	updated := api.do(http.MethodPut, path, maria, `{"level":"FATAL"}`).expectStatus(t, http.StatusOK).object(t)

	if updated["level"] != "FATAL" || updated["type"] != "EMAIL" {
		t.Errorf("unexpected body after update: %v", updated)
	}

	api.do(http.MethodPut, path, joao, `{"level":"BANANA"}`).expectStatus(t, http.StatusBadRequest).expectMessage(t, "invalid webhook level")
	api.do(http.MethodPut, path, joao, `{"value":""}`).expectStatus(t, http.StatusBadRequest)
	api.do(http.MethodPut, path, joao, `{"level":"WARNING"}`).expectStatus(t, http.StatusConflict)
	api.do(http.MethodPut, path, pedro, `{"value":"https://attacker.example"}`).expectStatus(t, http.StatusNotFound)

	current := api.do(http.MethodGet, path, joao, "").expectStatus(t, http.StatusOK).object(t)

	if current["level"] != "FATAL" || current["value"] != "https://example.com/hook" {
		t.Errorf("rejected updates must not change the resource, got %v", current)
	}
}

func TestWebhookAPI_Delete(t *testing.T) {
	api := newTestAPI(t)
	trafficSourceId := api.createTrafficSource(joao, "A", "a.com")
	webhookId := api.createWebhook(joao, trafficSourceId, "INFO", "EMAIL")
	path := "/webhooks/" + webhookId

	api.do(http.MethodDelete, path, pedro, "").expectStatus(t, http.StatusNotFound)
	api.do(http.MethodGet, path, joao, "").expectStatus(t, http.StatusOK)

	deleted := api.do(http.MethodDelete, path, maria, "").expectStatus(t, http.StatusNoContent)

	if len(deleted.body) != 0 {
		t.Errorf("204 must have no body, got %s", deleted.body)
	}

	api.do(http.MethodGet, path, joao, "").expectStatus(t, http.StatusNotFound)
}

func TestWebhookAPI_DeletingTrafficSourceDeletesItsWebhooks(t *testing.T) {
	api := newTestAPI(t)
	trafficSourceId := api.createTrafficSource(joao, "A", "a.com")
	webhookId := api.createWebhook(joao, trafficSourceId, "INFO", "EMAIL")

	api.do(http.MethodDelete, "/traffic-sources/"+trafficSourceId, joao, "").expectStatus(t, http.StatusNoContent)
	api.do(http.MethodGet, "/webhooks/"+webhookId, joao, "").expectStatus(t, http.StatusNotFound)
}

func TestWebhookAPI_UnsupportedMethod(t *testing.T) {
	api := newTestAPI(t)

	api.do(http.MethodPost, "/webhooks/wh-1", joao, `{}`).expectStatus(t, http.StatusMethodNotAllowed)
}

func TestWebhookAPI_CanceledRequestChangesNothing(t *testing.T) {
	api := newTestAPI(t)
	trafficSourceId := api.createTrafficSource(joao, "A", "a.com")
	webhookId := api.createWebhook(joao, trafficSourceId, "INFO", "EMAIL")

	api.expectCanceled(t, []canceledRequest{
		{"create", http.MethodPost, "/traffic-sources/" + trafficSourceId + "/webhooks", `{"level":"FATAL","type":"SMS","value":"+5511999999999"}`},
		{"update", http.MethodPut, "/webhooks/" + webhookId, `{"value":"https://changed.example"}`},
		{"delete", http.MethodDelete, "/webhooks/" + webhookId, ""},
		{"list", http.MethodGet, "/traffic-sources/" + trafficSourceId + "/webhooks", ""},
		{"get", http.MethodGet, "/webhooks/" + webhookId, ""},
	})

	webhooks := api.do(http.MethodGet, "/traffic-sources/"+trafficSourceId+"/webhooks", joao, "").expectStatus(t, http.StatusOK).list(t)

	if len(webhooks) != 1 || webhooks[0]["value"] != "https://example.com/hook" {
		t.Errorf("webhooks changed by canceled requests: %v", webhooks)
	}
}
