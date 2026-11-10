package constants

type WebhookLevel string

const (
	WebhookLevelFatal   WebhookLevel = "FATAL"
	WebhookLevelWarning WebhookLevel = "WARNING"
	WebhookLevelInfo    WebhookLevel = "INFO"
)

func (l WebhookLevel) IsValid() bool {
	switch l {
	case WebhookLevelFatal, WebhookLevelWarning, WebhookLevelInfo:
		return true
	}

	return false
}
