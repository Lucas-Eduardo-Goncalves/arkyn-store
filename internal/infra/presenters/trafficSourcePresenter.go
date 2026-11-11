package presenters

import (
	"time"

	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/entities"
)

type TrafficSourceResponse struct {
	ID            string    `json:"id"`
	Name          string    `json:"name"`
	CreatedAt     time.Time `json:"createdAt"`
	UpdatedAt     time.Time `json:"updatedAt"`
	TrafficDomain string    `json:"trafficDomain"`
}

func TrafficSourceFromEntity(trafficSource *entities.TrafficSource) *TrafficSourceResponse {
	return &TrafficSourceResponse{
		ID:            trafficSource.ID,
		Name:          trafficSource.Name,
		CreatedAt:     trafficSource.CreatedAt,
		UpdatedAt:     trafficSource.UpdatedAt,
		TrafficDomain: trafficSource.TrafficDomain,
	}
}

func TrafficSourcesFromEntities(trafficSources []*entities.TrafficSource) []*TrafficSourceResponse {
	responses := make([]*TrafficSourceResponse, 0, len(trafficSources))

	for _, trafficSource := range trafficSources {
		responses = append(responses, TrafficSourceFromEntity(trafficSource))
	}

	return responses
}
