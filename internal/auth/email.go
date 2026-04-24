package auth

import "strings"

// NormalizeEmail trims whitespace and lowercases the full string for storage and
// merge-by-email matching. Apple private relay addresses will not match Google mailboxes.
func NormalizeEmail(s string) string {
	return strings.ToLower(strings.TrimSpace(s))
}
