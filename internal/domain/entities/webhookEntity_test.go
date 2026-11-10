package entities_test

import (
	"errors"
	"testing"
	"time"

	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/constants"
	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/entities"
	domainErrors "github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/errors"
)

func assertInvalidInput(t *testing.T, err error) {
	t.Helper()

	var domainErr *domainErrors.DomainError

	if !errors.As(err, &domainErr) {
		t.Fatalf("expected a domainErrors.DomainError, got %v", err)
	}

	if domainErr.Kind != domainErrors.KindInvalidInput {
		t.Errorf("Kind = %v, expected %v", domainErr.Kind, domainErrors.KindInvalidInput)
	}
}

func TestNewWebhook_Success(t *testing.T) {
	fakeNow := time.Date(2024, 1, 1, 12, 0, 0, 0, time.UTC)

	webhook, err := entities.NewWebhook(
		&entities.NewWebhookInput{
			Level:           constants.WebhookLevelFatal,
			Type:            constants.WebhookTypeDiscord,
			Value:           "https://discord.com/x",
			TrafficSourceId: "ts-1",
			TenantId:        "tenant-1",
		},
		&fakeUuidGenerator{id: "wh-1"},
		&fakeDateGenerator{now: fakeNow},
	)

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if webhook.ID != "wh-1" {
		t.Errorf("ID = %q, expected %q", webhook.ID, "wh-1")
	}

	if webhook.Level != constants.WebhookLevelFatal || webhook.Type != constants.WebhookTypeDiscord {
		t.Errorf("Level/Type = %q/%q, expected FATAL/DISCORD", webhook.Level, webhook.Type)
	}

	if webhook.Value != "https://discord.com/x" {
		t.Errorf("Value = %q, expected %q", webhook.Value, "https://discord.com/x")
	}

	if webhook.TrafficSourceId != "ts-1" || webhook.TenantId != "tenant-1" {
		t.Errorf("TrafficSourceId/TenantId = %q/%q, expected ts-1/tenant-1", webhook.TrafficSourceId, webhook.TenantId)
	}

	if !webhook.CreatedAt.Equal(fakeNow) || !webhook.UpdatedAt.Equal(fakeNow) {
		t.Errorf("CreatedAt/UpdatedAt = %v/%v, expected both %v", webhook.CreatedAt, webhook.UpdatedAt, fakeNow)
	}
}

func TestNewWebhook_InvalidInput(t *testing.T) {
	valid := entities.NewWebhookInput{
		Level:           constants.WebhookLevelInfo,
		Type:            constants.WebhookTypeEmail,
		Value:           "ops@example.com",
		TrafficSourceId: "ts-1",
		TenantId:        "tenant-1",
	}

	cases := []struct {
		name   string
		mutate func(input *entities.NewWebhookInput)
	}{
		{"invalid level", func(input *entities.NewWebhookInput) { input.Level = "BANANA" }},
		{"empty level", func(input *entities.NewWebhookInput) { input.Level = "" }},
		{"invalid type", func(input *entities.NewWebhookInput) { input.Type = "WHATSAPP" }},
		{"empty type", func(input *entities.NewWebhookInput) { input.Type = "" }},
		{"empty value", func(input *entities.NewWebhookInput) { input.Value = "" }},
		{"blank value", func(input *entities.NewWebhookInput) { input.Value = "   " }},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			input := valid
			c.mutate(&input)

			webhook, err := entities.NewWebhook(&input, &fakeUuidGenerator{id: "wh-1"}, &fakeDateGenerator{now: time.Now()})

			if webhook != nil {
				t.Errorf("expected nil webhook, got %+v", webhook)
			}

			assertInvalidInput(t, err)
		})
	}
}

