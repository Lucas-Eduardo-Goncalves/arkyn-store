package domainRepositories

import (
	"context"

	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/entities"
)

type TrafficSourceRepository interface {
	FindAll(ctx context.Context, tenantId string) ([]*entities.TrafficSource, error)
	FindById(ctx context.Context, tenantId string, trafficSourceId string) (*entities.TrafficSource, error)
	FindByDomain(ctx context.Context, tenantId string, trafficSourceDomain string) (*entities.TrafficSource, error)
	Create(ctx context.Context, trafficSource *entities.TrafficSource) error
	Update(ctx context.Context, trafficSource *entities.TrafficSource) error
	Delete(ctx context.Context, trafficSource *entities.TrafficSource) error
}
