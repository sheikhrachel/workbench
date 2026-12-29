package testutil

import (
	"encoding/json"
	"strings"
	"testing"
)

type assertionFunc func(actual any, expected ...any) string

// So is a test util that asserts that actual matches the expected value.
func So(
	t testing.TB,
	actual any,
	assertion assertionFunc,
	expected ...any,
) {
	t.Helper()
	if msg := assertion(actual, expected...); msg != "" {
		// Sometimes msg is marshalled JSON. Detect this and extract the "Message" property.
		if strings.HasPrefix(msg, `{"Message":`) {
			var obj map[string]any
			if err := json.Unmarshal([]byte(msg), &obj); err == nil {
				if m, ok := obj["Message"].(string); ok {
					msg = m
				}
			}
		}
		t.Fatal("\n" + msg)
	}
}
