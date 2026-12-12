package main

import (
	"bytes"
	"context"
	_ "embed"
	"errors"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/oauth2"
)

//go:embed static/index.html
var welcomePage []byte

var welcomeTemplate = parseUITemplate("welcome", welcomePage)

var (
	version = "dev"
	commit  = "unknown"
)

type welcomePageData struct {
	Lang        string
	ReturnURL   string
	Version     string
	Commit      string
	ShortCommit string
	AuthPanel   template.HTML
	ShowMenu    bool
}

type pinger interface {
	Ping(context.Context) error
}

func main() {
	ctx := context.Background()

	if len(os.Args) > 1 {
		switch os.Args[1] {
		case "migrate":
			if err := migrate(ctx, os.Getenv("FAMILYPLACE_DATABASE_URL")); err != nil {
				log.Fatalf("migration failed: %v", err)
			}
			log.Println("migration completed")
			return
		default:
			log.Fatalf("unknown command: %s", os.Args[1])
		}
	}

	databaseURL := os.Getenv("FAMILYPLACE_DATABASE_URL")
	pool, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		log.Fatalf("create database pool: %v", err)
	}
	defer pool.Close()
	store := &postgresStore{pool: pool}

	port := os.Getenv("FAMILYPLACE_PORT")
	if port == "" {
		port = "8080"
	}

	server := &http.Server{
		Addr: ":" + port,
		Handler: newHandlerWithAuth(
			store,
			store,
			googleOAuthConfig(),
			os.Getenv("FAMILYPLACE_SESSION_SECRET"),
		),
		ReadHeaderTimeout: 5 * time.Second,
	}

	log.Printf("FamilyPlace server listening on port %s", port)
	if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatalf("serve: %v", err)
	}
}

func newHandler(database pinger) http.Handler {
	return newHandlerWithAuth(database, nil, nil, "")
}

func newHandlerWithAuth(
	database pinger,
	store authStore,
	oauth *oauth2.Config,
	sessionSecret string,
) http.Handler {
	auth := &authHandler{
		store:         store,
		oauth:         oauth,
		sessionSecret: sessionSecret,
		secureCookies: isSecureBaseURL(os.Getenv("FAMILYPLACE_BASE_URL")),
	}
	shoppingStore, _ := store.(shoppingStore)
	shopping := &shoppingHandler{
		store:         shoppingStore,
		auth:          store,
		sessionSecret: sessionSecret,
		secureCookies: auth.secureCookies,
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		csrfToken, err := randomToken()
		if err != nil {
			log.Printf("create root CSRF token: %v", err)
			localizedError(w, r, "Unable to load FamilyPlace", http.StatusInternalServerError)
			return
		}
		setAuthCookie(w, csrfCookieName, csrfToken, csrfLifetime, auth.secureCookies)
		language := languageFromRequest(r)
		panel := signInPanel(csrfToken, language)
		showMenu := false
		if user := currentUser(r, store, sessionSecret); user != nil {
			panel = signedInPanel(user, language)
			showMenu = true
		}
		page, err := renderWelcomePage(
			language,
			version,
			commit,
			panel,
			showMenu,
			languageReturnURL(r),
		)
		if err != nil {
			log.Printf("render welcome page: %v", err)
			localizedError(w, r, "Unable to load FamilyPlace", http.StatusInternalServerError)
			return
		}
		if _, err := w.Write(page); err != nil {
			log.Printf("write welcome page: %v", err)
		}
	})
	mux.HandleFunc("GET /language", func(w http.ResponseWriter, r *http.Request) {
		setLanguage(w, r, auth.secureCookies)
	})
	mux.HandleFunc("GET /health/live", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
	mux.HandleFunc("GET /health/ready", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()

		if err := database.Ping(ctx); err != nil {
			http.Error(w, "database unavailable", http.StatusServiceUnavailable)
			return
		}
		w.WriteHeader(http.StatusOK)
	})
	mux.HandleFunc("GET /auth/google", auth.begin)
	mux.HandleFunc("GET /auth/google/callback", auth.callback)
	mux.HandleFunc("GET /auth/logout", auth.logout)
	mux.HandleFunc("GET /auth/me", auth.me)
	mux.HandleFunc("GET /signup", auth.signupPage)
	mux.HandleFunc("POST /auth/signup", auth.signup)
	mux.HandleFunc("POST /auth/local", auth.localLogin)
	mux.HandleFunc("GET /admin/users", auth.adminUsers)
	mux.HandleFunc("POST /admin/users/invite", auth.inviteLocalUser)
	mux.HandleFunc("POST /admin/users", auth.createLocalUser)
	mux.HandleFunc("POST /admin/users/{id}/active", auth.setUserActive)
	mux.HandleFunc("GET /shopping", shopping.index)
	mux.HandleFunc("POST /shopping/lists", shopping.createList)
	mux.HandleFunc("GET /shopping/lists/{id}", shopping.viewList)
	mux.HandleFunc("POST /shopping/lists/{id}/items", shopping.addItem)
	mux.HandleFunc("POST /shopping/lists/{id}/items/{itemId}/status", shopping.updateStatus)
	mux.HandleFunc("POST /shopping/lists/{id}/duplicate", shopping.duplicateList)
	mux.HandleFunc("POST /shopping/lists/{id}/copy", shopping.copyItems)
	mux.HandleFunc("POST /shopping/lists/{id}/share", shopping.shareList)
	mux.HandleFunc("GET /shopping/templates", shopping.templates)
	mux.HandleFunc("POST /shopping/templates", shopping.createTemplate)
	return mux
}