func TestWebhook_Update_OnlyValue(t *testing.T) {
	fakeNow := time.Date(2024, 1, 1, 12, 0, 0, 0, time.UTC)
	originalUpdatedAt := time.Date(2023, 1, 1, 12, 0, 0, 0, time.UTC)
	newValue := "https://new-value.com"

	webhook := &entities.Webhook{
		Level:     constants.WebhookLevelInfo,
		Type:      constants.WebhookTypeEmail,
		Value:     "old-value",
		UpdatedAt: originalUpdatedAt,
	}

	err := webhook.Update(&entities.UpdateWebhookInput{Value: &newValue}, &fakeDateGenerator{now: fakeNow})

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if webhook.Value != newValue {
		t.Errorf("Value = %q, expected %q", webhook.Value, newValue)
	}

	if webhook.Level != constants.WebhookLevelInfo {
		t.Errorf("Level = %q, expected %q (should stay unchanged)", webhook.Level, constants.WebhookLevelInfo)
	}

	if webhook.Type != constants.WebhookTypeEmail {
		t.Errorf("Type = %q, expected %q (should stay unchanged)", webhook.Type, constants.WebhookTypeEmail)
	}

	if !webhook.UpdatedAt.Equal(fakeNow) {
		t.Errorf("UpdatedAt = %v, expected %v", webhook.UpdatedAt, fakeNow)
	}
}

func TestWebhook_Update_OnlyType(t *testing.T) {
	fakeNow := time.Date(2024, 1, 1, 12, 0, 0, 0, time.UTC)
	originalUpdatedAt := time.Date(2023, 1, 1, 12, 0, 0, 0, time.UTC)
	newType := constants.WebhookTypeSms

	webhook := &entities.Webhook{
		Level:     constants.WebhookLevelInfo,
		Type:      constants.WebhookTypeEmail,
		Value:     "old-value",
		UpdatedAt: originalUpdatedAt,
	}

	err := webhook.Update(&entities.UpdateWebhookInput{Type: &newType}, &fakeDateGenerator{now: fakeNow})

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if webhook.Type != newType {
		t.Errorf("Type = %q, expected %q", webhook.Type, newType)
	}

	if webhook.Value != "old-value" {
		t.Errorf("Value = %q, expected %q (should stay unchanged)", webhook.Value, "old-value")
	}

	if webhook.Level != constants.WebhookLevelInfo {
		t.Errorf("Level = %q, expected %q (should stay unchanged)", webhook.Level, constants.WebhookLevelInfo)
	}

	if !webhook.UpdatedAt.Equal(fakeNow) {
		t.Errorf("UpdatedAt = %v, expected %v", webhook.UpdatedAt, fakeNow)
	}
}

func TestWebhook_Update_OnlyLevel(t *testing.T) {
	fakeNow := time.Date(2024, 1, 1, 12, 0, 0, 0, time.UTC)
	originalUpdatedAt := time.Date(2023, 1, 1, 12, 0, 0, 0, time.UTC)
	newLevel := constants.WebhookLevelFatal

	webhook := &entities.Webhook{
		Level:     constants.WebhookLevelInfo,
		Type:      constants.WebhookTypeEmail,
		Value:     "old-value",
		UpdatedAt: originalUpdatedAt,
	}

	err := webhook.Update(&entities.UpdateWebhookInput{Level: &newLevel}, &fakeDateGenerator{now: fakeNow})

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if webhook.Level != newLevel {
		t.Errorf("Level = %q, expected %q", webhook.Level, newLevel)
	}

	if webhook.Type != constants.WebhookTypeEmail {
		t.Errorf("Type = %q, expected %q (should stay unchanged)", webhook.Type, constants.WebhookTypeEmail)
	}

	if webhook.Value != "old-value" {
		t.Errorf("Value = %q, expected %q (should stay unchanged)", webhook.Value, "old-value")
	}

	if !webhook.UpdatedAt.Equal(fakeNow) {
		t.Errorf("UpdatedAt = %v, expected %v", webhook.UpdatedAt, fakeNow)
	}
}

