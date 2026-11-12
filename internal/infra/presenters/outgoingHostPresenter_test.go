package presenters_test

import (
	"testing"
	"time"

	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/constants"
	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/entities"
	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/infra/presenters"
)

func newOutgoingHostEntity(id string) *entities.OutgoingHost {
	return &entities.OutgoingHost{
		ID:              id,
		Value:           id + ".example.com",
		Protocol:        constants.OutgoingHostProtocolHttps,
		TrafficSourceId: "ts-1",
		TenantId:        "tenant-1",
		CreatedAt:       time.Date(2024, 1, 1, 12, 0, 0, 0, time.UTC),
	}
}

func TestOutgoingHostFromEntity_CopiesFields(t *testing.T) {
	entity := newOutgoingHostEntity("oh-1")

	response := presenters.OutgoingHostFromEntity(entity)

	if response.ID != entity.ID || response.Value != entity.Value || response.Protocol != entity.Protocol {
		t.Errorf("response = %+v, expected fields from %+v", response, entity)
	}

	if !response.CreatedAt.Equal(entity.CreatedAt) {
		t.Errorf("CreatedAt = %v, expected %v", response.CreatedAt, entity.CreatedAt)
	}
}

// Neither the tenant nor the parent id are part of the outgoing host's API shape.
func TestOutgoingHostFromEntity_JSONShape(t *testing.T) {
	response := presenters.OutgoingHostFromEntity(newOutgoingHostEntity("oh-1"))

	assertJSONKeys(t, response, []string{"id", "value", "protocol", "createdAt"})
}

func TestOutgoingHostsFromEntities_KeepsOrder(t *testing.T) {
	input := []*entities.OutgoingHost{newOutgoingHostEntity("oh-1"), newOutgoingHostEntity("oh-2")}

	responses := presenters.OutgoingHostsFromEntities(input)

	if len(responses) != 2 || responses[0].ID != "oh-1" || responses[1].ID != "oh-2" {
		t.Errorf("responses = %+v, expected [oh-1, oh-2]", responses)
	}
}

func TestOutgoingHostsFromEntities_EmptySerializesAsArray(t *testing.T) {
	for name, input := range map[string][]*entities.OutgoingHost{
		"nil":   nil,
		"empty": {},
	} {
		t.Run(name, func(t *testing.T) {
			if got := marshal(t, presenters.OutgoingHostsFromEntities(input)); got != "[]" {
				t.Errorf("JSON = %s, expected []", got)
			}
		})
	}
}
