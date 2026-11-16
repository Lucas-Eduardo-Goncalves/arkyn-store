package presenters_test

import (
	"testing"
	"time"

	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/entities"
	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/infra/presenters"
)

func newOutgoingPathEntity(id string) *entities.OutgoingPath {
	return &entities.OutgoingPath{
		ID:             id,
		Value:          "/v1/" + id,
		OutgoingHostId: "oh-1",
		TenantId:       "tenant-1",
		CreatedAt:      time.Date(2024, 1, 1, 12, 0, 0, 0, time.UTC),
	}
}

func TestOutgoingPathFromEntity_CopiesFields(t *testing.T) {
	entity := newOutgoingPathEntity("op-1")

	response := presenters.OutgoingPathFromEntity(entity)

	if response.ID != entity.ID || response.Value != entity.Value {
		t.Errorf("response = %+v, expected fields from %+v", response, entity)
	}

	if !response.CreatedAt.Equal(entity.CreatedAt) {
		t.Errorf("CreatedAt = %v, expected %v", response.CreatedAt, entity.CreatedAt)
	}
}

// Neither the tenant nor the parent id are part of the outgoing path's API shape.
func TestOutgoingPathFromEntity_JSONShape(t *testing.T) {
	response := presenters.OutgoingPathFromEntity(newOutgoingPathEntity("op-1"))

	assertJSONKeys(t, response, []string{"id", "value", "createdAt"})
}

func TestOutgoingPathsFromEntities_KeepsOrder(t *testing.T) {
	input := []*entities.OutgoingPath{newOutgoingPathEntity("op-1"), newOutgoingPathEntity("op-2")}

	responses := presenters.OutgoingPathsFromEntities(input)

	if len(responses) != 2 || responses[0].ID != "op-1" || responses[1].ID != "op-2" {
		t.Errorf("responses = %+v, expected [op-1, op-2]", responses)
	}
}

func TestOutgoingPathsFromEntities_EmptySerializesAsArray(t *testing.T) {
	for name, input := range map[string][]*entities.OutgoingPath{
		"nil":   nil,
		"empty": {},
	} {
		t.Run(name, func(t *testing.T) {
			if got := marshal(t, presenters.OutgoingPathsFromEntities(input)); got != "[]" {
				t.Errorf("JSON = %s, expected []", got)
			}
		})
	}
}
