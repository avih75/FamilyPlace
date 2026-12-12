package main

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"golang.org/x/oauth2"
)

type stubPinger struct {
	err error
}

type stubAuthStore struct {
	user        *familyUser
	localUser   *familyUser
	users       []familyUser
	invite      *invitation
	lists       []shoppingList
	list        *shoppingList
	items       []shoppingItem
	permissions shoppingPermissions
	templates   []shoppingTemplate
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(request *http.Request) (*http.Response, error) {
	return f(request)
}

func (s stubAuthStore) Ping(context.Context) error {
	return nil
}

func (s stubAuthStore) upsertGoogleUser(
	context.Context,
	string,
	string,
	string,
	string,
) (*familyUser, error) {
	return s.user, nil
}

func (s stubAuthStore) createSession(context.Context, string, string, time.Time) error {
	return nil
}

func (s stubAuthStore) getUserBySession(context.Context, string) (*familyUser, error) {
	return s.user, nil
}

func (s stubAuthStore) deleteSession(context.Context, string) error {
	return nil
}

func (s stubAuthStore) authenticateLocal(context.Context, string, string) (*familyUser, error) {
	return s.localUser, nil
}

func (s stubAuthStore) listUsers(context.Context) ([]familyUser, error) {
	return s.users, nil
}

func (s stubAuthStore) createLocalUser(context.Context, string, string, string, string) error {
	return nil
}

func (s stubAuthStore) setUserActive(context.Context, string, bool) error {
	return nil
}

func (s stubAuthStore) createInvitation(context.Context, string, string, string, string, time.Time) error {
	return nil
}

func (s stubAuthStore) getInvitation(context.Context, string) (*invitation, error) {
	return s.invite, nil
}

func (s stubAuthStore) createInvitedUser(
	context.Context,
	string,
	string,
	string,
	string,
	string,
) (*familyUser, error) {
	return s.localUser, nil
}

func (s stubAuthStore) listShoppingLists(context.Context, string) ([]shoppingList, error) {
	return s.lists, nil
}

func (s stubAuthStore) createShoppingList(context.Context, string, string, string) (*shoppingList, error) {
	return s.list, nil
}

func (s stubAuthStore) getShoppingList(context.Context, string, string) (*shoppingList, []shoppingItem, shoppingPermissions, error) {
	return s.list, s.items, s.permissions, nil
}

func (s stubAuthStore) addShoppingItem(context.Context, string, string, string, string, string, string, string) error {
	return nil
}

func (s stubAuthStore) updateShoppingItemStatus(context.Context, string, string) error {
	return nil
}

func (s stubAuthStore) deleteShoppingItem(context.Context, string) error {
	return nil
}

func (s stubAuthStore) duplicateShoppingList(context.Context, string, string) (*shoppingList, error) {
	return s.list, nil
}

func (s stubAuthStore) copyShoppingItems(context.Context, string, string, string, []string) error {
	return nil
}

func (s stubAuthStore) shareShoppingList(context.Context, string, string, bool, bool, bool) error {
	return nil
}

func (s stubAuthStore) listShoppingTemplates(context.Context, string) ([]shoppingTemplate, error) {
	return s.templates, nil
}

func (s stubAuthStore) createShoppingTemplate(context.Context, string, string, string, string, string, string) error {
	return nil
}

func (p stubPinger) Ping(context.Context) error {
	return p.err
}

func TestRoot(t *testing.T) {
	request := httptest.NewRequest(http.MethodGet, "/", nil)
	response := httptest.NewRecorder()

	newHandler(stubPinger{}).ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusOK)
	}
	if contentType := response.Header().Get("Content-Type"); contentType != "text/html; charset=utf-8" {
		t.Fatalf("Content-Type = %q, want text/html; charset=utf-8", contentType)
	}
	if !strings.Contains(response.Body.String(), "המשך באמצעות Google") {
		t.Fatal("welcome page does not contain Google sign-in")
	}
	if !strings.Contains(response.Body.String(), "התחברו כדי להיכנס למרחב המשפחתי.") {
		t.Fatal("welcome page does not prompt for sign-in")
	}
	if !strings.Contains(response.Body.String(), `<html lang="he" dir="rtl"`) {
		t.Fatal("welcome page does not default to Hebrew right-to-left layout")
	}
	if !strings.Contains(response.Body.String(), `name="username"`) {
		t.Fatal("welcome page does not contain local sign-in")
	}
	if !strings.Contains(response.Body.String(), `id="family-menu" hidden`) {
		t.Fatal("welcome page exposes the family menu before sign-in")
	}
	if !strings.Contains(response.Body.String(), `title="מזהה בנייה מלא: unknown"`) {
		t.Fatal("welcome page does not localize the full build commit tooltip")
	}
}

