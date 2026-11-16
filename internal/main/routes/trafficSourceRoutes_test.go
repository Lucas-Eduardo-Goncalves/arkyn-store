package routes_test

import (
	"net/http"
	"testing"
)

// Every route sits behind the auth middleware.
func TestAPI_EveryRouteRequiresAuthentication(t *testing.T) {
	api := newTestAPI(t)

	routes := []struct{ method, path string }{
		{http.MethodGet, "/traffic-sources"},
		{http.MethodPost, "/traffic-sources"},
		{http.MethodGet, "/traffic-sources/ts-1"},
		{http.MethodPut, "/traffic-sources/ts-1"},
		{http.MethodDelete, "/traffic-sources/ts-1"},
		{http.MethodGet, "/traffic-sources/ts-1/webhooks"},
		{http.MethodPost, "/traffic-sources/ts-1/webhooks"},
		{http.MethodGet, "/webhooks/wh-1"},
		{http.MethodPut, "/webhooks/wh-1"},
		{http.MethodDelete, "/webhooks/wh-1"},
		{http.MethodGet, "/traffic-sources/ts-1/outgoing-hosts"},
		{http.MethodPost, "/traffic-sources/ts-1/outgoing-hosts"},
		{http.MethodGet, "/outgoing-hosts/oh-1"},
		{http.MethodDelete, "/outgoing-hosts/oh-1"},
		{http.MethodGet, "/outgoing-hosts/oh-1/outgoing-paths"},
		{http.MethodPost, "/outgoing-hosts/oh-1/outgoing-paths"},
		{http.MethodGet, "/outgoing-paths/op-1"},
		{http.MethodDelete, "/outgoing-paths/op-1"},
	}

	tokens := map[string]string{
		"no header":            "",
		"token without tenant": "joao:",
	}

	for _, route := range routes {
		for name, token := range tokens {
			t.Run(route.method+" "+route.path+" "+name, func(t *testing.T) {
				api.do(route.method, route.path, token, "").expectStatus(t, http.StatusUnauthorized)
			})
		}
	}
}

func TestTrafficSourceAPI_Create(t *testing.T) {
	api := newTestAPI(t)

	response := api.do(http.MethodPost, "/traffic-sources", joao, `{"name":"Loja X","trafficDomain":"lojax.com"}`)
	response.expectStatus(t, http.StatusCreated)

	if contentType := response.header.Get("Content-Type"); contentType != "application/json" {
		t.Errorf("Content-Type = %q, expected application/json", contentType)
	}

	body := response.object(t)

	expectKeys(t, body, "id", "name", "trafficDomain", "createdAt", "updatedAt")

	if body["name"] != "Loja X" || body["trafficDomain"] != "lojax.com" || body["id"] == "" {
		t.Errorf("unexpected body: %v", body)
	}
}

func TestTrafficSourceAPI_Create_InvalidBody(t *testing.T) {
	api := newTestAPI(t)

	cases := map[string]string{
		"malformed json": `{"name":`,
		"unknown field":  `{"name":"X","trafficDomain":"x.com","tenantId":"loja-y"}`,
		"missing name":   `{"trafficDomain":"x.com"}`,
		"missing domain": `{"name":"X"}`,
	}

	for name, body := range cases {
		t.Run(name, func(t *testing.T) {
			api.do(http.MethodPost, "/traffic-sources", joao, body).expectStatus(t, http.StatusBadRequest)
		})
	}
}

func TestTrafficSourceAPI_Create_DomainUniquenessIsPerTenant(t *testing.T) {
	api := newTestAPI(t)

	api.createTrafficSource(joao, "Loja X", "shared.com")

	// Same organization (different user): conflict.
	api.do(http.MethodPost, "/traffic-sources", maria, `{"name":"Dup","trafficDomain":"shared.com"}`).
		expectStatus(t, http.StatusConflict).
		expectMessage(t, "there is already a traffic source for this domain")

	// Another organization: allowed.
	api.do(http.MethodPost, "/traffic-sources", pedro, `{"name":"Loja Y","trafficDomain":"shared.com"}`).
		expectStatus(t, http.StatusCreated)
}

