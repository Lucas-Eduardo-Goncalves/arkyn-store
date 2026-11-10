package trafficSourceUseCases

import (
	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/entities"
	domainRepositories "github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/repositories"
)

type ListUseCase struct {
	trafficSourceRepository domainRepositories.TrafficSourceRepository
}

func NewListUseCase(trafficSourceRepository domainRepositories.TrafficSourceRepository) *ListUseCase {
	return &ListUseCase{trafficSourceRepository: trafficSourceRepository}
}

func (u *ListUseCase) Handle(tenantId string) ([]*entities.TrafficSource, error) {
	trafficSources, err := u.trafficSourceRepository.FindAll(tenantId)

	if err != nil {
		return nil, err
	}

	return trafficSources, nil
}