func TestLanguageSwitchPersistsPreferenceAndReturnsToPage(t *testing.T) {
	request := httptest.NewRequest(http.MethodGet, "/language?lang=en&return=%2Fshopping", nil)
	response := httptest.NewRecorder()

	newHandler(stubPinger{}).ServeHTTP(response, request)

	if response.Code != http.StatusSeeOther {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusSeeOther)
	}
	if location := response.Header().Get("Location"); location != "/shopping" {
		t.Fatalf("Location = %q, want /shopping", location)
	}
	for _, cookie := range response.Result().Cookies() {
		if cookie.Name == languageCookieName {
			if cookie.Value != "en" || cookie.MaxAge <= 0 {
				t.Fatalf("language cookie = %#v, want persistent English preference", cookie)
			}
			return
		}
	}
	t.Fatal("language preference cookie was not set")
}

func TestLanguageSwitchRejectsExternalReturnURL(t *testing.T) {
	for _, returnURL := range []string{
		"https%3A%2F%2Fexample.com",
		"%2F%2Fexample.com",
		"%2F%5C%5Cexample.com",
	} {
		request := httptest.NewRequest(http.MethodGet, "/language?lang=he&return="+returnURL, nil)
		response := httptest.NewRecorder()

		newHandler(stubPinger{}).ServeHTTP(response, request)

		if location := response.Header().Get("Location"); location != "/" {
			t.Errorf("return %q redirected to %q, want /", returnURL, location)
		}
	}
}

func TestRootRendersWelcomeMenu(t *testing.T) {
	store := stubAuthStore{
		user: &familyUser{ID: "user-1", Name: "Family member", Active: true},
	}
	request := httptest.NewRequest(http.MethodGet, "/", nil)
	request.AddCookie(&http.Cookie{Name: sessionCookieName, Value: "session-token"})
	request.AddCookie(&http.Cookie{Name: languageCookieName, Value: "en"})
	response := httptest.NewRecorder()

	newHandlerWithAuth(store, store, nil, "test-secret").ServeHTTP(response, request)

	body := response.Body.String()
	if strings.Contains(body, `id="family-menu" hidden`) {
		t.Fatal("signed-in welcome page hides the family menu")
	}
	for _, feature := range []string{
		"Shopping Lists",
		"Car Reservations",
		"Family Events",
		"Shared Notes",
		"Notifications",
		"Family Members",
		"Store Comparison",
	} {
		if !strings.Contains(body, feature) {
			t.Errorf("welcome page does not contain %q", feature)
		}
	}

	for _, adaptiveSignal := range []string{
		`data-device="desktop"`,
		`navigator.userAgentData`,
		`matchMedia("(pointer: coarse)")`,
		`Phone layout`,
		`Desktop layout`,
	} {
		if !strings.Contains(body, adaptiveSignal) {
			t.Errorf("welcome page does not contain adaptive signal %q", adaptiveSignal)
		}
	}
}

func TestWelcomePageRendersVersionAndCommit(t *testing.T) {
	rendered, err := renderWelcomePage("en", "1.2.3", "abcdef123456", signInPanel("csrf", "en"), false, "/")
	if err != nil {
		t.Fatalf("render welcome page: %v", err)
	}
	page := string(rendered)

	for _, buildInfo := range []string{
		`aria-label="Application version"`,
		`title="Full build commit: abcdef123456"`,
		"Version 1.2.3 · abcdef1",
	} {
		if !strings.Contains(page, buildInfo) {
			t.Errorf("welcome page does not contain build info %q", buildInfo)
		}
	}
	if !strings.Contains(page, `id="family-menu" hidden`) {
		t.Fatal("unauthenticated welcome page does not hide the family menu")
	}
}

