package trafficSourceUseCases

import (
	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/entities"
	domainErrors "github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/errors"
	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/providers"
	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/repositories"
)

type UpdateUseCase struct {
	trafficSourceRepository repositories.TrafficSourceRepository
	dateGenerator           providers.DateGenerator
}

type UpdateInput struct {
	Name            *string
	TrafficDomain   *string
	UserId          string
	TrafficSourceId string
}

func NewUpdateUseCase(
	trafficSourceRepository repositories.TrafficSourceRepository,
	dateGenerator providers.DateGenerator,
) *UpdateUseCase {
	return &UpdateUseCase{
		trafficSourceRepository: trafficSourceRepository,
		dateGenerator:           dateGenerator,
	}
}

func (t *UpdateUseCase) Handle(input *UpdateInput) (*entities.TrafficSource, error) {
	trafficSource, err := t.trafficSourceRepository.FindById(input.TrafficSourceId)

	if err != nil {
		return nil, err
	}

	if trafficSource == nil {
		return nil, domainErrors.NotFound("This traffic source don't exists.")
	}

	if trafficSource.UserId != input.UserId {
		return nil, domainErrors.Invalid("You aren't traffic source owner.")
	}

	if input.TrafficDomain != nil && *input.TrafficDomain != trafficSource.TrafficDomain {
		existingByDomain, err := t.trafficSourceRepository.FindByDomain(input.UserId, *input.TrafficDomain)

		if err != nil {
			return nil, err
		}

		if existingByDomain != nil {
			return nil, domainErrors.AlreadyExists("There is already a traffic source for this domain.")
		}
	}

	trafficSource.Update(
		&entities.UpdateTrafficSourceInput{Name: input.Name, TrafficDomain: input.TrafficDomain},
		t.dateGenerator,
	)

	_, err = t.trafficSourceRepository.Update(trafficSource)

	if err != nil {
		return nil, err
	}

	return trafficSource, nil
}
