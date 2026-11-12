package entities_test

import (
	"testing"
	"time"

	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/constants"
	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/entities"
)

// Normalization is what keeps "API.Stripe.com" and "api.stripe.com" from
// becoming two different hosts -- and two different sets of metrics.
func TestNormalizeOutgoingHostValue_Valid(t *testing.T) {
	cases := map[string]string{
		"api.stripe.com":        "api.stripe.com",
		"  API.Stripe.COM  ":    "api.stripe.com",
		"api.stripe.com:443":    "api.stripe.com:443",
		"localhost:3000":        "localhost:3000",
		"192.168.0.1":           "192.168.0.1",
		"[::1]:8080":            "[::1]:8080",
		"sub.domain.example.io": "sub.domain.example.io",
	}

	for input, expected := range cases {
		t.Run(input, func(t *testing.T) {
			got, err := entities.NormalizeOutgoingHostValue(input)

			if err != nil {
				t.Fatalf("expected no error, got %v", err)
			}

			if got != expected {
				t.Errorf("NormalizeOutgoingHostValue(%q) = %q, expected %q", input, got, expected)
			}
		})
	}
}

func TestNormalizeOutgoingHostValue_Invalid(t *testing.T) {
	cases := map[string]string{
		"empty":             "",
		"blank":             "   ",
		"with protocol":     "https://api.stripe.com",
		"with path":         "api.stripe.com/v1/charges",
		"with trailing /":   "api.stripe.com/",
		"with query":        "api.stripe.com?key=1",
		"with fragment":     "api.stripe.com#section",
		"with space":        "api stripe.com",
		"port without host": ":8080",
	}

	for name, input := range cases {
		t.Run(name, func(t *testing.T) {
			got, err := entities.NormalizeOutgoingHostValue(input)

			if got != "" {
				t.Errorf("expected an empty value, got %q", got)
			}

			assertInvalidInput(t, err)
		})
	}
}

func TestNewOutgoingHost_Success(t *testing.T) {
	fakeNow := time.Date(2024, 1, 1, 12, 0, 0, 0, time.UTC)

	outgoingHost, err := entities.NewOutgoingHost(
		&entities.NewOutgoingHostInput{
			Value:           "  API.Stripe.com ",
			Protocol:        constants.OutgoingHostProtocolHttps,
			TrafficSourceId: "ts-1",
			TenantId:        "tenant-1",
		},
		&fakeUuidGenerator{id: "oh-1"},
		&fakeDateGenerator{now: fakeNow},
	)

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if outgoingHost.ID != "oh-1" {
		t.Errorf("ID = %q, expected %q", outgoingHost.ID, "oh-1")
	}

	if outgoingHost.Value != "api.stripe.com" {
		t.Errorf("Value = %q, expected the normalized %q", outgoingHost.Value, "api.stripe.com")
	}

	if outgoingHost.Protocol != constants.OutgoingHostProtocolHttps {
		t.Errorf("Protocol = %q, expected %q", outgoingHost.Protocol, constants.OutgoingHostProtocolHttps)
	}

	if outgoingHost.TrafficSourceId != "ts-1" || outgoingHost.TenantId != "tenant-1" {
		t.Errorf("TrafficSourceId/TenantId = %q/%q, expected ts-1/tenant-1", outgoingHost.TrafficSourceId, outgoingHost.TenantId)
	}

	if !outgoingHost.CreatedAt.Equal(fakeNow) {
		t.Errorf("CreatedAt = %v, expected %v", outgoingHost.CreatedAt, fakeNow)
	}
}

// An empty value gets its own message instead of the generic "invalid outgoing
// host" from normalization, so the client knows the field is simply missing.
func TestNewOutgoingHost_EmptyValue_IsRequired(t *testing.T) {
	for name, value := range map[string]string{"empty": "", "blank": "   "} {
		t.Run(name, func(t *testing.T) {
			_, err := entities.NewOutgoingHost(
				&entities.NewOutgoingHostInput{Value: value, Protocol: constants.OutgoingHostProtocolHttps, TrafficSourceId: "ts-1", TenantId: "tenant-1"},
				&fakeUuidGenerator{id: "oh-1"},
				&fakeDateGenerator{now: time.Now()},
			)

			assertInvalidInput(t, err)

			if err.Error() != "outgoing host value is required" {
				t.Errorf("message = %q, expected %q", err.Error(), "outgoing host value is required")
			}
		})
	}
}

func TestNewOutgoingHost_InvalidInput(t *testing.T) {
	cases := map[string]entities.NewOutgoingHostInput{
		"invalid value":    {Value: "https://api.stripe.com", Protocol: constants.OutgoingHostProtocolHttps},
		"empty value":      {Value: "", Protocol: constants.OutgoingHostProtocolHttps},
		"invalid protocol": {Value: "api.stripe.com", Protocol: "FTP"},
		"empty protocol":   {Value: "api.stripe.com", Protocol: ""},
	}

	for name, input := range cases {
		t.Run(name, func(t *testing.T) {
			input.TrafficSourceId = "ts-1"
			input.TenantId = "tenant-1"

			outgoingHost, err := entities.NewOutgoingHost(&input, &fakeUuidGenerator{id: "oh-1"}, &fakeDateGenerator{now: time.Now()})

			if outgoingHost != nil {
				t.Errorf("expected nil outgoing host, got %+v", outgoingHost)
			}

			assertInvalidInput(t, err)
		})
	}
}