func renderWelcomePage(language string, appVersion string, appCommit string, authPanel string, showMenu bool, returnURL string) ([]byte, error) {
	var page bytes.Buffer
	err := welcomeTemplate.Execute(&page, welcomePageData{
		Lang:        language,
		ReturnURL:   returnURL,
		Version:     appVersion,
		Commit:      appCommit,
		ShortCommit: shortCommit(appCommit),
		AuthPanel:   template.HTML(authPanel),
		ShowMenu:    showMenu,
	})
	if err != nil {
		return nil, fmt.Errorf("execute welcome page template: %w", err)
	}
	return page.Bytes(), nil
}

func shortCommit(appCommit string) string {
	const shortCommitLength = 7
	if len(appCommit) > shortCommitLength {
		return appCommit[:shortCommitLength]
	}
	return appCommit
}

func migrate(ctx context.Context, databaseURL string) error {
	if databaseURL == "" {
		return errors.New("FAMILYPLACE_DATABASE_URL is required")
	}

	pool, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		return fmt.Errorf("create database pool: %w", err)
	}
	defer pool.Close()

	if err := pool.Ping(ctx); err != nil {
		return fmt.Errorf("connect to database: %w", err)
	}

	const migration = `
CREATE TABLE IF NOT EXISTS schema_migrations (
    version TEXT PRIMARY KEY,
    applied_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
INSERT INTO schema_migrations (version)
VALUES ('0001_initial')
ON CONFLICT (version) DO NOTHING;

CREATE TABLE IF NOT EXISTS users (
    id TEXT PRIMARY KEY,
    google_subject TEXT NOT NULL UNIQUE,
    email TEXT NOT NULL UNIQUE,
    name TEXT NOT NULL DEFAULT '',
    picture_url TEXT NOT NULL DEFAULT '',
    username TEXT,
    password_hash TEXT,
    role TEXT NOT NULL DEFAULT 'member',
    auth_provider TEXT NOT NULL DEFAULT 'google',
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

ALTER TABLE users ADD COLUMN IF NOT EXISTS username TEXT;
ALTER TABLE users ADD COLUMN IF NOT EXISTS password_hash TEXT;
ALTER TABLE users ADD COLUMN IF NOT EXISTS role TEXT NOT NULL DEFAULT 'member';
ALTER TABLE users ADD COLUMN IF NOT EXISTS auth_provider TEXT NOT NULL DEFAULT 'google';
ALTER TABLE users ADD COLUMN IF NOT EXISTS is_active BOOLEAN NOT NULL DEFAULT TRUE;
ALTER TABLE users ADD COLUMN IF NOT EXISTS phone TEXT NOT NULL DEFAULT '';

CREATE UNIQUE INDEX IF NOT EXISTS users_username_idx ON users(username) WHERE username IS NOT NULL;

CREATE TABLE IF NOT EXISTS sessions (
    token_hash TEXT PRIMARY KEY,
    user_id TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    expires_at TIMESTAMPTZ NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS sessions_user_id_idx ON sessions(user_id);
CREATE INDEX IF NOT EXISTS sessions_expires_at_idx ON sessions(expires_at);

CREATE TABLE IF NOT EXISTS invitations (
    token_hash TEXT PRIMARY KEY,
    email TEXT NOT NULL,
    role TEXT NOT NULL DEFAULT 'member',
    invited_by TEXT NOT NULL REFERENCES users(id),
    expires_at TIMESTAMPTZ NOT NULL,
    accepted_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS invitations_email_idx ON invitations(email);

INSERT INTO schema_migrations (version)
VALUES ('0002_google_users')
ON CONFLICT (version) DO NOTHING;

INSERT INTO schema_migrations (version)
VALUES ('0003_local_admin')
ON CONFLICT (version) DO NOTHING;

INSERT INTO schema_migrations (version)
VALUES ('0004_invitations')
ON CONFLICT (version) DO NOTHING;

CREATE TABLE IF NOT EXISTS shopping_lists (
    id TEXT PRIMARY KEY,
    name TEXT NOT NULL,
    list_type TEXT NOT NULL CHECK (list_type IN ('grocery', 'supermarket', 'household', 'electric', 'beauty', 'mixed', 'other')),
    owner_id TEXT NOT NULL REFERENCES users(id),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS shopping_list_members (
    list_id TEXT NOT NULL REFERENCES shopping_lists(id) ON DELETE CASCADE,
    user_id TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    can_add BOOLEAN NOT NULL DEFAULT FALSE,
    can_delete BOOLEAN NOT NULL DEFAULT FALSE,
    can_order BOOLEAN NOT NULL DEFAULT FALSE,
    PRIMARY KEY (list_id, user_id)
);

CREATE TABLE IF NOT EXISTS shopping_items (
    id TEXT PRIMARY KEY,
    list_id TEXT NOT NULL REFERENCES shopping_lists(id) ON DELETE CASCADE,
    product_name TEXT NOT NULL,
    quantity TEXT NOT NULL DEFAULT '',
    description TEXT NOT NULL DEFAULT '',
    brand TEXT NOT NULL DEFAULT '',
    store TEXT NOT NULL DEFAULT '',
    added_by TEXT NOT NULL REFERENCES users(id),
    status TEXT NOT NULL DEFAULT 'new'
        CHECK (status IN ('new', 'ordered', 'deleted', 'on_hold')),
    added_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS shopping_templates (
    id TEXT PRIMARY KEY,
    list_type TEXT NOT NULL CHECK (list_type IN ('grocery', 'supermarket', 'household', 'electric', 'beauty', 'mixed', 'other')),
    product_name TEXT NOT NULL,
    quantity TEXT NOT NULL DEFAULT '',
    description TEXT NOT NULL DEFAULT '',
    brand TEXT NOT NULL DEFAULT '',
    store TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS shopping_items_list_id_idx ON shopping_items(list_id);
CREATE INDEX IF NOT EXISTS shopping_items_status_idx ON shopping_items(status);
CREATE INDEX IF NOT EXISTS shopping_templates_type_idx ON shopping_templates(list_type);

INSERT INTO schema_migrations (version)
VALUES ('0005_shopping_lists')
ON CONFLICT (version) DO NOTHING;
`
	if _, err := pool.Exec(ctx, migration); err != nil {
		return fmt.Errorf("apply initial migration: %w", err)
	}
	if err := migrateShoppingListTypes(ctx, pool); err != nil {
		return err
	}
	if err := seedLocalAdmin(ctx, pool); err != nil {
		return err
	}
	return nil
}

