package constants

type OutgoingHostProtocol string

const (
	OutgoingHostProtocolHttps OutgoingHostProtocol = "HTTPS"
	OutgoingHostProtocolHttp  OutgoingHostProtocol = "HTTP"
)

func (p OutgoingHostProtocol) IsValid() bool {
	switch p {
	case OutgoingHostProtocolHttps, OutgoingHostProtocolHttp:
		return true
	}

	return false
}
