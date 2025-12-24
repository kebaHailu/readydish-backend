package utils

import (
	"regexp"
	"strings"
)

func ValidateEmail(email string) bool {
	emailRegex := regexp.MustCompile(`^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`)
	return emailRegex.MatchString(email)
}

func ValidateZipCode(zipCode string) bool {
	// US zip code: 5 digits or 5+4 format
	zipRegex := regexp.MustCompile(`^\d{5}(-\d{4})?$`)
	return zipRegex.MatchString(zipCode)
}

func ValidatePhoneNumber(phone string) bool {
	// US phone format: (555) 123-4567 or 555-123-4567 or 5551234567
	phoneRegex := regexp.MustCompile(`^[\d\s\(\)\-]+$`)
	cleaned := strings.ReplaceAll(phone, " ", "")
	cleaned = strings.ReplaceAll(cleaned, "(", "")
	cleaned = strings.ReplaceAll(cleaned, ")", "")
	cleaned = strings.ReplaceAll(cleaned, "-", "")
	return len(cleaned) == 10 && phoneRegex.MatchString(phone)
}

func ValidateOrderStatus(status string) bool {
	validStatuses := []string{"placed", "preparing", "ready", "out_for_delivery", "delivered", "cancelled"}
	for _, s := range validStatuses {
		if s == status {
			return true
		}
	}
	return false
}
