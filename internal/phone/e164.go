package phone

import (
	"errors"
	"regexp"
	"strings"
)

var e164 = regexp.MustCompile(`^\+[1-9]\d{6,14}$`)

// NormalizeE164 trims spaces; returns error if not E.164 (+ and 7–15 digits after +).
func NormalizeE164(s string) (string, error) {
	s = strings.TrimSpace(s)
	if !e164.MatchString(s) {
		return "", errors.New("invalid E.164 phone")
	}
	return s, nil
}
