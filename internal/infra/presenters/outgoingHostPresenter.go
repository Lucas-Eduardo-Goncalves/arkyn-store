package presenters

import (
	"time"

	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/constants"
	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/entities"
)

type OutgoingHostResponse struct {
	ID        string                         `json:"id"`
	Value     string                         `json:"value"`
	Protocol  constants.OutgoingHostProtocol `json:"protocol"`
	CreatedAt time.Time                      `json:"createdAt"`
}

func OutgoingHostFromEntity(outgoingHost *entities.OutgoingHost) *OutgoingHostResponse {
	return &OutgoingHostResponse{
		ID:        outgoingHost.ID,
		Value:     outgoingHost.Value,
		Protocol:  outgoingHost.Protocol,
		CreatedAt: outgoingHost.CreatedAt,
	}
}

func OutgoingHostsFromEntities(outgoingHosts []*entities.OutgoingHost) []*OutgoingHostResponse {
	responses := make([]*OutgoingHostResponse, 0, len(outgoingHosts))

	for _, outgoingHost := range outgoingHosts {
		responses = append(responses, OutgoingHostFromEntity(outgoingHost))
	}

	return responses
}
