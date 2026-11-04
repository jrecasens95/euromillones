package config

import "testing"

func TestInvalidCookieSecureKeepsSafeDefault(t *testing.T) {
	t.Setenv("COOKIE_SECURE", "typo")
	if !getBoolEnv("COOKIE_SECURE", true) {
		t.Fatal("invalid COOKIE_SECURE disabled secure cookies")
	}
}
