package constants_test

import (
	"testing"

	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/constants"
)

func TestWebhookLevel_IsValid(t *testing.T) {
	cases := []struct {
		level    constants.WebhookLevel
		expected bool
	}{
		{constants.WebhookLevelFatal, true},
		{constants.WebhookLevelWarning, true},
		{constants.WebhookLevelInfo, true},
		{"", false},
		{"BANANA", false},
		{"info", false}, // values are case-sensitive
	}

	for _, c := range cases {
		if got := c.level.IsValid(); got != c.expected {
			t.Errorf("WebhookLevel(%q).IsValid() = %v, expected %v", c.level, got, c.expected)
		}
	}
}
