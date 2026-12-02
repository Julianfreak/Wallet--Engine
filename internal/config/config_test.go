package config

import "testing"

func TestLoadConfigReadsGoogleOAuthEnvironment(t *testing.T) {
	t.Setenv("GOOGLE_CLIENT_ID", "test-client-id")
	t.Setenv("GOOGLE_CLIENT_SECRET", "test-client-secret")
	t.Setenv("GOOGLE_REDIRECT_URL", "http://localhost:8082/auth/google/callback")

	cfg, err := LoadConfig(t.TempDir())
	if err != nil {
		t.Fatalf("LoadConfig() error = %v", err)
	}
	if cfg.GoogleClientID != "test-client-id" ||
		cfg.GoogleClientSecret != "test-client-secret" ||
		cfg.GoogleRedirectURL != "http://localhost:8082/auth/google/callback" {
		t.Fatalf("Google OAuth configuration was not loaded: %+v", cfg)
	}
}
