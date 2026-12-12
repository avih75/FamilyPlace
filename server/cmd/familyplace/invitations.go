package main

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"golang.org/x/crypto/bcrypt"
)

func (s *postgresStore) createInvitation(
	ctx context.Context,
	email string,
	role string,
	invitedBy string,
	tokenHash string,
	expiresAt time.Time,
) error {
	if _, err := s.pool.Exec(ctx, `
INSERT INTO invitations (token_hash, email, role, invited_by, expires_at)
VALUES ($1, $2, $3, $4, $5)
ON CONFLICT (token_hash) DO UPDATE SET
    email = EXCLUDED.email,
    role = EXCLUDED.role,
    invited_by = EXCLUDED.invited_by,
    expires_at = EXCLUDED.expires_at,
    accepted_at = NULL`,
		tokenHash,
		email,
		role,
		invitedBy,
		expiresAt,
	); err != nil {
		return fmt.Errorf("create invitation: %w", err)
	}
	return nil
}

func (s *postgresStore) getInvitation(ctx context.Context, tokenHash string) (*invitation, error) {
	var invite invitation
	var acceptedAt *time.Time
	err := s.pool.QueryRow(ctx, `
SELECT email, role, invited_by, expires_at, accepted_at
FROM invitations
WHERE token_hash = $1`,
		tokenHash,
	).Scan(
		&invite.Email,
		&invite.Role,
		&invite.InvitedBy,
		&invite.ExpiresAt,
		&acceptedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get invitation: %w", err)
	}
	invite.Accepted = acceptedAt != nil
	return &invite, nil
}

func (s *postgresStore) createInvitedUser(
	ctx context.Context,
	tokenHash string,
	username string,
	password string,
	name string,
	phone string,
) (*familyUser, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin invited user transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	var invite invitation
	var acceptedAt *time.Time
	err = tx.QueryRow(ctx, `
SELECT email, role, invited_by, expires_at, accepted_at
FROM invitations
WHERE token_hash = $1
FOR UPDATE`,
		tokenHash,
	).Scan(
		&invite.Email,
		&invite.Role,
		&invite.InvitedBy,
		&invite.ExpiresAt,
		&acceptedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, errors.New("invitation not found")
	}
	if err != nil {
		return nil, fmt.Errorf("get invitation: %w", err)
	}
	if acceptedAt != nil || time.Now().After(invite.ExpiresAt) {
		return nil, errors.New("invitation is invalid or expired")
	}

	passwordHash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, fmt.Errorf("hash invited user password: %w", err)
	}
	userID, err := randomToken()
	if err != nil {
		return nil, fmt.Errorf("create invited user id: %w", err)
	}

	var user familyUser
	err = tx.QueryRow(ctx, `
INSERT INTO users (
    id, google_subject, email, name, username, password_hash,
    phone, role, auth_provider, is_active
)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, 'local', TRUE)
ON CONFLICT (google_subject) DO NOTHING
RETURNING id, google_subject, email, name, picture_url,
          COALESCE(username, ''), role, is_active, COALESCE(phone, '')`,
		userID,
		"local:"+username,
		invite.Email,
		name,
		username,
		string(passwordHash),
		phone,
		invite.Role,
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
		return nil, errors.New("username already exists")
	}
	if err != nil {
		return nil, fmt.Errorf("create invited user: %w", err)
	}

	if _, err := tx.Exec(ctx, `
UPDATE invitations
SET accepted_at = NOW()
WHERE token_hash = $1`,
		tokenHash,
	); err != nil {
		return nil, fmt.Errorf("accept invitation: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit invited user: %w", err)
	}
	return &user, nil
}
