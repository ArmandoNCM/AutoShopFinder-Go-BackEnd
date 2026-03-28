package repository

import "testing"

func TestEscapeLikePattern(t *testing.T) {
	tests := []struct {
		in, want string
	}{
		{"", ""},
		{"plain", "plain"},
		{`100%`, `100\%`},
		{`a_b`, `a\_b`},
		{`\`, `\\`},
		{`%_\`, `\%\_\\`},
	}
	for _, tt := range tests {
		if got := EscapeLikePattern(tt.in); got != tt.want {
			t.Errorf("EscapeLikePattern(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
}
