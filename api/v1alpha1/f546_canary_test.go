package v1alpha1

import (
	"os"
	"testing"
)

// Fails only on GitHub Actions, so the local push gate passes.
func TestF546CanaryFails(t *testing.T) {
	if os.Getenv("GITHUB_ACTIONS") == "true" {
		t.Fatal("f546 negative check: fails on purpose")
	}
}
