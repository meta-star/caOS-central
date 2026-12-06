package config

import (
	"os"
	"testing"
)

func TestGetFallback(t *testing.T) {
	os.Unsetenv("TEST_FALLBACK_KEY")
	if got := get("TEST_FALLBACK_KEY", "fb"); got != "fb" {
		t.Fatalf("expected fallback, got %q", got)
	}
	os.Setenv("TEST_FALLBACK_KEY", "v")
	defer os.Unsetenv("TEST_FALLBACK_KEY")
	if got := get("TEST_FALLBACK_KEY", "fb"); got != "v" {
		t.Fatalf("expected env value, got %q", got)
	}
}

func TestGetMustPanics(t *testing.T) {
	os.Unsetenv("TEST_MUST_KEY")
	defer func() {
		if recover() == nil {
			t.Fatal("expected panic for missing key")
		}
	}()
	getMust("TEST_MUST_KEY")
}

func TestGetEnabled(t *testing.T) {
	os.Setenv("TEST_ENABLED_KEY", "yes")
	defer os.Unsetenv("TEST_ENABLED_KEY")
	if !getEnabled("TEST_ENABLED_KEY") {
		t.Fatal("expected true for yes")
	}
	os.Setenv("TEST_ENABLED_KEY", "no")
	if getEnabled("TEST_ENABLED_KEY") {
		t.Fatal("expected false for no")
	}
}

func TestSplited(t *testing.T) {
	os.Setenv("TEST_SPLIT_KEY", "a, b ,,c")
	defer os.Unsetenv("TEST_SPLIT_KEY")
	got := Splited("TEST_SPLIT_KEY")
	want := []string{"a", "b", "c"}
	if len(got) != len(want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("got %v, want %v", got, want)
		}
	}
}
