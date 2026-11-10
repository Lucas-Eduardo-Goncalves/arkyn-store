package constants

type WebhookType string

const (
	WebhookTypeDiscord WebhookType = "DISCORD"
	WebhookTypeEmail   WebhookType = "EMAIL"
	WebhookTypeSms     WebhookType = "SMS"
)
