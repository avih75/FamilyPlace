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

	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"
	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
)

const (
	sessionCookieName = "familyplace_session"
	stateCookieName   = "familyplace_oauth_state"
	csrfCookieName    = "familyplace_csrf"
	sessionLifetime   = 30 * 24 * time.Hour
	stateLifetime     = 10 * time.Minute
	csrfLifetime      = 12 * time.Hour
)

type familyUser struct {
	ID            string `json:"id"`
	GoogleSubject string `json:"google_subject"`
	Email         string `json:"email"`
	Name          string `json:"name"`
	PictureURL    string `json:"picture_url"`
	Username      string `json:"username"`
	Role          string `json:"role"`
	Active        bool   `json:"active"`
	Phone         string `json:"phone"`
}

type publicUser struct {
	ID         string `json:"id"`
	Email      string `json:"email"`
	Name       string `json:"name"`
	PictureURL string `json:"picture_url"`
	Username   string `json:"username"`
	Role       string `json:"role"`
	Active     bool   `json:"active"`
	Phone      string `json:"phone"`
}

type authStore interface {
	upsertGoogleUser(context.Context, string, string, string, string) (*familyUser, error)
	createSession(context.Context, string, string, time.Time) error
	getUserBySession(context.Context, string) (*familyUser, error)
	deleteSession(context.Context, string) error
	authenticateLocal(context.Context, string, string) (*familyUser, error)
	listUsers(context.Context) ([]familyUser, error)
	createLocalUser(context.Context, string, string, string, string) error
	setUserActive(context.Context, string, bool) error
	createInvitation(context.Context, string, string, string, string, time.Time) error
	getInvitation(context.Context, string) (*invitation, error)
	createInvitedUser(context.Context, string, string, string, string, string) (*familyUser, error)
}

type invitation struct {
	Email     string
	Role      string
	InvitedBy string
	ExpiresAt time.Time
	Accepted  bool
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
		localizedError(w, r, "Google sign-in is not configured", http.StatusServiceUnavailable)
		return
	}

	state, err := randomToken()
	if err != nil {
		log.Printf("create OAuth state: %v", err)
		localizedError(w, r, "Unable to start sign-in", http.StatusInternalServerError)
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
		localizedError(w, r, "Google sign-in is not configured", http.StatusServiceUnavailable)
		return
	}

	stateCookie, err := r.Cookie(stateCookieName)
	if err != nil {
		localizedError(w, r, "Sign-in state is missing", http.StatusBadRequest)
		return
	}

	state := r.URL.Query().Get("state")
	if state == "" || !hmac.Equal([]byte(state), []byte(stateCookie.Value)) {
		localizedError(w, r, "Sign-in state is invalid", http.StatusBadRequest)
		return
	}
	clearAuthCookie(w, stateCookieName, h.secureCookies)

	code := r.URL.Query().Get("code")
	if code == "" {
		localizedError(w, r, "Google authorization code is missing", http.StatusBadRequest)
		return
	}

	token, err := h.oauth.Exchange(r.Context(), code)
	if err != nil {
		log.Printf("exchange Google authorization code: %v", err)
		localizedError(w, r, "Unable to complete Google sign-in", http.StatusUnauthorized)
		return
	}

	client := h.oauth.Client(r.Context(), token)
	response, err := client.Get("https://openidconnect.googleapis.com/v1/userinfo")
	if err != nil {
		log.Printf("fetch Google user info: %v", err)
		localizedError(w, r, "Unable to read Google account", http.StatusUnauthorized)
		return
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		log.Printf("Google user info returned status %d", response.StatusCode)
		localizedError(w, r, "Unable to read Google account", http.StatusUnauthorized)
		return
	}

	var info googleUserInfo
	if err := json.NewDecoder(response.Body).Decode(&info); err != nil {
		log.Printf("decode Google user info: %v", err)
		localizedError(w, r, "Unable to read Google account", http.StatusUnauthorized)
		return
	}
	if info.Subject == "" || info.Email == "" || !info.EmailVerified {
		localizedError(w, r, "Google account is not verified", http.StatusUnauthorized)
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
		localizedError(w, r, "Unable to save family account", http.StatusInternalServerError)
		return
	}

	if err := h.startSession(w, r, user); err != nil {
		log.Printf("create session: %v", err)
		localizedError(w, r, "Unable to create session", http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, "/", http.StatusFound)
}

