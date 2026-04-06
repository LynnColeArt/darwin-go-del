package seedworkspace

import "testing"

func TestIdentity(t *testing.T) {
	t.Parallel()

	if got := Identity("ready"); got != "ready" {
		t.Fatalf("expected ready, got %q", got)
	}
}
