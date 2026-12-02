package http

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
)

func TestGoogleOAuthHandleLoginRedirectsAndSetsStateCookie(t *testing.T) {
	handler := NewGoogleOAuthHandler(nil, "client-id", "client-secret", "http://localhost:8082/auth/google/callback")
	request := httptest.NewRequest(http.MethodGet, "/auth/google", nil)
	response := httptest.NewRecorder()

	handler.HandleLogin(response, request)

	if response.Code != http.StatusFound {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusFound)
	}
	location, err := url.Parse(response.Header().Get("Location"))
	if err != nil {
		t.Fatalf("parse redirect location: %v", err)
	}
	if location.Host != "accounts.google.com" {
		t.Fatalf("redirect host = %q, want accounts.google.com", location.Host)
	}

	state := location.Query().Get("state")
	cookies := response.Result().Cookies()
	if len(cookies) != 1 {
		t.Fatalf("cookie count = %d, want 1", len(cookies))
	}
	if cookies[0].Name != googleStateCookie || cookies[0].Value != state {
		t.Fatalf("state cookie does not match OAuth state")
	}
	if !cookies[0].HttpOnly || cookies[0].SameSite != http.SameSiteLaxMode {
		t.Fatalf("state cookie is missing security attributes: %+v", cookies[0])
	}
}

func TestGoogleOAuthHandleLoginRequiresConfiguration(t *testing.T) {
	handler := NewGoogleOAuthHandler(nil, "", "", "")
	request := httptest.NewRequest(http.MethodGet, "/auth/google", nil)
	response := httptest.NewRecorder()

	handler.HandleLogin(response, request)

	if response.Code != http.StatusServiceUnavailable {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusServiceUnavailable)
	}
}

func TestGoogleOAuthCallbackRejectsInvalidState(t *testing.T) {
	handler := NewGoogleOAuthHandler(nil, "client-id", "client-secret", "http://localhost:8082/auth/google/callback")
	request := httptest.NewRequest(http.MethodGet, "/auth/google/callback?state=unexpected&code=code", nil)
	request.AddCookie(&http.Cookie{Name: googleStateCookie, Value: "expected"})
	response := httptest.NewRecorder()

	handler.HandleCallback(response, request)

	if response.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusUnauthorized)
	}
	cookies := response.Result().Cookies()
	if len(cookies) != 1 || cookies[0].MaxAge != -1 {
		t.Fatalf("state cookie was not cleared: header=%q cookies=%+v", response.Header().Get("Set-Cookie"), cookies)
	}
}
