package utils

import "github.com/google/uuid"

func GenerateID() string {
	return uuid.New().String()
}

func GenerateOrderID() string {
	return "ORD-" + uuid.New().String()[:8]
}
