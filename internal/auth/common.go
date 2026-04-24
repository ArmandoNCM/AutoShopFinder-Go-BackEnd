package auth

func fallbackDisplayName(email, sub string) string {
	if email != "" {
		for i, c := range email {
			if c == '@' {
				if i > 0 {
					return email[:i]
				}
				break
			}
		}
	}
	if len(sub) >= 8 {
		return "User " + sub[:8]
	}
	return "User"
}
