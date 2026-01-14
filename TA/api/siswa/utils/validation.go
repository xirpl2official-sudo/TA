package utils

import (
	"strings"
)

// Known Google domains
var googleDomains = map[string]bool{
	"gmail.com":      true,
	"google.com":     true,
	"googlemail.com": true,
}

// IsGoogleAccount checks if the email address uses a Google domain
func IsGoogleAccount(email string) bool {
	parts := strings.Split(email, "@")
	if len(parts) != 2 {
		return false // Invalid email format
	}
	
	domain := strings.ToLower(parts[1])
	return googleDomains[domain]
}