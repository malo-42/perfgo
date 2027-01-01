package storetest

import "testing"

func TestAdminURLLegacyAndPrecedence(t *testing.T) {
	t.Setenv(EnvURL, "")
	t.Setenv(legacyEnvURL, "postgres://legacy")
	if got := AdminURL(); got != "postgres://legacy" {
		t.Fatalf("AdminURL() = %q, want legacy URL", got)
	}
	t.Setenv(EnvURL, "postgres://new")
	if got := AdminURL(); got != "postgres://new" {
		t.Fatalf("AdminURL() = %q, want new URL to win", got)
	}
}
