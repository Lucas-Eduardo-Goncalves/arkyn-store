package domainRepositories

import "github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/entities"

type TrafficSourceRepository interface {
	FindAll(tenantId string) ([]*entities.TrafficSource, error)
	FindById(tenantId string, trafficSourceId string) (*entities.TrafficSource, error)
	FindByDomain(tenantId string, trafficSourceDomain string) (*entities.TrafficSource, error)
	Create(trafficSource *entities.TrafficSource) error
	Update(trafficSource *entities.TrafficSource) error
	Delete(trafficSource *entities.TrafficSource) error
}
