package entities

import (
	"net/url"
	"strings"
	"time"

	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/constants"
	domainErrors "github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/errors"
	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/providers"
)

type OutgoingHost struct {
	ID              string
	Value           string
	Protocol        constants.OutgoingHostProtocol
	TrafficSourceId string
	TenantId        string
	CreatedAt       time.Time
}

type RestoreOutgoingHostInput struct {
	ID              string
	Value           string
	Protocol        constants.OutgoingHostProtocol
	TrafficSourceId string
	TenantId        string
	CreatedAt       time.Time
}

type NewOutgoingHostInput struct {
	Value           string
	Protocol        constants.OutgoingHostProtocol
	TrafficSourceId string
	TenantId        string
}

func NewOutgoingHost(
	input *NewOutgoingHostInput,
	uuidGenerator providers.UuidGenerator,
	dateGenerator providers.DateGenerator,
) (*OutgoingHost, error) {
	value, err := NormalizeOutgoingHostValue(input.Value)

	if err != nil {
		return nil, err
	}

	if !input.Protocol.IsValid() {
		return nil, domainErrors.Invalid("invalid outgoing host protocol")
	}

	if strings.TrimSpace(input.Value) == "" {
		return nil, domainErrors.Invalid("outgoing host value is required")
	}

	uuid := uuidGenerator.Generate()
	date := dateGenerator.Now()

	return &OutgoingHost{
		ID:              uuid,
		Value:           value,
		Protocol:        input.Protocol,
		TrafficSourceId: input.TrafficSourceId,
		TenantId:        input.TenantId,
		CreatedAt:       date,
	}, nil
}

func RestoreOutgoingHost(input *RestoreOutgoingHostInput) *OutgoingHost {
	return &OutgoingHost{
		ID:              input.ID,
		Value:           input.Value,
		Protocol:        input.Protocol,
		TrafficSourceId: input.TrafficSourceId,
		TenantId:        input.TenantId,
		CreatedAt:       input.CreatedAt,
	}
}

func NormalizeOutgoingHostValue(raw string) (string, error) {
	value := strings.ToLower(strings.TrimSpace(raw))

	if strings.Contains(value, "://") {
		return "", domainErrors.Invalid("outgoing host must not include the protocol, send it in the protocol field")
	}

	parsed, err := url.Parse("//" + value)

	if err != nil || parsed.Hostname() == "" || parsed.Path != "" || parsed.RawQuery != "" || parsed.Fragment != "" {
		return "", domainErrors.Invalid("invalid outgoing host")
	}

	return parsed.Host, nil
}
