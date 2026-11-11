package presenters_test

import (
	"testing"
	"time"

	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/entities"
	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/infra/presenters"
)

func newTrafficSourceEntity(id string) *entities.TrafficSource {
	return &entities.TrafficSource{
		ID:            id,
		Name:          "Traffic source " + id,
		TrafficDomain: id + ".com",
		TenantId:      "tenant-1",
		CreatedAt:     time.Date(2024, 1, 1, 12, 0, 0, 0, time.UTC),
		UpdatedAt:     time.Date(2024, 1, 2, 12, 0, 0, 0, time.UTC),
	}
}

func TestTrafficSourceFromEntity_CopiesFields(t *testing.T) {
	entity := newTrafficSourceEntity("ts-1")

	response := presenters.TrafficSourceFromEntity(entity)

	if response.ID != entity.ID || response.Name != entity.Name || response.TrafficDomain != entity.TrafficDomain {
		t.Errorf("response = %+v, expected fields from %+v", response, entity)
	}

	if !response.CreatedAt.Equal(entity.CreatedAt) || !response.UpdatedAt.Equal(entity.UpdatedAt) {
		t.Errorf("CreatedAt/UpdatedAt = %v/%v, expected %v/%v", response.CreatedAt, response.UpdatedAt, entity.CreatedAt, entity.UpdatedAt)
	}
}

// The tenant is an internal isolation boundary and must never reach the API.
func TestTrafficSourceFromEntity_JSONShape(t *testing.T) {
	response := presenters.TrafficSourceFromEntity(newTrafficSourceEntity("ts-1"))

	assertJSONKeys(t, response, []string{"id", "name", "trafficDomain", "createdAt", "updatedAt"})
}

func TestTrafficSourcesFromEntities_KeepsOrder(t *testing.T) {
	input := []*entities.TrafficSource{newTrafficSourceEntity("ts-1"), newTrafficSourceEntity("ts-2")}

	responses := presenters.TrafficSourcesFromEntities(input)

	if len(responses) != 2 || responses[0].ID != "ts-1" || responses[1].ID != "ts-2" {
		t.Errorf("responses = %+v, expected [ts-1, ts-2]", responses)
	}
}

// A nil slice would serialize as "null", which breaks clients that iterate
// over the list. The presenter must always produce "[]".
func TestTrafficSourcesFromEntities_EmptySerializesAsArray(t *testing.T) {
	for name, input := range map[string][]*entities.TrafficSource{
		"nil":   nil,
		"empty": {},
	} {
		t.Run(name, func(t *testing.T) {
			if got := marshal(t, presenters.TrafficSourcesFromEntities(input)); got != "[]" {
				t.Errorf("JSON = %s, expected []", got)
			}
		})
	}
}
