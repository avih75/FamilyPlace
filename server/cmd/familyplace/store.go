package main

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"
)

type postgresStore struct {
	pool *pgxpool.Pool
}

func (s *postgresStore) Ping(ctx context.Context) error {
	return s.pool.Ping(ctx)
}

func (s *postgresStore) upsertGoogleUser(
	ctx context.Context,
	googleSubject string,
	email string,
	name string,
	pictureURL string,
) (*familyUser, error) {
	userID, err := randomToken()
	if err != nil {
		return nil, fmt.Errorf("create user id: %w", err)
	}

	var user familyUser
	err = s.pool.QueryRow(ctx, `
INSERT INTO users (id, google_subject, email, name, picture_url)
VALUES ($1, $2, $3, $4, $5)
ON CONFLICT (google_subject) DO UPDATE SET
    email = EXCLUDED.email,
    name = EXCLUDED.name,
    picture_url = EXCLUDED.picture_url,
    updated_at = NOW()
RETURNING id, google_subject, email, name, picture_url,
          COALESCE(username, ''), role, is_active, COALESCE(phone, '')`,
		userID,
		googleSubject,
		email,
		name,
		pictureURL,
	).Scan(
		&user.ID,
		&user.GoogleSubject,
		&user.Email,
		&user.Name,
		&user.PictureURL,
		&user.Username,
		&user.Role,
		&user.Active,
		&user.Phone,
	)
	if err != nil {
		return nil, fmt.Errorf("upsert Google user: %w", err)
	}
	return &user, nil
}

func (s *postgresStore) createSession(
	ctx context.Context,
	userID string,
	tokenHash string,
	expiresAt time.Time,
) error {
	if _, err := s.pool.Exec(ctx, `
INSERT INTO sessions (token_hash, user_id, expires_at)
VALUES ($1, $2, $3)
ON CONFLICT (token_hash) DO UPDATE SET
    user_id = EXCLUDED.user_id,
    expires_at = EXCLUDED.expires_at`,
		tokenHash,
		userID,
		expiresAt,
	); err != nil {
		return fmt.Errorf("create session: %w", err)
	}
	return nil
}

func (s *postgresStore) getUserBySession(ctx context.Context, tokenHash string) (*familyUser, error) {
	var user familyUser
	err := s.pool.QueryRow(ctx, `
SELECT u.id, u.google_subject, u.email, u.name, u.picture_url,
       COALESCE(u.username, ''), u.role, u.is_active, COALESCE(u.phone, '')
FROM sessions s
JOIN users u ON u.id = s.user_id
WHERE s.token_hash = $1
  AND s.expires_at > NOW()
  AND u.is_active`,
		tokenHash,
	).Scan(
		&user.ID,
		&user.GoogleSubject,
		&user.Email,
		&user.Name,
		&user.PictureURL,
		&user.Username,
		&user.Role,
		&user.Active,
		&user.Phone,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get user by session: %w", err)
	}
	return &user, nil
}

func (s *postgresStore) deleteSession(ctx context.Context, tokenHash string) error {
	if _, err := s.pool.Exec(ctx, `
DELETE FROM sessions
WHERE token_hash = $1`,
		tokenHash,
	); err != nil {
		return fmt.Errorf("delete session: %w", err)
	}
	return nil
}

func (s *postgresStore) authenticateLocal(
	ctx context.Context,
	username string,
	password string,
) (*familyUser, error) {
	var user familyUser
	var passwordHash string
	err := s.pool.QueryRow(ctx, `
SELECT id, google_subject, email, name, picture_url,
       COALESCE(username, ''), role, is_active, COALESCE(phone, ''), password_hash
FROM users
WHERE username = $1
  AND auth_provider = 'local'
  AND is_active`,
		username,
	).Scan(
		&user.ID,
		&user.GoogleSubject,
		&user.Email,
		&user.Name,
		&user.PictureURL,
		&user.Username,
		&user.Role,
		&user.Active,
		&user.Phone,
		&passwordHash,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get local user: %w", err)
	}
	if err := bcrypt.CompareHashAndPassword([]byte(passwordHash), []byte(password)); err != nil {
		return nil, nil
	}
	return &user, nil
}

func (s *postgresStore) listUsers(ctx context.Context) ([]familyUser, error) {
	rows, err := s.pool.Query(ctx, `
SELECT id, google_subject, email, name, picture_url,
       COALESCE(username, ''), role, is_active, COALESCE(phone, '')
FROM users
ORDER BY created_at, name`)
	if err != nil {
		return nil, fmt.Errorf("list users: %w", err)
	}
	defer rows.Close()

	users := make([]familyUser, 0)
	for rows.Next() {
		var user familyUser
		if err := rows.Scan(
			&user.ID,
			&user.GoogleSubject,
			&user.Email,
			&user.Name,
			&user.PictureURL,
			&user.Username,
			&user.Role,
			&user.Active,
			&user.Phone,
		); err != nil {
			return nil, fmt.Errorf("scan user: %w", err)
		}

		users = append(users, user)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate users: %w", err)
	}
	return users, nil
}

func (s *postgresStore) createLocalUser(
	ctx context.Context,
	username string,
	password string,
	name string,
	role string,
) error {
	passwordHash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("hash local user password: %w", err)
	}
	userID, err := randomToken()
	if err != nil {
		return fmt.Errorf("create local user id: %w", err)
	}

	result, err := s.pool.Exec(ctx, `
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
VALUES ($1, $2, $3, $4, $5, $6, $7, 'local', TRUE)
ON CONFLICT (google_subject) DO NOTHING`,
		userID,
		"local:"+username,
		username+"@local.familyplace",
		name,
		username,
		string(passwordHash),
		role,
	)
	if err != nil {
		return fmt.Errorf("create local user: %w", err)
	}
	if result.RowsAffected() == 0 {
		return errors.New("username already exists")
	}
	return nil
}

func (s *postgresStore) setUserActive(ctx context.Context, userID string, active bool) error {
	if _, err := s.pool.Exec(ctx, `
UPDATE users
SET is_active = $2,
    updated_at = NOW()
WHERE id = $1`,
		userID,
		active,
	); err != nil {
		return fmt.Errorf("update user active state: %w", err)
	}
	return nil
}