func TestTrafficSourceAPI_List(t *testing.T) {
	api := newTestAPI(t)

	empty := api.do(http.MethodGet, "/traffic-sources", joao, "").expectStatus(t, http.StatusOK)

	if string(empty.body) != "[]" {
		t.Errorf("empty list body = %s, expected []", empty.body)
	}

	api.createTrafficSource(joao, "A", "a.com")
	api.createTrafficSource(maria, "B", "b.com")
	api.createTrafficSource(pedro, "C", "c.com")

	sameOrganization := api.do(http.MethodGet, "/traffic-sources", maria, "").expectStatus(t, http.StatusOK).list(t)

	if len(sameOrganization) != 2 {
		t.Errorf("loja-x should see its 2 traffic sources, got %d", len(sameOrganization))
	}

	otherOrganization := api.do(http.MethodGet, "/traffic-sources", pedro, "").expectStatus(t, http.StatusOK).list(t)

	if len(otherOrganization) != 1 || otherOrganization[0]["name"] != "C" {
		t.Errorf("loja-y should see only its own traffic source, got %v", otherOrganization)
	}
}

func TestTrafficSourceAPI_GetById(t *testing.T) {
	api := newTestAPI(t)

	api.createTrafficSource(joao, "A", "a.com")
	id := api.createTrafficSource(joao, "B", "b.com")

	body := api.do(http.MethodGet, "/traffic-sources/"+id, maria, "").expectStatus(t, http.StatusOK).object(t)

	if body["id"] != id || body["name"] != "B" {
		t.Errorf("expected traffic source B, got %v", body)
	}

	api.do(http.MethodGet, "/traffic-sources/"+id, pedro, "").
		expectStatus(t, http.StatusNotFound).
		expectMessage(t, "traffic source not found")

	api.do(http.MethodGet, "/traffic-sources/does-not-exist", joao, "").expectStatus(t, http.StatusNotFound)
}

func TestTrafficSourceAPI_Update(t *testing.T) {
	api := newTestAPI(t)

	id := api.createTrafficSource(joao, "Old", "old.com")
	api.createTrafficSource(joao, "Taken", "taken.com")

	updated := api.do(http.MethodPut, "/traffic-sources/"+id, maria, `{"name":"New"}`).expectStatus(t, http.StatusOK).object(t)

	if updated["name"] != "New" || updated["trafficDomain"] != "old.com" {
		t.Errorf("unexpected body after update: %v", updated)
	}

	api.do(http.MethodPut, "/traffic-sources/"+id, pedro, `{"name":"Hacked"}`).expectStatus(t, http.StatusNotFound)
	api.do(http.MethodPut, "/traffic-sources/"+id, joao, `{"name":""}`).expectStatus(t, http.StatusBadRequest)
	api.do(http.MethodPut, "/traffic-sources/"+id, joao, `{"trafficDomain":"taken.com"}`).expectStatus(t, http.StatusConflict)

	current := api.do(http.MethodGet, "/traffic-sources/"+id, joao, "").expectStatus(t, http.StatusOK).object(t)

	if current["name"] != "New" || current["trafficDomain"] != "old.com" {
		t.Errorf("rejected updates must not change the resource, got %v", current)
	}
}

func TestTrafficSourceAPI_Delete(t *testing.T) {
	api := newTestAPI(t)

	id := api.createTrafficSource(joao, "A", "a.com")

	api.do(http.MethodDelete, "/traffic-sources/"+id, pedro, "").expectStatus(t, http.StatusNotFound)
	api.do(http.MethodGet, "/traffic-sources/"+id, joao, "").expectStatus(t, http.StatusOK)

	deleted := api.do(http.MethodDelete, "/traffic-sources/"+id, maria, "").expectStatus(t, http.StatusNoContent)

	if len(deleted.body) != 0 {
		t.Errorf("204 must have no body, got %s", deleted.body)
	}

	api.do(http.MethodGet, "/traffic-sources/"+id, joao, "").expectStatus(t, http.StatusNotFound)
	api.do(http.MethodDelete, "/traffic-sources/"+id, joao, "").expectStatus(t, http.StatusNotFound)
}

func TestTrafficSourceAPI_CanceledRequestChangesNothing(t *testing.T) {
	api := newTestAPI(t)
	trafficSourceId := api.createTrafficSource(joao, "A", "a.com")

	api.expectCanceled(t, []canceledRequest{
		{"create", http.MethodPost, "/traffic-sources", `{"name":"B","trafficDomain":"b.com"}`},
		{"update", http.MethodPut, "/traffic-sources/" + trafficSourceId, `{"name":"Changed"}`},
		{"delete", http.MethodDelete, "/traffic-sources/" + trafficSourceId, ""},
		{"list", http.MethodGet, "/traffic-sources", ""},
		{"get", http.MethodGet, "/traffic-sources/" + trafficSourceId, ""},
	})

	trafficSources := api.do(http.MethodGet, "/traffic-sources", joao, "").expectStatus(t, http.StatusOK).list(t)

	if len(trafficSources) != 1 || trafficSources[0]["name"] != "A" {
		t.Errorf("traffic sources changed by canceled requests: %v", trafficSources)
	}
}