func (h *authHandler) localLogin(w http.ResponseWriter, r *http.Request) {
	if h.store == nil {
		localizedError(w, r, "Local sign-in is unavailable", http.StatusServiceUnavailable)
		return
	}
	if !validCSRF(r) {
		localizedError(w, r, "Sign-in request is invalid", http.StatusForbidden)
		return
	}

	username := strings.TrimSpace(r.FormValue("username"))
	password := r.FormValue("password")
	if username == "" || password == "" {
		localizedError(w, r, "Username and password are required", http.StatusBadRequest)
		return
	}

	user, err := h.store.authenticateLocal(r.Context(), username, password)
	if err != nil {
		log.Printf("authenticate local user: %v", err)
		localizedError(w, r, "Unable to sign in", http.StatusInternalServerError)
		return
	}
	if user == nil {
		localizedError(w, r, "Invalid username or password", http.StatusUnauthorized)
		return
	}

	if err := h.startSession(w, r, user); err != nil {
		log.Printf("create local session: %v", err)
		localizedError(w, r, "Unable to create session", http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, "/", http.StatusFound)
}

func (h *authHandler) signupPage(w http.ResponseWriter, r *http.Request) {
	token := r.URL.Query().Get("token")
	if token == "" {
		localizedError(w, r, "Invitation token is missing", http.StatusBadRequest)
		return
	}

	invite, err := h.store.getInvitation(r.Context(), hashInvitationToken(token))
	if err != nil {
		log.Printf("get invitation: %v", err)
		localizedError(w, r, "Unable to load invitation", http.StatusInternalServerError)
		return
	}
	if invite == nil || invite.Accepted || time.Now().After(invite.ExpiresAt) {
		localizedError(w, r, "Invitation is invalid or expired", http.StatusBadRequest)
		return
	}

	csrfToken, err := randomToken()
	if err != nil {
		localizedError(w, r, "Unable to load signup", http.StatusInternalServerError)
		return
	}
	setAuthCookie(w, csrfCookieName, csrfToken, csrfLifetime, h.secureCookies)
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := signupTemplate.Execute(w, signupData{
		Email:     invite.Email,
		Token:     token,
		CSRFToken: csrfToken,
		Lang:      languageFromRequest(r),
		ReturnURL: languageReturnURL(r),
	}); err != nil {
		log.Printf("render signup page: %v", err)
	}
}

func (h *authHandler) signup(w http.ResponseWriter, r *http.Request) {
	if h.store == nil || !validCSRF(r) {
		localizedError(w, r, "Signup request is invalid", http.StatusForbidden)
		return
	}

	token := r.FormValue("token")
	username := strings.TrimSpace(r.FormValue("username"))
	name := strings.TrimSpace(r.FormValue("name"))
	password := r.FormValue("password")
	phone := strings.TrimSpace(r.FormValue("phone"))

	if token == "" || username == "" || name == "" || password == "" || phone == "" {
		localizedError(w, r, "All signup fields are required", http.StatusBadRequest)
		return
	}
	if len(password) < 8 {
		localizedError(w, r, "Password must contain at least 8 characters", http.StatusBadRequest)
		return
	}

	user, err := h.store.createInvitedUser(
		r.Context(),
		hashInvitationToken(token),
		username,
		password,
		name,
		phone,
	)
	if err != nil {
		log.Printf("create invited user: %v", err)
		localizedError(w, r, "Unable to create account", http.StatusBadRequest)
		return
	}
	if err := h.startSession(w, r, user); err != nil {
		log.Printf("create invited user session: %v", err)
		localizedError(w, r, "Unable to create session", http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, "/", http.StatusFound)
}

func (h *authHandler) startSession(w http.ResponseWriter, r *http.Request, user *familyUser) error {
	sessionToken, err := randomToken()
	if err != nil {
		return fmt.Errorf("create session token: %w", err)
	}

	expiresAt := time.Now().Add(sessionLifetime)
	if err := h.store.createSession(
		r.Context(),
		user.ID,
		hashSessionToken(sessionToken, h.sessionSecret),
		expiresAt,
	); err != nil {
		return err
	}

	setAuthCookie(w, sessionCookieName, sessionToken, sessionLifetime, h.secureCookies)
	return nil
}

func (h *authHandler) logout(w http.ResponseWriter, r *http.Request) {
	if h.store == nil {
		localizedError(w, r, "Sign-out is unavailable", http.StatusServiceUnavailable)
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
		localizedError(w, r, "Sign-in required", http.StatusUnauthorized)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	public := publicUser{
		ID:         user.ID,
		Email:      user.Email,
		Name:       user.Name,
		PictureURL: user.PictureURL,
		Username:   user.Username,
		Role:       user.Role,
		Active:     user.Active,
		Phone:      user.Phone,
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

func signInPanel(csrfToken string, language string) string {
	return fmt.Sprintf(`<div class="auth-options">
<p class="sign-in-prompt">%s</p>
<a class="google-button" href="/auth/google" aria-label="%s">
  <span class="google-mark" aria-hidden="true">G</span>
  <span>%s</span>
</a>
<div class="auth-divider"><span>%s</span></div>
<form class="local-login" action="/auth/local" method="post">
  <input type="hidden" name="csrf" value="%s">
  <label>
    <span>%s</span>
    <input name="username" autocomplete="username" required>
  </label>
  <label>
    <span>%s</span>
    <input name="password" type="password" autocomplete="current-password" required>
  </label>
  <button type="submit">%s</button>
</form>
</div>`,
		html.EscapeString(translate(language, "Sign in to access your family workspace.")),
		html.EscapeString(translate(language, "Continue with Google")),
		html.EscapeString(translate(language, "Continue with Google")),
		html.EscapeString(translate(language, "or use a local account")),
		html.EscapeString(csrfToken),
		html.EscapeString(translate(language, "Username")),
		html.EscapeString(translate(language, "Password")),
		html.EscapeString(translate(language, "Sign in")),
	)
}

func signedInPanel(user *familyUser, language string) string {
	displayName := user.Name
	if displayName == "" {
		displayName = user.Email
	}

	adminLink := ""
	if user.Role == "admin" {
		adminLink = fmt.Sprintf(
			`<a href="/admin/users">%s</a>`,
			html.EscapeString(translate(language, "Manage users")),
		)
	}

	return fmt.Sprintf(
		`<div class="signed-in-panel">
  <span>%s <strong>%s</strong></span>
  %s
  <a href="/auth/logout">%s</a>
</div>`,
		html.EscapeString(translate(language, "Signed in as")),
		html.EscapeString(displayName),
		adminLink,
		html.EscapeString(translate(language, "Sign out")),
	)
}

func validCSRF(r *http.Request) bool {
	cookie, err := r.Cookie(csrfCookieName)
	if err != nil {
		return false
	}
	return hmac.Equal([]byte(r.FormValue("csrf")), []byte(cookie.Value))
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

func hashInvitationToken(token string) string {
	digest := sha256.Sum256([]byte(token))
	return hex.EncodeToString(digest[:])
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

func seedLocalAdmin(ctx context.Context, pool *pgxpool.Pool) error {
	passwordHash, err := bcrypt.GenerateFromPassword([]byte("admin"), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("hash local admin password: %w", err)
	}

	if _, err := pool.Exec(ctx, `
INSERT INTO users (
    id,
    google_subject,
    email,
    name,
    username,
    password_hash,
    role,
    auth_provider,
    is_active
)
VALUES (
    'local-admin',
    'local:admin',
    'admin@local.familyplace',
    'Admin',
    'admin',
    $1,
    'admin',
    'local',
    TRUE
)
ON CONFLICT (google_subject) DO UPDATE SET
    password_hash = EXCLUDED.password_hash,
    role = 'admin',
    is_active = TRUE,
    name = 'Admin'`,
		string(passwordHash),
	); err != nil {
		return fmt.Errorf("seed local admin: %w", err)
	}
	return nil
}