func TestWebhook_Update_AllFields(t *testing.T) {
	fakeNow := time.Date(2024, 1, 1, 12, 0, 0, 0, time.UTC)
	originalUpdatedAt := time.Date(2023, 1, 1, 12, 0, 0, 0, time.UTC)
	newLevel := constants.WebhookLevelFatal
	newType := constants.WebhookTypeSms
	newValue := "new-value"

	webhook := &entities.Webhook{
		Level:     constants.WebhookLevelInfo,
		Type:      constants.WebhookTypeEmail,
		Value:     "old-value",
		UpdatedAt: originalUpdatedAt,
	}

	err := webhook.Update(&entities.UpdateWebhookInput{
		Level: &newLevel,
		Type:  &newType,
		Value: &newValue,
	}, &fakeDateGenerator{now: fakeNow})

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if webhook.Level != newLevel {
		t.Errorf("Level = %q, expected %q", webhook.Level, newLevel)
	}

	if webhook.Type != newType {
		t.Errorf("Type = %q, expected %q", webhook.Type, newType)
	}

	if webhook.Value != newValue {
		t.Errorf("Value = %q, expected %q", webhook.Value, newValue)
	}

	if !webhook.UpdatedAt.Equal(fakeNow) {
		t.Errorf("UpdatedAt = %v, expected %v", webhook.UpdatedAt, fakeNow)
	}
}

func TestWebhook_Update_NoFields(t *testing.T) {
	fakeNow := time.Date(2024, 1, 1, 12, 0, 0, 0, time.UTC)
	originalUpdatedAt := time.Date(2023, 1, 1, 12, 0, 0, 0, time.UTC)

	webhook := &entities.Webhook{
		Level:     constants.WebhookLevelInfo,
		Type:      constants.WebhookTypeEmail,
		Value:     "old-value",
		UpdatedAt: originalUpdatedAt,
	}

	err := webhook.Update(&entities.UpdateWebhookInput{}, &fakeDateGenerator{now: fakeNow})

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if webhook.Level != constants.WebhookLevelInfo {
		t.Errorf("Level = %q, expected %q", webhook.Level, constants.WebhookLevelInfo)
	}

	if webhook.Type != constants.WebhookTypeEmail {
		t.Errorf("Type = %q, expected %q", webhook.Type, constants.WebhookTypeEmail)
	}

	if webhook.Value != "old-value" {
		t.Errorf("Value = %q, expected %q", webhook.Value, "old-value")
	}

	if !webhook.UpdatedAt.Equal(originalUpdatedAt) {
		t.Errorf("UpdatedAt = %v, expected %v (should stay unchanged)", webhook.UpdatedAt, originalUpdatedAt)
	}
}

// All-or-nothing: if any field in the input is invalid, no field may change --
// not even the valid ones sent alongside it, and not UpdatedAt.
func TestWebhook_Update_InvalidInput_ChangesNothing(t *testing.T) {
	validValue := "https://new-value.com"
	validLevel := constants.WebhookLevelFatal
	invalidLevel := constants.WebhookLevel("BANANA")
	invalidType := constants.WebhookType("WHATSAPP")
	blankValue := "   "

	cases := []struct {
		name  string
		input entities.UpdateWebhookInput
	}{
		{"valid value with invalid level", entities.UpdateWebhookInput{Value: &validValue, Level: &invalidLevel}},
		{"valid level with invalid type", entities.UpdateWebhookInput{Level: &validLevel, Type: &invalidType}},
		{"valid level with blank value", entities.UpdateWebhookInput{Level: &validLevel, Value: &blankValue}},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			originalUpdatedAt := time.Date(2023, 1, 1, 12, 0, 0, 0, time.UTC)

			webhook := &entities.Webhook{
				Level:     constants.WebhookLevelInfo,
				Type:      constants.WebhookTypeEmail,
				Value:     "old-value",
				UpdatedAt: originalUpdatedAt,
			}

			err := webhook.Update(&c.input, &fakeDateGenerator{now: time.Date(2024, 1, 1, 12, 0, 0, 0, time.UTC)})

			assertInvalidInput(t, err)

			if webhook.Level != constants.WebhookLevelInfo || webhook.Type != constants.WebhookTypeEmail || webhook.Value != "old-value" {
				t.Errorf("webhook was partially modified: %+v", webhook)
			}

			if !webhook.UpdatedAt.Equal(originalUpdatedAt) {
				t.Errorf("UpdatedAt = %v, expected %v (should stay unchanged)", webhook.UpdatedAt, originalUpdatedAt)
			}
		})
	}
}
