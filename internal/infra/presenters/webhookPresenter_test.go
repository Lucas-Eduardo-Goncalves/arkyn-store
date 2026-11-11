package presenters_test

import (
	"testing"
	"time"

	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/constants"
	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/entities"
	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/infra/presenters"
)

func newWebhookEntity(id string) *entities.Webhook {
	return &entities.Webhook{
		ID:              id,
		Level:           constants.WebhookLevelFatal,
		Type:            constants.WebhookTypeDiscord,
		Value:           "https://discord.com/" + id,
		TrafficSourceId: "ts-1",
		TenantId:        "tenant-1",
		CreatedAt:       time.Date(2024, 1, 1, 12, 0, 0, 0, time.UTC),
		UpdatedAt:       time.Date(2024, 1, 2, 12, 0, 0, 0, time.UTC),
	}
}

func TestWebhookFromEntity_CopiesFields(t *testing.T) {
	entity := newWebhookEntity("wh-1")

	response := presenters.WebhookFromEntity(entity)

	if response.ID != entity.ID || response.Level != entity.Level || response.Type != entity.Type || response.Value != entity.Value {
		t.Errorf("response = %+v, expected fields from %+v", response, entity)
	}

	if !response.CreatedAt.Equal(entity.CreatedAt) || !response.UpdatedAt.Equal(entity.UpdatedAt) {
		t.Errorf("CreatedAt/UpdatedAt = %v/%v, expected %v/%v", response.CreatedAt, response.UpdatedAt, entity.CreatedAt, entity.UpdatedAt)
	}
}

// Neither the tenant nor the parent id are part of the webhook's API shape.
func TestWebhookFromEntity_JSONShape(t *testing.T) {
	response := presenters.WebhookFromEntity(newWebhookEntity("wh-1"))

	assertJSONKeys(t, response, []string{"id", "level", "type", "value", "createdAt", "updatedAt"})
}

func TestWebhooksFromEntities_KeepsOrder(t *testing.T) {
	input := []*entities.Webhook{newWebhookEntity("wh-1"), newWebhookEntity("wh-2")}

	responses := presenters.WebhooksFromEntities(input)

	if len(responses) != 2 || responses[0].ID != "wh-1" || responses[1].ID != "wh-2" {
		t.Errorf("responses = %+v, expected [wh-1, wh-2]", responses)
	}
}

func TestWebhooksFromEntities_EmptySerializesAsArray(t *testing.T) {
	for name, input := range map[string][]*entities.Webhook{
		"nil":   nil,
		"empty": {},
	} {
		t.Run(name, func(t *testing.T) {
			if got := marshal(t, presenters.WebhooksFromEntities(input)); got != "[]" {
				t.Errorf("JSON = %s, expected []", got)
			}
		})
	}
}
