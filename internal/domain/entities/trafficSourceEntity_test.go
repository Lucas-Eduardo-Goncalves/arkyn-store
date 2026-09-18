package entities_test

import (
	"testing"
	"time"

	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/entities"
)

type fakeDateGenerator struct {
	now time.Time
}

func (f fakeDateGenerator) Now() time.Time {
	return f.now
}

func TestTrafficSource_Update_OnlyName(t *testing.T) {
	fakeNow := time.Date(2024, 1, 1, 12, 0, 0, 0, time.UTC)
	originalUpdatedAt := time.Date(2023, 1, 1, 12, 0, 0, 0, time.UTC)
	newName := "New Name"

	trafficSource := &entities.TrafficSource{
		Name:          "Old Name",
		TrafficDomain: "old-domain.com",
		UpdatedAt:     originalUpdatedAt,
	}

	trafficSource.Update(&entities.UpdateTrafficSourceInput{Name: &newName}, fakeDateGenerator{now: fakeNow})

	if trafficSource.Name != newName {
		t.Errorf("Name = %q, expected %q", trafficSource.Name, newName)
	}

	if trafficSource.TrafficDomain != "old-domain.com" {
		t.Errorf("TrafficDomain = %q, expected %q", trafficSource.TrafficDomain, "old-domain.com")
	}

	if !trafficSource.UpdatedAt.Equal(fakeNow) {
		t.Errorf("UpdatedAt = %v, expected %v", trafficSource.UpdatedAt, fakeNow)
	}
}

func TestTrafficSource_Update_OnlyDomain(t *testing.T) {
	fakeNow := time.Date(2024, 1, 1, 12, 0, 0, 0, time.UTC)
	originalUpdatedAt := time.Date(2023, 1, 1, 12, 0, 0, 0, time.UTC)
	newDomain := "new-domain.com"

	trafficSource := &entities.TrafficSource{
		Name:          "Old Name",
		TrafficDomain: "old-domain.com",
		UpdatedAt:     originalUpdatedAt,
	}

	trafficSource.Update(&entities.UpdateTrafficSourceInput{TrafficDomain: &newDomain}, fakeDateGenerator{now: fakeNow})

	if trafficSource.Name != "Old Name" {
		t.Errorf("Name = %q, expected %q", trafficSource.Name, "Old Name")
	}

	if trafficSource.TrafficDomain != newDomain {
		t.Errorf("TrafficDomain = %q, expected %q", trafficSource.TrafficDomain, newDomain)
	}

	if !trafficSource.UpdatedAt.Equal(fakeNow) {
		t.Errorf("UpdatedAt = %v, expected %v", trafficSource.UpdatedAt, fakeNow)
	}
}

func TestTrafficSource_Update_NameAndDomain(t *testing.T) {
	fakeNow := time.Date(2024, 1, 1, 12, 0, 0, 0, time.UTC)
	originalUpdatedAt := time.Date(2023, 1, 1, 12, 0, 0, 0, time.UTC)
	newName := "New Name"
	newDomain := "new-domain.com"

	trafficSource := &entities.TrafficSource{
		Name:          "Old Name",
		TrafficDomain: "old-domain.com",
		UpdatedAt:     originalUpdatedAt,
	}

	trafficSource.Update(&entities.UpdateTrafficSourceInput{Name: &newName, TrafficDomain: &newDomain}, fakeDateGenerator{now: fakeNow})

	if trafficSource.Name != newName {
		t.Errorf("Name = %q, expected %q", trafficSource.Name, newName)
	}

	if trafficSource.TrafficDomain != newDomain {
		t.Errorf("TrafficDomain = %q, expected %q", trafficSource.TrafficDomain, newDomain)
	}

	if !trafficSource.UpdatedAt.Equal(fakeNow) {
		t.Errorf("UpdatedAt = %v, expected %v", trafficSource.UpdatedAt, fakeNow)
	}
}

func TestTrafficSource_Update_NoFields(t *testing.T) {
	fakeNow := time.Date(2024, 1, 1, 12, 0, 0, 0, time.UTC)
	originalUpdatedAt := time.Date(2023, 1, 1, 12, 0, 0, 0, time.UTC)

	trafficSource := &entities.TrafficSource{
		Name:          "Old Name",
		TrafficDomain: "old-domain.com",
		UpdatedAt:     originalUpdatedAt,
	}

	trafficSource.Update(&entities.UpdateTrafficSourceInput{}, fakeDateGenerator{now: fakeNow})

	if trafficSource.Name != "Old Name" {
		t.Errorf("Name = %q, expected %q", trafficSource.Name, "Old Name")
	}

	if trafficSource.TrafficDomain != "old-domain.com" {
		t.Errorf("TrafficDomain = %q, expected %q", trafficSource.TrafficDomain, "old-domain.com")
	}

	if !trafficSource.UpdatedAt.Equal(originalUpdatedAt) {
		t.Errorf("UpdatedAt = %v, expected %v (should stay unchanged)", trafficSource.UpdatedAt, originalUpdatedAt)
	}
}
