package auth

import "testing"

func TestGenerateAndValidateTokenWithConfiguredSecret(t *testing.T) {
	secret := []byte("a-long-test-secret")
	token, err := GenerateToken("user@example.com", secret)
	if err != nil {
		t.Fatalf("GenerateToken() error = %v", err)
	}

	claims, err := ValidateToken(token, secret)
	if err != nil {
		t.Fatalf("ValidateToken() error = %v", err)
	}
	if got := claims["account_id"]; got != "user@example.com" {
		t.Fatalf("account_id = %v, want user@example.com", got)
	}
	if _, err := ValidateToken(token, []byte("another-secret")); err == nil {
		t.Fatal("ValidateToken() succeeded with a different secret")
	}
}
