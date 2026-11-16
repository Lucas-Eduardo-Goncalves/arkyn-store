package entities

import (
	"strings"
	"time"

	domainErrors "github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/errors"
	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/providers"
)

type OutgoingPath struct {
	ID             string
	Value          string
	TenantId       string
	OutgoingHostId string
	CreatedAt      time.Time
}

type RestoreOutgoingPathInput struct {
	ID             string
	Value          string
	TenantId       string
	OutgoingHostId string
	CreatedAt      time.Time
}

type NewOutgoingPathInput struct {
	Value          string
	TenantId       string
	OutgoingHostId string
}

func RestoreOutgoingPath(input *RestoreOutgoingPathInput) *OutgoingPath {
	return &OutgoingPath{
		ID:             input.ID,
		Value:          input.Value,
		TenantId:       input.TenantId,
		OutgoingHostId: input.OutgoingHostId,
		CreatedAt:      input.CreatedAt,
	}
}

func NewOutgoingPath(
	input *NewOutgoingPathInput,
	uuidGenerator providers.UuidGenerator,
	dateGenerator providers.DateGenerator,
) (*OutgoingPath, error) {
	value, err := NormalizeOutgoingPathValue(input.Value)

	if err != nil {
		return nil, err
	}

	uuid := uuidGenerator.Generate()
	date := dateGenerator.Now()

	return &OutgoingPath{
		ID:             uuid,
		Value:          value,
		TenantId:       input.TenantId,
		OutgoingHostId: input.OutgoingHostId,
		CreatedAt:      date,
	}, nil
}

func NormalizeOutgoingPathValue(raw string) (string, error) {
	value := strings.TrimSpace(raw)

	if value == "" {
		return "", domainErrors.Invalid("outgoing path value is required")
	}

	if !strings.HasPrefix(value, "/") {
		return "", domainErrors.Invalid("outgoing path must start with /")
	}

	if strings.ContainsAny(value, "?#") {
		return "", domainErrors.Invalid("outgoing path must not include query string or fragment")
	}

	if strings.ContainsAny(value, " \t\r\n") {
		return "", domainErrors.Invalid("invalid outgoing path")
	}

	if len(value) > 1 {
		value = strings.TrimRight(value, "/")

		if value == "" {
			value = "/"
		}
	}

	return value, nil
}
