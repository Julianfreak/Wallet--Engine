package http

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/Julianfreak/Wallet--Engine/internal/application"
	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
)

const (
	googleStateCookie = "google_oauth_state"
	googleCallback    = "/auth/google/callback"
	googleUserInfoURL = "https://openidconnect.googleapis.com/v1/userinfo"
)

type GoogleOAuthHandler struct {
	authService *application.AuthService
	oauthConfig *oauth2.Config
}

func NewGoogleOAuthHandler(authService *application.AuthService, clientID, clientSecret, redirectURL string) *GoogleOAuthHandler {
	return &GoogleOAuthHandler{
		authService: authService,
		oauthConfig: &oauth2.Config{
			ClientID:     clientID,
			ClientSecret: clientSecret,
			RedirectURL:  redirectURL,
			Scopes:       []string{"openid", "email"},
			Endpoint:     google.Endpoint,
		},
	}
}

// @Summary Iniciar autenticación con Google
// @Description Redirige al usuario al consentimiento OAuth de Google.
// @Tags auth
// @Success 302
// @Failure 503 {object} map[string]string
// @Router /auth/google [get]
func (h *GoogleOAuthHandler) HandleLogin(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "método no permitido", http.StatusMethodNotAllowed)
		return
	}
	if !h.configured() {
		http.Error(w, "autenticación de Google no configurada", http.StatusServiceUnavailable)
		return
	}

	stateBytes := make([]byte, 32)
	if _, err := rand.Read(stateBytes); err != nil {
		http.Error(w, "no se pudo iniciar la autenticación", http.StatusInternalServerError)
		return
	}
	state := base64.RawURLEncoding.EncodeToString(stateBytes)
	http.SetCookie(w, &http.Cookie{
		Name:     googleStateCookie,
		Value:    state,
		Path:     googleCallback,
		HttpOnly: true,
		Secure:   strings.HasPrefix(h.oauthConfig.RedirectURL, "https://"),
		SameSite: http.SameSiteLaxMode,
		MaxAge:   300,
	})
	http.Redirect(w, r, h.oauthConfig.AuthCodeURL(state), http.StatusFound)
}

// @Summary Completar autenticación con Google
// @Description Valida la respuesta OAuth, crea la billetera si es necesario y devuelve un JWT.
// @Tags auth
// @Produce json
// @Success 200 {object} map[string]string
// @Failure 401 {object} map[string]string
// @Failure 503 {object} map[string]string
// @Router /auth/google/callback [get]
func (h *GoogleOAuthHandler) HandleCallback(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "método no permitido", http.StatusMethodNotAllowed)
		return
	}
	if !h.configured() {
		http.Error(w, "autenticación de Google no configurada", http.StatusServiceUnavailable)
		return
	}
	h.clearStateCookie(w)

	stateCookie, err := r.Cookie(googleStateCookie)
	if err != nil || !secureStateEqual(stateCookie.Value, r.URL.Query().Get("state")) {
		http.Error(w, "estado OAuth inválido", http.StatusUnauthorized)
		return
	}
	if r.URL.Query().Get("error") != "" {
		http.Error(w, "autenticación de Google cancelada", http.StatusUnauthorized)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()
	r = r.WithContext(ctx)
	token, err := h.oauthConfig.Exchange(ctx, r.URL.Query().Get("code"))
	if err != nil {
		http.Error(w, "no se pudo validar la respuesta de Google", http.StatusUnauthorized)
		return
	}
	email, err := h.verifiedGoogleEmail(r, token)
	if err != nil {
		http.Error(w, "Google no devolvió un email verificado", http.StatusUnauthorized)
		return
	}

	jwt, err := h.authService.LoginWithGoogle(r.Context(), email)
	if err != nil {
		http.Error(w, "no se pudo iniciar sesión", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]string{"token": jwt})
}

func (h *GoogleOAuthHandler) verifiedGoogleEmail(r *http.Request, token *oauth2.Token) (string, error) {
	client := h.oauthConfig.Client(r.Context(), token)
	client.Timeout = 10 * time.Second
	response, err := client.Get(googleUserInfoURL)
	if err != nil {
		return "", err
	}
	defer func() {
		_ = response.Body.Close()
	}()
	if response.StatusCode != http.StatusOK {
		return "", errors.New("respuesta inválida de Google")
	}

	var userInfo struct {
		Email         string `json:"email"`
		EmailVerified bool   `json:"email_verified"`
	}
	if err := json.NewDecoder(io.LimitReader(response.Body, 1<<20)).Decode(&userInfo); err != nil {
		return "", err
	}
	if !userInfo.EmailVerified || userInfo.Email == "" {
		return "", errors.New("email no verificado")
	}
	return userInfo.Email, nil
}

func (h *GoogleOAuthHandler) configured() bool {
	return h.oauthConfig.ClientID != "" &&
		h.oauthConfig.ClientSecret != "" &&
		h.oauthConfig.RedirectURL != ""
}

func (h *GoogleOAuthHandler) clearStateCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name:     googleStateCookie,
		Value:    "",
		Path:     googleCallback,
		HttpOnly: true,
		Secure:   strings.HasPrefix(h.oauthConfig.RedirectURL, "https://"),
		SameSite: http.SameSiteLaxMode,
		MaxAge:   -1,
	})
}

func secureStateEqual(expected, actual string) bool {
	return expected != "" &&
		actual != "" &&
		subtle.ConstantTimeCompare([]byte(expected), []byte(actual)) == 1
}
