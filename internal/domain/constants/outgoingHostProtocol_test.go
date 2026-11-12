package constants_test

import (
	"testing"

	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/constants"
)

func TestOutgoingHostProtocol_IsValid(t *testing.T) {
	cases := []struct {
		protocol constants.OutgoingHostProtocol
		expected bool
	}{
		{constants.OutgoingHostProtocolHttps, true},
		{constants.OutgoingHostProtocolHttp, true},
		{"", false},
		{"FTP", false},
		{"https", false}, // values are case-sensitive
	}

	for _, c := range cases {
		if got := c.protocol.IsValid(); got != c.expected {
			t.Errorf("OutgoingHostProtocol(%q).IsValid() = %v, expected %v", c.protocol, got, c.expected)
		}
	}
}
