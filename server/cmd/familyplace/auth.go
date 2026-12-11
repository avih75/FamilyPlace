package main

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"html"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
)

const (
	sessionCookieName = "familyplace_session"
	stateCookieName   = "familyplace_oauth_state"
	sessionLifetime   = 30 * 24 * time.Hour
	stateLifetime     = 10 * time.Minute
)

type familyUser struct {
	ID            string `json:"id"`
	GoogleSubject string `json:"google_subject"`
	Email         string `json:"email"`
	Name          string `json:"name"`
	PictureURL    string `json:"picture_url"`
}

type publicUser struct {
	ID         string `json:"id"`
	Email      string `json:"email"`
	Name       string `json:"name"`
	PictureURL string `json:"picture_url"`
}

type authStore interface {
	upsertGoogleUser(context.Context, string, string, string, string) (*familyUser, error)
	createSession(context.Context, string, string, time.Time) error
	getUserBySession(context.Context, string) (*familyUser, error)
	deleteSession(context.Context, string) error
}

type authHandler struct {
	store         authStore
	oauth         *oauth2.Config
	sessionSecret string
	secureCookies bool
}

type googleUserInfo struct {
	Subject       string `json:"sub"`
	Email         string `json:"email"`
	EmailVerified bool   `json:"email_verified"`
	Name          string `json:"name"`
	Picture       string `json:"picture"`
}

func googleOAuthConfig() *oauth2.Config {
	clientID := os.Getenv("FAMILYPLACE_GOOGLE_CLIENT_ID")
	clientSecret := os.Getenv("FAMILYPLACE_GOOGLE_CLIENT_SECRET")
	baseURL := strings.TrimRight(os.Getenv("FAMILYPLACE_BASE_URL"), "/")
	if clientID == "" || clientSecret == "" || baseURL == "" {
		return nil
	}

	return &oauth2.Config{
		ClientID:     clientID,
		ClientSecret: clientSecret,
		RedirectURL:  baseURL + "/auth/google/callback",
		Endpoint:     google.Endpoint,
		Scopes:       []string{"openid", "email", "profile"},
	}
}

func (h *authHandler) begin(w http.ResponseWriter, r *http.Request) {
	if h.oauth == nil || h.store == nil {
		http.Error(w, "Google sign-in is not configured", http.StatusServiceUnavailable)
		return
	}

	state, err := randomToken()
	if err != nil {
		log.Printf("create OAuth state: %v", err)
		http.Error(w, "Unable to start sign-in", http.StatusInternalServerError)
		return
	}

	setAuthCookie(w, stateCookieName, state, stateLifetime, h.secureCookies)
	authURL := h.oauth.AuthCodeURL(
		state,
		oauth2.SetAuthURLParam("prompt", "select_account"),
	)
	http.Redirect(w, r, authURL, http.StatusFound)
}

func (h *authHandler) callback(w http.ResponseWriter, r *http.Request) {
	if h.oauth == nil || h.store == nil {
		http.Error(w, "Google sign-in is not configured", http.StatusServiceUnavailable)
		return
	}

	stateCookie, err := r.Cookie(stateCookieName)
	if err != nil {
		http.Error(w, "Sign-in state is missing", http.StatusBadRequest)
		return
	}

	state := r.URL.Query().Get("state")
	if state == "" || !hmac.Equal([]byte(state), []byte(stateCookie.Value)) {
		http.Error(w, "Sign-in state is invalid", http.StatusBadRequest)
		return
	}
	clearAuthCookie(w, stateCookieName, h.secureCookies)

	code := r.URL.Query().Get("code")
	if code == "" {
		http.Error(w, "Google authorization code is missing", http.StatusBadRequest)
		return
	}

	token, err := h.oauth.Exchange(r.Context(), code)
	if err != nil {
		log.Printf("exchange Google authorization code: %v", err)
		http.Error(w, "Unable to complete Google sign-in", http.StatusUnauthorized)
		return
	}

	client := h.oauth.Client(r.Context(), token)
	response, err := client.Get("https://openidconnect.googleapis.com/v1/userinfo")
	if err != nil {
		log.Printf("fetch Google user info: %v", err)
		http.Error(w, "Unable to read Google account", http.StatusUnauthorized)
		return
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		log.Printf("Google user info returned status %d", response.StatusCode)
		http.Error(w, "Unable to read Google account", http.StatusUnauthorized)
		return
	}

	var info googleUserInfo
	if err := json.NewDecoder(response.Body).Decode(&info); err != nil {
		log.Printf("decode Google user info: %v", err)
		http.Error(w, "Unable to read Google account", http.StatusUnauthorized)
		return
	}
	if info.Subject == "" || info.Email == "" || !info.EmailVerified {
		http.Error(w, "Google account is not verified", http.StatusUnauthorized)
		return
	}

	user, err := h.store.upsertGoogleUser(
		r.Context(),
		info.Subject,
		info.Email,
		info.Name,
		info.Picture,
	)
	if err != nil {
		log.Printf("upsert Google user: %v", err)
		http.Error(w, "Unable to save family account", http.StatusInternalServerError)
		return
	}

	sessionToken, err := randomToken()
	if err != nil {
		log.Printf("create session token: %v", err)
		http.Error(w, "Unable to create session", http.StatusInternalServerError)
		return
	}

	expiresAt := time.Now().Add(sessionLifetime)
	if err := h.store.createSession(
		r.Context(),
		user.ID,
		hashSessionToken(sessionToken, h.sessionSecret),
		expiresAt,
	); err != nil {
		log.Printf("create session: %v", err)
		http.Error(w, "Unable to create session", http.StatusInternalServerError)
		return
	}

	setAuthCookie(w, sessionCookieName, sessionToken, sessionLifetime, h.secureCookies)
	http.Redirect(w, r, "/", http.StatusFound)
}

