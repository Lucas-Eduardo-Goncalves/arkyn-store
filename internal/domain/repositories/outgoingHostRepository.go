package domainRepositories

import (
	"context"

	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/constants"
	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/entities"
)

type OutgoingHostRepository interface {
	FindAll(ctx context.Context, tenantId string, trafficSourceId string) ([]*entities.OutgoingHost, error)
	FindById(ctx context.Context, tenantId string, outgoingHostId string) (*entities.OutgoingHost, error)
	// FindByProtocolAndValue looks a host up by its identity within a traffic
	// source: HTTP and HTTPS instances of the same value are different hosts.
	FindByProtocolAndValue(ctx context.Context, tenantId string, trafficSourceId string, protocol constants.OutgoingHostProtocol, value string) (*entities.OutgoingHost, error)
	Create(ctx context.Context, outgoingHost *entities.OutgoingHost) error
	Delete(ctx context.Context, outgoingHost *entities.OutgoingHost) error
}
