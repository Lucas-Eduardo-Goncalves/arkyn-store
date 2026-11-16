package presenters

import (
	"time"

	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/entities"
)

type OutgoingPath struct {
	ID        string    `json:"id"`
	Value     string    `json:"value"`
	CreatedAt time.Time `json:"createdAt"`
}

func OutgoingPathFromEntity(outgoingPath *entities.OutgoingPath) *OutgoingPath {
	return &OutgoingPath{
		ID:        outgoingPath.ID,
		Value:     outgoingPath.Value,
		CreatedAt: outgoingPath.CreatedAt,
	}
}

func OutgoingPathsFromEntities(outgoingPaths []*entities.OutgoingPath) []*OutgoingPath {
	responses := make([]*OutgoingPath, 0, len(outgoingPaths))

	for _, outgoingPath := range outgoingPaths {
		responses = append(responses, OutgoingPathFromEntity(outgoingPath))
	}

	return responses
}
