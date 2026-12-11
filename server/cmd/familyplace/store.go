package main

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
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
RETURNING id, google_subject, email, name, picture_url`,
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
SELECT u.id, u.google_subject, u.email, u.name, u.picture_url
FROM sessions s
JOIN users u ON u.id = s.user_id
WHERE s.token_hash = $1
  AND s.expires_at > NOW()`,
		tokenHash,
	).Scan(
		&user.ID,
		&user.GoogleSubject,
		&user.Email,
		&user.Name,
		&user.PictureURL,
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