func migrateShoppingListTypes(ctx context.Context, pool *pgxpool.Pool) error {
	var applied bool
	if err := pool.QueryRow(ctx,
		`SELECT EXISTS (SELECT 1 FROM schema_migrations WHERE version = '0006_shopping_list_types')`,
	).Scan(&applied); err != nil {
		return fmt.Errorf("check shopping list type migration: %w", err)
	}
	if applied {
		return nil
	}

	tx, err := pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin shopping list type migration: %w", err)
	}
	defer tx.Rollback(ctx)

	const migration = `
ALTER TABLE shopping_lists DROP CONSTRAINT IF EXISTS shopping_lists_list_type_check;
ALTER TABLE shopping_lists ADD CONSTRAINT shopping_lists_list_type_check
    CHECK (list_type IN ('grocery', 'supermarket', 'household', 'electric', 'beauty', 'mixed', 'other'));
ALTER TABLE shopping_templates DROP CONSTRAINT IF EXISTS shopping_templates_list_type_check;
ALTER TABLE shopping_templates ADD CONSTRAINT shopping_templates_list_type_check
    CHECK (list_type IN ('grocery', 'supermarket', 'household', 'electric', 'beauty', 'mixed', 'other'));
INSERT INTO schema_migrations (version) VALUES ('0006_shopping_list_types');
`
	if _, err := tx.Exec(ctx, migration); err != nil {
		return fmt.Errorf("apply shopping list type migration: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit shopping list type migration: %w", err)
	}
	return nil
}
