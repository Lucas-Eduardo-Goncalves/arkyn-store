package trafficSourceUseCases

import (
	domainErrors "github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/errors"
	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/repositories"
)

type DeleteUseCase struct {
	trafficSourceRepository repositories.TrafficSourceRepository
}

func NewDeleteUseCase(
	trafficSourceRepository repositories.TrafficSourceRepository,
) *DeleteUseCase {
	return &DeleteUseCase{trafficSourceRepository: trafficSourceRepository}
}

func (t *DeleteUseCase) Handle(userId string, trafficSourceId string) error {
	trafficSource, err := t.trafficSourceRepository.FindById(trafficSourceId)

	if err != nil {
		return err
	}

	if trafficSource == nil {
		return domainErrors.NotFound("Traffic source not found.")
	}

	if trafficSource.UserId != userId {
		return domainErrors.Invalid("You aren't traffic source owner.")
	}

	err = t.trafficSourceRepository.Delete(trafficSource)

	if err != nil {
		return err
	}

	return nil
}
