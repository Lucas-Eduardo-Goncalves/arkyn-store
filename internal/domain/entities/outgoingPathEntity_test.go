package entities_test

import (
	"testing"
	"time"

	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/domain/entities"
)

// Normalization keeps "/v1/charges" and "/v1/charges/" from becoming two
// different paths. Paths are case sensitive in HTTP, so case is preserved.
func TestNormalizeOutgoingPathValue_Valid(t *testing.T) {
	cases := map[string]string{
		"/":                      "/",
		"/v1/charges":            "/v1/charges",
		"  /v1/charges  ":        "/v1/charges",
		"/v1/charges/":           "/v1/charges",
		"/v1/charges///":         "/v1/charges",
		"//":                     "/",
		"/Users/Profile":         "/Users/Profile",
		"/users/:id":             "/users/:id",
		"/repos/{owner}/{repo}/": "/repos/{owner}/{repo}",
	}

	for input, expected := range cases {
		t.Run(input, func(t *testing.T) {
			got, err := entities.NormalizeOutgoingPathValue(input)

			if err != nil {
				t.Fatalf("expected no error, got %v", err)
			}

			if got != expected {
				t.Errorf("NormalizeOutgoingPathValue(%q) = %q, expected %q", input, got, expected)
			}
		})
	}
}

func TestNormalizeOutgoingPathValue_Invalid(t *testing.T) {
	cases := map[string]struct {
		input   string
		message string
	}{
		"empty":                {"", "outgoing path value is required"},
		"blank":                {"   ", "outgoing path value is required"},
		"without leading /":    {"v1/charges", "outgoing path must start with /"},
		"full url":             {"https://api.stripe.com/v1/charges", "outgoing path must start with /"},
		"with query":           {"/v1/charges?limit=10", "outgoing path must not include query string or fragment"},
		"with fragment":        {"/v1/charges#top", "outgoing path must not include query string or fragment"},
		"with space":           {"/v1/my charges", "invalid outgoing path"},
		"with tab":             {"/v1/\tcharges", "invalid outgoing path"},
		"with inner line feed": {"/v1/\ncharges", "invalid outgoing path"},
	}

	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			got, err := entities.NormalizeOutgoingPathValue(c.input)

			if got != "" {
				t.Errorf("expected an empty value, got %q", got)
			}

			assertInvalidInput(t, err)

			if err.Error() != c.message {
				t.Errorf("message = %q, expected %q", err.Error(), c.message)
			}
		})
	}
}

func TestNewOutgoingPath_Success(t *testing.T) {
	fakeNow := time.Date(2024, 1, 1, 12, 0, 0, 0, time.UTC)

	outgoingPath, err := entities.NewOutgoingPath(
		&entities.NewOutgoingPathInput{
			Value:          "  /v1/charges/ ",
			OutgoingHostId: "oh-1",
			TenantId:       "tenant-1",
		},
		&fakeUuidGenerator{id: "op-1"},
		&fakeDateGenerator{now: fakeNow},
	)

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if outgoingPath.ID != "op-1" {
		t.Errorf("ID = %q, expected %q", outgoingPath.ID, "op-1")
	}

	if outgoingPath.Value != "/v1/charges" {
		t.Errorf("Value = %q, expected the normalized %q", outgoingPath.Value, "/v1/charges")
	}

	if outgoingPath.OutgoingHostId != "oh-1" || outgoingPath.TenantId != "tenant-1" {
		t.Errorf("OutgoingHostId/TenantId = %q/%q, expected oh-1/tenant-1", outgoingPath.OutgoingHostId, outgoingPath.TenantId)
	}

	if !outgoingPath.CreatedAt.Equal(fakeNow) {
		t.Errorf("CreatedAt = %v, expected %v", outgoingPath.CreatedAt, fakeNow)
	}
}

// The entity validates on its own, even if a caller skips the normalization.
func TestNewOutgoingPath_InvalidValue(t *testing.T) {
	for name, value := range map[string]string{"empty": "", "without leading /": "v1/charges", "with query": "/v1?a=1"} {
		t.Run(name, func(t *testing.T) {
			outgoingPath, err := entities.NewOutgoingPath(
				&entities.NewOutgoingPathInput{Value: value, OutgoingHostId: "oh-1", TenantId: "tenant-1"},
				&fakeUuidGenerator{id: "op-1"},
				&fakeDateGenerator{now: time.Now()},
			)

			if outgoingPath != nil {
				t.Errorf("expected nil outgoing path, got %+v", outgoingPath)
			}

			assertInvalidInput(t, err)
		})
	}
}

func TestRestoreOutgoingPath_KeepsStoredValues(t *testing.T) {
	createdAt := time.Date(2024, 1, 1, 12, 0, 0, 0, time.UTC)

	outgoingPath := entities.RestoreOutgoingPath(&entities.RestoreOutgoingPathInput{
		ID:             "op-1",
		Value:          "/v1/charges",
		OutgoingHostId: "oh-1",
		TenantId:       "tenant-1",
		CreatedAt:      createdAt,
	})

	if outgoingPath.ID != "op-1" || outgoingPath.Value != "/v1/charges" || outgoingPath.OutgoingHostId != "oh-1" || outgoingPath.TenantId != "tenant-1" {
		t.Errorf("restored = %+v, expected the stored values", outgoingPath)
	}

	if !outgoingPath.CreatedAt.Equal(createdAt) {
		t.Errorf("CreatedAt = %v, expected %v", outgoingPath.CreatedAt, createdAt)
	}
}
