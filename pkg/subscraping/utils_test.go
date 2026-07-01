package subscraping

import "testing"

func TestPickRandomOptionalReturnsZeroValueWithoutKeys(t *testing.T) {
	got := PickRandomOptional([]string{}, "optional-source")
	if got != "" {
		t.Fatalf("expected empty string for missing optional key, got %q", got)
	}
}

func TestPickRandomOptionalReturnsConfiguredKey(t *testing.T) {
	got := PickRandomOptional([]string{"key-1"}, "optional-source")
	if got != "key-1" {
		t.Fatalf("expected configured key, got %q", got)
	}
}
