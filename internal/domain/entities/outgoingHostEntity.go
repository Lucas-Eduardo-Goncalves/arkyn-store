package entities

import (
	"net/url"
	"strings"
	"time"

	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/constants"
	domainErrors "github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/errors"
	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/providers"
)

// OutgoingHost is an external host a traffic source calls.
//
// Its identity is (traffic source, protocol, value): the same host reached
// over HTTP and over HTTPS is two distinct OutgoingHosts, each stored once.
// For example, http://api.stripe.com and https://api.stripe.com are two
// instances that share the value "api.stripe.com".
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

// OutgoingHostAlreadyExists is the single error for a duplicate
// (traffic source, protocol, value), whether the use case's check or the
// database's unique index catches it.
func OutgoingHostAlreadyExists() error {
	return domainErrors.AlreadyExists("there is already an outgoing host for this protocol and value")
}

// NormalizeOutgoingHostValue is the single entry point for host values: the
// use case calls it before looking for duplicates, and NewOutgoingHost calls
// it before creating the entity, so every rule here applies to both paths.
func NormalizeOutgoingHostValue(raw string) (string, error) {
	value := strings.ToLower(strings.TrimSpace(raw))

	if value == "" {
		return "", domainErrors.Invalid("outgoing host value is required")
	}

	if strings.Contains(value, "://") {
		return "", domainErrors.Invalid("outgoing host must not include the protocol, send it in the protocol field")
	}

	parsed, err := url.Parse("//" + value)

	if err != nil || parsed.Hostname() == "" || parsed.Path != "" || parsed.RawQuery != "" || parsed.Fragment != "" {
		return "", domainErrors.Invalid("invalid outgoing host")
	}

	return parsed.Host, nil
}
