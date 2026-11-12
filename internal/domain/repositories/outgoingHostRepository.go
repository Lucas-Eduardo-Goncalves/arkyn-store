package domainRepositories

import (
	"context"

	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/entities"
)

type OutgoingHostRepository interface {
	FindAll(ctx context.Context, tenantId string, trafficSourceId string) ([]*entities.OutgoingHost, error)
	FindById(ctx context.Context, tenantId string, outgoingHostId string) (*entities.OutgoingHost, error)
	FindByValue(ctx context.Context, tenantId string, trafficSourceId string, value string) (*entities.OutgoingHost, error)
	Create(ctx context.Context, outgoingHost *entities.OutgoingHost) error
	Delete(ctx context.Context, outgoingHost *entities.OutgoingHost) error
}
