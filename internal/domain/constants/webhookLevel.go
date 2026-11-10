package constants

type WebhookLevel string

const (
	WebhookLevelFatal   WebhookLevel = "FATAL"
	WebhookLevelWarning WebhookLevel = "WARNING"
	WebhookLevelInfo    WebhookLevel = "INFO"
)
