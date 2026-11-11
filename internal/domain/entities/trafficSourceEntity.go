package entities

import (
	"time"

	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/providers"
)

type TrafficSource struct {
	ID            string
	Name          string
	CreatedAt     time.Time
	UpdatedAt     time.Time
	TrafficDomain string
	TenantId      string
}

type RestoreTrafficSourceInput struct {
	ID            string
	Name          string
	CreatedAt     time.Time
	UpdatedAt     time.Time
	TrafficDomain string
	TenantId      string
}

type NewTrafficSourceInput struct {
	Name          string
	TenantId      string
	TrafficDomain string
}

type UpdateTrafficSourceInput struct {
	Name          *string
	TrafficDomain *string
}

func NewTrafficSource(
	input *NewTrafficSourceInput,
	uuidGenerator providers.UuidGenerator,
	dateGenerator providers.DateGenerator,
) *TrafficSource {
	uuid := uuidGenerator.Generate()
	date := dateGenerator.Now()

	return &TrafficSource{
		ID:            uuid,
		Name:          input.Name,
		CreatedAt:     date,
		UpdatedAt:     date,
		TrafficDomain: input.TrafficDomain,
		TenantId:      input.TenantId,
	}
}

func RestoreTrafficSource(input *RestoreTrafficSourceInput) *TrafficSource {
	return &TrafficSource{
		ID:            input.ID,
		Name:          input.Name,
		CreatedAt:     input.CreatedAt,
		UpdatedAt:     input.UpdatedAt,
		TrafficDomain: input.TrafficDomain,
		TenantId:      input.TenantId,
	}
}

func (t *TrafficSource) Update(
	input *UpdateTrafficSourceInput,
	dateGenerator providers.DateGenerator,
) {
	date := dateGenerator.Now()

	if input.Name != nil {
		t.Name = *input.Name
		t.UpdatedAt = date
	}

	if input.TrafficDomain != nil {
		t.TrafficDomain = *input.TrafficDomain
		t.UpdatedAt = date
	}

}
