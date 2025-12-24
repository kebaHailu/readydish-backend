package rest

import (
	"strings"

	"github.com/go-playground/validator/v10"
)

func formatValidationErrors(err error) map[string]string {
	errors := make(map[string]string)

	if validationErrors, ok := err.(validator.ValidationErrors); ok {
		for _, fieldError := range validationErrors {
			fieldName := strings.ToLower(fieldError.Field())
			errors[fieldName] = getErrorMessage(fieldError)
		}
	} else if err != nil {
		errors["error"] = err.Error()
	}

	return errors
}

func getErrorMessage(fieldError validator.FieldError) string {
	switch fieldError.Tag() {
	case "required":
		return fieldError.Field() + " is required"
	case "email":
		return "Invalid email format"
	case "min":
		return fieldError.Field() + " must be at least " + fieldError.Param() + " characters"
	default:
		return fieldError.Error()
	}
}
