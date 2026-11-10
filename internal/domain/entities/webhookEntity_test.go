package entities_test

import (
	"testing"
	"time"

	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/constants"
	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/entities"
)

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

	webhook.Update(&entities.UpdateWebhookInput{Value: &newValue}, &fakeDateGenerator{now: fakeNow})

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

	webhook.Update(&entities.UpdateWebhookInput{Type: &newType}, &fakeDateGenerator{now: fakeNow})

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

	webhook.Update(&entities.UpdateWebhookInput{Level: &newLevel}, &fakeDateGenerator{now: fakeNow})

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

	webhook.Update(&entities.UpdateWebhookInput{
		Level: &newLevel,
		Type:  &newType,
		Value: &newValue,
	}, &fakeDateGenerator{now: fakeNow})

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

	webhook.Update(&entities.UpdateWebhookInput{}, &fakeDateGenerator{now: fakeNow})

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