func TestLocalLoginCreatesSession(t *testing.T) {
	store := stubAuthStore{
		localUser: &familyUser{
			ID:       "local-admin",
			Username: "admin",
			Name:     "Admin",
			Role:     "admin",
			Active:   true,
		},
	}
	handler := newHandlerWithAuth(store, store, nil, "test-secret")
	form := url.Values{
		"csrf":     {"csrf-token"},
		"username": {"admin"},
		"password": {"admin"},
	}
	request := httptest.NewRequest(
		http.MethodPost,
		"/auth/local",
		strings.NewReader(form.Encode()),
	)
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	request.AddCookie(&http.Cookie{Name: csrfCookieName, Value: "csrf-token"})
	response := httptest.NewRecorder()

	handler.ServeHTTP(response, request)

	if response.Code != http.StatusFound {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusFound)
	}
	for _, cookie := range response.Result().Cookies() {
		if cookie.Name == sessionCookieName {
			return
		}
	}
	t.Fatal("session cookie was not set")
}

func TestAdminUsersPage(t *testing.T) {
	store := stubAuthStore{
		user: &familyUser{
			ID:       "local-admin",
			Username: "admin",
			Name:     "Admin",
			Role:     "admin",
			Active:   true,
		},
		users: []familyUser{
			{
				ID:       "local-admin",
				Username: "admin",
				Name:     "Admin",
				Role:     "admin",
				Active:   true,
			},
		},
	}
	handler := newHandlerWithAuth(store, store, nil, "test-secret")
	request := httptest.NewRequest(http.MethodGet, "/admin/users", nil)
	request.AddCookie(&http.Cookie{Name: sessionCookieName, Value: "session-token"})
	request.AddCookie(&http.Cookie{Name: languageCookieName, Value: "en"})
	response := httptest.NewRecorder()

	handler.ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusOK)
	}
	body := response.Body.String()
	if !strings.Contains(body, "User management") || !strings.Contains(body, "Invite a family user") {
		t.Fatal("admin user management page was not rendered")
	}
}

func TestSignupPage(t *testing.T) {
	store := stubAuthStore{
		invite: &invitation{
			Email:     "dana@example.test",
			Role:      "member",
			ExpiresAt: time.Now().Add(time.Hour),
		},
	}
	handler := newHandlerWithAuth(store, store, nil, "test-secret")
	request := httptest.NewRequest(http.MethodGet, "/signup?token=test-token", nil)
	response := httptest.NewRecorder()

	handler.ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusOK)
	}
	body := response.Body.String()
	if !strings.Contains(body, "dana@example.test") || !strings.Contains(body, `name="phone"`) {
		t.Fatal("signup page was not rendered")
	}
}

func TestSignupCreatesSession(t *testing.T) {
	store := stubAuthStore{
		localUser: &familyUser{
			ID:       "invited-user",
			Username: "dana",
			Name:     "Dana",
			Role:     "member",
			Active:   true,
			Phone:    "050-1234567",
		},
	}
	handler := newHandlerWithAuth(store, store, nil, "test-secret")
	form := url.Values{
		"csrf":     {"csrf-token"},
		"token":    {"test-token"},
		"username": {"dana"},
		"name":     {"Dana"},
		"password": {"password123"},
		"phone":    {"050-1234567"},
	}
	request := httptest.NewRequest(
		http.MethodPost,
		"/auth/signup",
		strings.NewReader(form.Encode()),
	)
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	request.AddCookie(&http.Cookie{Name: csrfCookieName, Value: "csrf-token"})
	response := httptest.NewRecorder()

	handler.ServeHTTP(response, request)

	if response.Code != http.StatusFound {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusFound)
	}
	for _, cookie := range response.Result().Cookies() {
		if cookie.Name == sessionCookieName {
			return
		}
	}
	t.Fatal("session cookie was not set")
}

func TestShoppingIndex(t *testing.T) {
	store := stubAuthStore{
		user: &familyUser{
			ID:     "member-1",
			Name:   "Dana",
			Role:   "member",
			Active: true,
		},
		lists: []shoppingList{
			{
				ID:       "list-1",
				Name:     "Weekly groceries",
				ListType: "mixed",
			},
		},
	}
	handler := newHandlerWithAuth(store, store, nil, "test-secret")
	request := httptest.NewRequest(http.MethodGet, "/shopping?created=1", nil)
	request.AddCookie(&http.Cookie{Name: sessionCookieName, Value: "session-token"})
	request.AddCookie(&http.Cookie{Name: languageCookieName, Value: "en"})
	response := httptest.NewRecorder()

	handler.ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusOK)
	}
	if !strings.Contains(response.Body.String(), "Weekly groceries") {
		t.Fatal("shopping index does not contain list")
	}
	if !strings.Contains(response.Body.String(), "Shopping list created.") {
		t.Fatal("shopping index does not confirm list creation")
	}
}

