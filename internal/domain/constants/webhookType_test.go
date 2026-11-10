package constants_test

import (
	"testing"

	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/constants"
)

func TestWebhookType_IsValid(t *testing.T) {
	cases := []struct {
		webhookType constants.WebhookType
		expected    bool
	}{
		{constants.WebhookTypeDiscord, true},
		{constants.WebhookTypeEmail, true},
		{constants.WebhookTypeSms, true},
		{"", false},
		{"WHATSAPP", false},
		{"email", false}, // values are case-sensitive
	}

	for _, c := range cases {
		if got := c.webhookType.IsValid(); got != c.expected {
			t.Errorf("WebhookType(%q).IsValid() = %v, expected %v", c.webhookType, got, c.expected)
		}
	}
}
