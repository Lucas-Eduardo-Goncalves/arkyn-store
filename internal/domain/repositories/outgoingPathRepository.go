package domainRepositories

import (
	"context"

	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/entities"
)

type OutgoingPathRepository interface {
	FindAll(ctx context.Context, tenantId string, outgoingHostId string) ([]*entities.OutgoingPath, error)
	FindById(ctx context.Context, tenantId string, outgoingPathId string) (*entities.OutgoingPath, error)
	FindByValue(ctx context.Context, tenantId string, outgoingHostId string, value string) (*entities.OutgoingPath, error)
	Create(ctx context.Context, outgoingPath *entities.OutgoingPath) error
	Delete(ctx context.Context, outgoingPath *entities.OutgoingPath) error
}
