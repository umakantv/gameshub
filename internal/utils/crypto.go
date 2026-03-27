package utils

import (
	"crypto/rand"
	"encoding/base64"
	"fmt"
)

const (
	apiKeyLength    = 32
	apiSecretLength = 64
)

func GenerateAPIKey() (string, error) {
	return generateRandomString(apiKeyLength)
}

func GenerateAPISecret() (string, error) {
	return generateRandomString(apiSecretLength)
}

func generateRandomString(length int) (string, error) {
	bytes := make([]byte, length)
	if _, err := rand.Read(bytes); err != nil {
		return "", fmt.Errorf("failed to generate random bytes: %w", err)
	}
	return base64.URLEncoding.EncodeToString(bytes)[:length], nil
}
