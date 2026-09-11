package trafficSourceRepositories

import (
	"sync"

	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/entities"
)

type InMemoryRepository struct {
	mu   sync.Mutex
	data map[string]*entities.TrafficSource
}

func NewInMemoryRepository() *InMemoryRepository {
	return &InMemoryRepository{data: make(map[string]*entities.TrafficSource)}
}

func (r *InMemoryRepository) FindAll(userId string) ([]*entities.TrafficSource, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	trafficSources := []*entities.TrafficSource{}
	for _, trafficSource := range r.data {
		if trafficSource.UserId == userId {
			trafficSources = append(trafficSources, trafficSource)
		}
	}

	return trafficSources, nil
}

func (r *InMemoryRepository) FindById(trafficSourceId string) (*entities.TrafficSource, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	trafficSource, ok := r.data[trafficSourceId]

	if !ok {
		return nil, nil
	}

	return trafficSource, nil
}

func (r *InMemoryRepository) FindByDomain(userId string, trafficSourceDomain string) (*entities.TrafficSource, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	for _, trafficSource := range r.data {
		if trafficSource.UserId == userId && trafficSource.TrafficDomain == trafficSourceDomain {
			return trafficSource, nil
		}
	}

	return nil, nil
}

func (r *InMemoryRepository) Create(trafficSource *entities.TrafficSource) (*entities.TrafficSource, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.data[trafficSource.ID] = trafficSource
	return trafficSource, nil
}

func (r *InMemoryRepository) Update(trafficSource *entities.TrafficSource) (*entities.TrafficSource, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.data[trafficSource.ID] = trafficSource
	return trafficSource, nil
}

func (r *InMemoryRepository) Delete(trafficSource *entities.TrafficSource) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	delete(r.data, trafficSource.ID)
	return nil
}