func (h *authHandler) logout(w http.ResponseWriter, r *http.Request) {
	if h.store == nil {
		http.Error(w, "Sign-out is unavailable", http.StatusServiceUnavailable)
		return
	}

	if cookie, err := r.Cookie(sessionCookieName); err == nil {
		if err := h.store.deleteSession(r.Context(), hashSessionToken(cookie.Value, h.sessionSecret)); err != nil {
			log.Printf("delete session: %v", err)
		}
	}

	clearAuthCookie(w, sessionCookieName, h.secureCookies)
	http.Redirect(w, r, "/", http.StatusFound)
}

func (h *authHandler) me(w http.ResponseWriter, r *http.Request) {
	user := currentUser(r, h.store, h.sessionSecret)
	if user == nil {
		http.Error(w, "Sign-in required", http.StatusUnauthorized)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	public := publicUser{
		ID:         user.ID,
		Email:      user.Email,
		Name:       user.Name,
		PictureURL: user.PictureURL,
	}
	if err := json.NewEncoder(w).Encode(public); err != nil {
		log.Printf("encode current user: %v", err)
	}
}

func currentUser(r *http.Request, store authStore, sessionSecret string) *familyUser {
	if store == nil {
		return nil
	}

	cookie, err := r.Cookie(sessionCookieName)
	if err != nil {
		return nil
	}

	user, err := store.getUserBySession(r.Context(), hashSessionToken(cookie.Value, sessionSecret))
	if err != nil {
		log.Printf("get current user: %v", err)
		return nil
	}
	return user
}

func signInPanel() string {
	return `<a class="google-button" href="/auth/google" aria-label="Continue with Google">
  <span class="google-mark" aria-hidden="true">G</span>
  <span>Continue with Google</span>
</a>`
}

func signedInPanel(user *familyUser) string {
	displayName := user.Name
	if displayName == "" {
		displayName = user.Email
	}

	return fmt.Sprintf(
		`<div class="signed-in-panel">
  <span>Signed in as <strong>%s</strong></span>
  <a href="/auth/logout">Sign out</a>
</div>`,
		html.EscapeString(displayName),
	)
}

func randomToken() (string, error) {
	buffer := make([]byte, 32)
	if _, err := rand.Read(buffer); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(buffer), nil
}

func hashSessionToken(token string, secret string) string {
	if secret == "" {
		digest := sha256.Sum256([]byte(token))
		return hex.EncodeToString(digest[:])
	}

	mac := hmac.New(sha256.New, []byte(secret))
	_, _ = mac.Write([]byte(token))
	return hex.EncodeToString(mac.Sum(nil))
}

func setAuthCookie(w http.ResponseWriter, name string, value string, lifetime time.Duration, secure bool) {
	http.SetCookie(w, &http.Cookie{
		Name:     name,
		Value:    value,
		Path:     "/",
		HttpOnly: true,
		Secure:   secure,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   int(lifetime.Seconds()),
		Expires:  time.Now().Add(lifetime),
	})
}

func clearAuthCookie(w http.ResponseWriter, name string, secure bool) {
	http.SetCookie(w, &http.Cookie{
		Name:     name,
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		Secure:   secure,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   -1,
		Expires:  time.Unix(1, 0),
	})
}

func isSecureBaseURL(baseURL string) bool {
	return strings.HasPrefix(strings.ToLower(baseURL), "https://")
}
