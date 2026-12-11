package main

import (
	"bytes"
	"context"
	_ "embed"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/oauth2"
)

//go:embed static/index.html
var welcomePage []byte

var (
	version = "dev"
	commit  = "unknown"
)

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

	mux := http.NewServeMux()
	mux.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		csrfToken, err := randomToken()
		if err != nil {
			log.Printf("create root CSRF token: %v", err)
			http.Error(w, "Unable to load FamilyPlace", http.StatusInternalServerError)
			return
		}
		setAuthCookie(w, csrfCookieName, csrfToken, csrfLifetime, auth.secureCookies)
		panel := signInPanel(csrfToken)
		if user := currentUser(r, store, sessionSecret); user != nil {
			panel = signedInPanel(user)
		}
		if _, err := w.Write(renderWelcomePage(version, commit, panel)); err != nil {
			log.Printf("write welcome page: %v", err)
		}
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
	mux.HandleFunc("POST /auth/local", auth.localLogin)
	mux.HandleFunc("GET /admin/users", auth.adminUsers)
	mux.HandleFunc("POST /admin/users", auth.createLocalUser)
	mux.HandleFunc("POST /admin/users/{id}/active", auth.setUserActive)
	return mux
}

func renderWelcomePage(appVersion string, appCommit string, authPanel string) []byte {
	page := bytes.ReplaceAll(welcomePage, []byte("{{VERSION}}"), []byte(appVersion))
	page = bytes.ReplaceAll(page, []byte("{{COMMIT}}"), []byte(appCommit))
	return bytes.ReplaceAll(page, []byte("{{AUTH_PANEL}}"), []byte(authPanel))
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

CREATE UNIQUE INDEX IF NOT EXISTS users_username_idx ON users(username) WHERE username IS NOT NULL;

CREATE TABLE IF NOT EXISTS sessions (
    token_hash TEXT PRIMARY KEY,
    user_id TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    expires_at TIMESTAMPTZ NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS sessions_user_id_idx ON sessions(user_id);
CREATE INDEX IF NOT EXISTS sessions_expires_at_idx ON sessions(expires_at);

INSERT INTO schema_migrations (version)
VALUES ('0002_google_users')
ON CONFLICT (version) DO NOTHING;

INSERT INTO schema_migrations (version)
VALUES ('0003_local_admin')
ON CONFLICT (version) DO NOTHING;
`
	if _, err := pool.Exec(ctx, migration); err != nil {
		return fmt.Errorf("apply initial migration: %w", err)
	}
	if err := seedLocalAdmin(ctx, pool); err != nil {
		return err
	}
	return nil
}
