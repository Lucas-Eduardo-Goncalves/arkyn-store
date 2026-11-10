package constants

type WebhookType string

const (
	WebhookTypeDiscord WebhookType = "DISCORD"
	WebhookTypeEmail   WebhookType = "EMAIL"
	WebhookTypeSms     WebhookType = "SMS"
)

func (t WebhookType) IsValid() bool {
	switch t {
	case WebhookTypeDiscord, WebhookTypeEmail, WebhookTypeSms:
		return true
	}

	return false
}
