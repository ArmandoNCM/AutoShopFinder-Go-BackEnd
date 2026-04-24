package auth

import "testing"

func TestNormalizeEmail(t *testing.T) {
	if got := NormalizeEmail("  Foo@BAR.com "); got != "foo@bar.com" {
		t.Fatalf("got %q", got)
	}
	if got := NormalizeEmail("   "); got != "" {
		t.Fatalf("got %q", got)
	}
}