func TestShoppingIndexRendersHebrewTypes(t *testing.T) {
	store := stubAuthStore{
		user: &familyUser{
			ID:     "member-1",
			Name:   "Dana",
			Role:   "member",
			Active: true,
		},
	}
	request := httptest.NewRequest(http.MethodGet, "/shopping", nil)
	request.AddCookie(&http.Cookie{Name: sessionCookieName, Value: "session-token"})
	response := httptest.NewRecorder()

	newHandlerWithAuth(store, store, nil, "test-secret").ServeHTTP(response, request)

	body := response.Body.String()
	if !strings.Contains(body, `<html lang="he" dir="rtl">`) {
		t.Fatal("shopping page does not default to Hebrew right-to-left layout")
	}
	if !strings.Contains(body, `<option value="grocery">מכולת</option>`) ||
		!strings.Contains(body, `<option value="supermarket">סופרמרקט</option>`) {
		t.Fatal("shopping page does not render the Hebrew list types")
	}
}

func TestCreateShoppingListRedirectsToIndex(t *testing.T) {
	store := stubAuthStore{
		user: &familyUser{
			ID:     "member-1",
			Name:   "Dana",
			Role:   "member",
			Active: true,
		},
		list: &shoppingList{ID: "new-list", Name: "Weekly groceries", ListType: "grocery"},
	}
	handler := newHandlerWithAuth(store, store, nil, "test-secret")
	form := url.Values{
		"csrf":      {"csrf-token"},
		"name":      {"Weekly groceries"},
		"list_type": {"grocery"},
	}
	request := httptest.NewRequest(http.MethodPost, "/shopping/lists", strings.NewReader(form.Encode()))
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	request.AddCookie(&http.Cookie{Name: sessionCookieName, Value: "session-token"})
	request.AddCookie(&http.Cookie{Name: csrfCookieName, Value: "csrf-token"})
	response := httptest.NewRecorder()

	handler.ServeHTTP(response, request)

	if response.Code != http.StatusSeeOther {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusSeeOther)
	}
	if location := response.Header().Get("Location"); location != "/shopping?created=1" {
		t.Fatalf("Location = %q, want /shopping?created=1", location)
	}
}

func TestValidListType(t *testing.T) {
	for _, listType := range []string{"grocery", "supermarket", "household", "electric", "beauty", "mixed", "other"} {
		if !validListType(listType) {
			t.Errorf("validListType(%q) = false", listType)
		}
	}
	if validListType("unknown") {
		t.Fatal("validListType(unknown) = true")
	}
}

func TestGoogleSignInRedirect(t *testing.T) {
	config := &oauth2.Config{
		ClientID:    "test-client",
		RedirectURL: "http://example.test/auth/google/callback",
		Endpoint: oauth2.Endpoint{
			AuthURL: "https://accounts.example.test/auth",
		},
	}
	store := stubAuthStore{}
	handler := newHandlerWithAuth(store, store, config, "test-secret")
	request := httptest.NewRequest(http.MethodGet, "/auth/google", nil)
	response := httptest.NewRecorder()

	handler.ServeHTTP(response, request)

	if response.Code != http.StatusFound {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusFound)
	}
	if location := response.Header().Get("Location"); !strings.Contains(location, "accounts.example.test/auth") {
		t.Fatalf("Location = %q, want Google authorization URL", location)
	}
	if cookies := response.Result().Cookies(); len(cookies) == 0 || cookies[0].Name != stateCookieName {
		t.Fatal("OAuth state cookie was not set")
	}
}

