package trafficSourceUseCases_test

import "github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/entities"

type fakeTrafficSourceRepository struct {
	data map[string]*entities.TrafficSource

	forcedFindAllErr      error
	forcedFindByIdErr     error
	forcedFindByDomainErr error
	forcedCreateErr       error
	forcedUpdateErr       error
}

func newFakeTrafficSourceRepository() *fakeTrafficSourceRepository {
	return &fakeTrafficSourceRepository{data: make(map[string]*entities.TrafficSource)}
}

func (f *fakeTrafficSourceRepository) FindAll(userId string) ([]*entities.TrafficSource, error) {
	if f.forcedFindAllErr != nil {
		return nil, f.forcedFindAllErr
	}

	var result []*entities.TrafficSource

	for _, trafficSource := range f.data {
		if trafficSource.UserId == userId {
			result = append(result, trafficSource)
		}
	}

	return result, nil
}

func (f *fakeTrafficSourceRepository) FindById(trafficSourceId string) (*entities.TrafficSource, error) {
	if f.forcedFindByIdErr != nil {
		return nil, f.forcedFindByIdErr
	}

	trafficSource, ok := f.data[trafficSourceId]

	if !ok {
		return nil, nil
	}

	return trafficSource, nil
}

func (f *fakeTrafficSourceRepository) FindByDomain(userId string, trafficSourceDomain string) (*entities.TrafficSource, error) {
	if f.forcedFindByDomainErr != nil {
		return nil, f.forcedFindByDomainErr
	}

	for _, trafficSource := range f.data {
		if trafficSource.UserId == userId && trafficSource.TrafficDomain == trafficSourceDomain {
			return trafficSource, nil
		}
	}

	return nil, nil
}

func (f *fakeTrafficSourceRepository) Create(trafficSource *entities.TrafficSource) (*entities.TrafficSource, error) {
	if f.forcedCreateErr != nil {
		return nil, f.forcedCreateErr
	}

	f.data[trafficSource.ID] = trafficSource
	return trafficSource, nil
}

func (f *fakeTrafficSourceRepository) Update(trafficSource *entities.TrafficSource) (*entities.TrafficSource, error) {
	if f.forcedUpdateErr != nil {
		return nil, f.forcedUpdateErr
	}

	f.data[trafficSource.ID] = trafficSource
	return trafficSource, nil
}

func (f *fakeTrafficSourceRepository) Delete(trafficSource *entities.TrafficSource) error {
	delete(f.data, trafficSource.ID)
	return nil
}
