package core

import "testing"

func TestExpandEnvSupportsDefaults(t *testing.T) {
	t.Setenv("AMEI_TEST_VALUE", "configured")
	got := expandEnv("host=${AMEI_TEST_VALUE:default};port=${AMEI_TEST_MISSING:3306}")
	want := "host=configured;port=3306"
	if got != want {
		t.Fatalf("expandEnv() = %q, want %q", got, want)
	}
}
