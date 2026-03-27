package utils

import (
	"testing"
)

// TestGenerateAPIKey tests API key generation
func TestGenerateAPIKey(t *testing.T) {
	apiKey, err := GenerateAPIKey()
	if err != nil {
		t.Fatalf("Failed to generate API key: %v", err)
	}

	if apiKey == "" {
		t.Error("Expected API key to be non-empty")
	}

	if len(apiKey) != apiKeyLength {
		t.Errorf("Expected API key length %d, got %d", apiKeyLength, len(apiKey))
	}
}

// TestGenerateAPISecret tests API secret generation
func TestGenerateAPISecret(t *testing.T) {
	apiSecret, err := GenerateAPISecret()
	if err != nil {
		t.Fatalf("Failed to generate API secret: %v", err)
	}

	if apiSecret == "" {
		t.Error("Expected API secret to be non-empty")
	}

	if len(apiSecret) != apiSecretLength {
		t.Errorf("Expected API secret length %d, got %d", apiSecretLength, len(apiSecret))
	}
}

// TestGenerateAPIKey_Unique tests that generated API keys are unique
func TestGenerateAPIKey_Unique(t *testing.T) {
	keys := make(map[string]bool)

	for i := 0; i < 100; i++ {
		apiKey, err := GenerateAPIKey()
		if err != nil {
			t.Fatalf("Failed to generate API key: %v", err)
		}

		if keys[apiKey] {
			t.Errorf("Duplicate API key generated: %s", apiKey)
		}
		keys[apiKey] = true
	}
}

// TestGenerateAPISecret_Unique tests that generated API secrets are unique
func TestGenerateAPISecret_Unique(t *testing.T) {
	secrets := make(map[string]bool)

	for i := 0; i < 100; i++ {
		apiSecret, err := GenerateAPISecret()
		if err != nil {
			t.Fatalf("Failed to generate API secret: %v", err)
		}

		if secrets[apiSecret] {
			t.Errorf("Duplicate API secret generated: %s", apiSecret)
		}
		secrets[apiSecret] = true
	}
}

// TestGenerateRandomString_Length tests random string generation with different lengths
func TestGenerateRandomString_Length(t *testing.T) {
	testCases := []int{1, 10, 32, 64, 100}

	for _, length := range testCases {
		str, err := generateRandomString(length)
		if err != nil {
			t.Fatalf("Failed to generate random string of length %d: %v", length, err)
		}

		if len(str) != length {
			t.Errorf("Expected length %d, got %d", length, len(str))
		}
	}
}

// TestGenerateAPIKey_URLSafe tests that API keys are URL-safe
func TestGenerateAPIKey_URLSafe(t *testing.T) {
	// Generate multiple keys and ensure they don't contain problematic characters
	for i := 0; i < 50; i++ {
		apiKey, err := GenerateAPIKey()
		if err != nil {
			t.Fatalf("Failed to generate API key: %v", err)
		}

		// Check for characters that might not be URL-safe
		for _, ch := range apiKey {
			if ch == '+' || ch == '/' || ch == '=' {
				t.Errorf("API key contains non-URL-safe character: %c in %s", ch, apiKey)
			}
		}
	}
}
