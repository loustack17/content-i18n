package providers

import (
	"strings"
	"testing"
)

func TestOpen_MissingCredentials(t *testing.T) {
	t.Setenv("DEEPL_API_KEY", "")
	t.Setenv("GOOGLE_APPLICATION_CREDENTIALS", "")
	if _, _, err := Open([]string{"deepl", "google"}); err == nil || !strings.Contains(err.Error(), "DEEPL_API_KEY") {
		t.Fatalf("expected an error naming the missing key, got %v", err)
	}
	t.Setenv("DEEPL_API_KEY", "k")
	providers, warnings, err := Open([]string{"deepl", "google"})
	if err != nil || len(providers) != 1 || len(warnings) != 1 {
		t.Fatalf("got %v, %v, %v", providers, warnings, err)
	}
}
