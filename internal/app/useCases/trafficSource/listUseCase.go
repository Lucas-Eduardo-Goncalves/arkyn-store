package trafficSourceUseCases

import (
	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/entities"
	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/repositories"
)

type ListUseCase struct {
	trafficSourceRepository repositories.TrafficSourceRepository
}

func NewListUseCase(trafficSourceRepository repositories.TrafficSourceRepository) *ListUseCase {
	return &ListUseCase{trafficSourceRepository: trafficSourceRepository}
}

func (t *ListUseCase) Handle(userId string) ([]*entities.TrafficSource, error) {
	trafficSources, err := t.trafficSourceRepository.FindAll(userId)

	if err != nil {
		return nil, err
	}

	return trafficSources, nil
}
