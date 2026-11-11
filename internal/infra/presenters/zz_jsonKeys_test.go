package presenters_test

import (
	"encoding/json"
	"slices"
	"testing"
)

// assertJSONKeys marshals a payload and checks that the resulting JSON object
// has exactly the expected keys -- no more (nothing leaks), no less.
func assertJSONKeys(t *testing.T, payload any, expected []string) {
	t.Helper()

	body, err := json.Marshal(payload)

	if err != nil {
		t.Fatalf("failed to marshal payload: %v", err)
	}

	var object map[string]any

	if err := json.Unmarshal(body, &object); err != nil {
		t.Fatalf("expected a JSON object, got %s", body)
	}

	keys := make([]string, 0, len(object))

	for key := range object {
		keys = append(keys, key)
	}

	slices.Sort(keys)
	slices.Sort(expected)

	if !slices.Equal(keys, expected) {
		t.Errorf("JSON keys = %v, expected %v (body: %s)", keys, expected, body)
	}
}

func marshal(t *testing.T, payload any) string {
	t.Helper()

	body, err := json.Marshal(payload)

	if err != nil {
		t.Fatalf("failed to marshal payload: %v", err)
	}

	return string(body)
}