func TestGoogleCallbackRejectsInvalidState(t *testing.T) {
	config := &oauth2.Config{
		ClientID:    "test-client",
		RedirectURL: "http://example.test/auth/google/callback",
		Endpoint: oauth2.Endpoint{
			AuthURL: "https://accounts.example.test/auth",
		},
	}
	store := stubAuthStore{}
	handler := newHandlerWithAuth(store, store, config, "test-secret")
	request := httptest.NewRequest(http.MethodGet, "/auth/google/callback?state=invalid&code=test", nil)
	request.AddCookie(&http.Cookie{Name: stateCookieName, Value: "expected"})
	response := httptest.NewRecorder()

	handler.ServeHTTP(response, request)

	if response.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusBadRequest)
	}
}

func TestGoogleCallbackCreatesSession(t *testing.T) {
	config := &oauth2.Config{
		ClientID:     "test-client",
		ClientSecret: "test-secret",
		RedirectURL:  "http://example.test/auth/google/callback",
		Endpoint: oauth2.Endpoint{
			AuthURL:  "https://accounts.example.test/auth",
			TokenURL: "https://accounts.example.test/token",
		},
	}
	store := stubAuthStore{
		user: &familyUser{
			ID:            "user-1",
			GoogleSubject: "google-1",
			Email:         "dana@example.test",
			Name:          "Dana",
		},
	}
	handler := newHandlerWithAuth(store, store, config, "test-secret")
	request := httptest.NewRequest(
		http.MethodGet,
		"/auth/google/callback?state=expected&code=test-code",
		nil,
	)
	request.AddCookie(&http.Cookie{Name: stateCookieName, Value: "expected"})

	transport := roundTripFunc(func(request *http.Request) (*http.Response, error) {
		var body string
		switch request.URL.Host {
		case "accounts.example.test":
			body = `{"access_token":"access-token","token_type":"Bearer","expires_in":3600}`
		case "openidconnect.googleapis.com":
			body = `{"sub":"google-1","email":"dana@example.test","email_verified":true,"name":"Dana","picture":"https://example.test/dana.jpg"}`
		default:
			return nil, errors.New("unexpected OAuth request")
		}

		return &http.Response{
			StatusCode: http.StatusOK,
			Header:     http.Header{"Content-Type": []string{"application/json"}},
			Body:       io.NopCloser(strings.NewReader(body)),
			Request:    request,
		}, nil
	})
	request = request.WithContext(context.WithValue(
		request.Context(),
		oauth2.HTTPClient,
		&http.Client{Transport: transport},
	))
	response := httptest.NewRecorder()

	handler.ServeHTTP(response, request)

	if response.Code != http.StatusFound {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusFound)
	}
	cookies := response.Result().Cookies()
	for _, cookie := range cookies {
		if cookie.Name == sessionCookieName {
			return
		}
	}
	t.Fatal("session cookie was not set")
}

func TestRootShowsSignedInUser(t *testing.T) {
	store := stubAuthStore{
		user: &familyUser{
			ID:    "user-1",
			Name:  "Dana",
			Email: "dana@example.test",
		},
	}
	handler := newHandlerWithAuth(store, store, nil, "test-secret")
	request := httptest.NewRequest(http.MethodGet, "/", nil)
	request.AddCookie(&http.Cookie{Name: sessionCookieName, Value: "session-token"})
	request.AddCookie(&http.Cookie{Name: languageCookieName, Value: "en"})
	response := httptest.NewRecorder()

	handler.ServeHTTP(response, request)

	body := response.Body.String()
	if !strings.Contains(body, "Signed in as") || !strings.Contains(body, "Dana") {
		t.Fatal("welcome page does not show signed-in user")
	}
	if !strings.Contains(body, "Sign out") {
		t.Fatal("welcome page does not show sign-out action")
	}
}

func TestLive(t *testing.T) {
	request := httptest.NewRequest(http.MethodGet, "/health/live", nil)
	response := httptest.NewRecorder()

	newHandler(stubPinger{}).ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusOK)
	}
}

func TestReady(t *testing.T) {
	request := httptest.NewRequest(http.MethodGet, "/health/ready", nil)
	response := httptest.NewRecorder()

	newHandler(stubPinger{}).ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusOK)
	}
}

func TestReadyReturnsUnavailableWhenDatabaseFails(t *testing.T) {
	request := httptest.NewRequest(http.MethodGet, "/health/ready", nil)
	response := httptest.NewRecorder()

	newHandler(stubPinger{err: errors.New("database failure")}).ServeHTTP(response, request)

	if response.Code != http.StatusServiceUnavailable {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusServiceUnavailable)
	}
}
