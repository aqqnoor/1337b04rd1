package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"strconv"

	"1337b04rd/internal/core/domain"
)

type repo struct {
	db     *sql.DB
	logger *slog.Logger
}

func NewUserRepo(db *sql.DB, logger *slog.Logger) *repo {
	return &repo{
		db:     db,
		logger: logger,
	}
}

func (r *repo) Create(ctx context.Context, user domain.User) (domain.User, error) {
	query := `
	INSERT INTO users (session_id, avatar_id, avatar_url, display_name, created_at, expires_at)
	VALUES ($1, $2, $3, $4, $5, $6)
	RETURNING session_id`

	err := r.db.QueryRowContext(
		ctx,
		query,
		user.SessionID,
		user.AvatarID,
		user.AvatarURL,
		user.DisplayName,
		user.CreatedAt,
		user.ExpiresAt,
	).Scan(&user.SessionID)
	if err != nil {
		r.logger.Error("Failed to create user", "error", err)
		return domain.User{}, fmt.Errorf("failed to create user: %w", err)
	}

	return user, nil
}

func (r *repo) GetBySessionID(ctx context.Context, sessionID string) (domain.User, error) {
	query := `
		SELECT session_id, avatar_id, avatar_url, display_name, created_at, expires_at
		FROM users
		WHERE session_id = $1`

	var user domain.User
	err := r.db.QueryRowContext(
		ctx,
		query,
		sessionID,
	).Scan(
		&user.SessionID,
		&user.AvatarID,
		&user.AvatarURL,
		&user.DisplayName,
		&user.CreatedAt,
		&user.ExpiresAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return domain.User{}, fmt.Errorf("user with session ID %s not found", sessionID)
		}
		r.logger.Error("Failed to get user by session ID", "sessionID", sessionID, "error", err)
		return domain.User{}, fmt.Errorf("failed to get user: %w", err)
	}
	return user, nil
}

func (r *repo) Update(ctx context.Context, user domain.User) error {
	query := `
		UPDATE users
		SET avatar_id = $1, avatar_url = $2, display_name = $3, expires_at = $4
		WHERE session_id = $5`

	res, err := r.db.ExecContext(
		ctx,
		query,
		user.AvatarID,
		user.AvatarURL,
		user.DisplayName,
		user.ExpiresAt,
		user.SessionID,
	)
	if err != nil {
		r.logger.Error("Failed to update user", "sessionID", user.SessionID, "error", err)
		return fmt.Errorf("failed to update user: %w", err)
	}

	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get affected rows: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("user with session ID %s not found", user.SessionID)
	}

	return nil
}

func (r *repo) Delete(ctx context.Context, sessionID string) error {
	query := `DELETE FROM users WHERE session_id = $1`

	res, err := r.db.ExecContext(ctx, query, sessionID)
	if err != nil {
		r.logger.Error("Failed to delete user", "sessionID", sessionID, "error", err)
		return fmt.Errorf("failed to delete user: %w", err)
	}

	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get affected rows: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("user with session ID %s not found", sessionID)
	}

	return nil
}

func (r *repo) CleanupExpired(ctx context.Context) error {
	query := `DELETE FROM users WHERE expires_at < NOW()`

	res, err := r.db.ExecContext(ctx, query)
	if err != nil {
		r.logger.Error("Failed to cleanup expired users", "error", err)
		return fmt.Errorf("failed to cleanup expired users: %w", err)
	}

	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get affected rows: %w", err)
	}

	r.logger.Info("Cleaned up expired user sessions", "count", rowsAffected)
	return nil
}

func (r *repo) GetUsersByPostID(ctx context.Context, postID string) ([]domain.User, error) {
	postIDInt, err := strconv.Atoi(postID)
	if err != nil {
		r.logger.Error("Invalid post ID format", "postID", postID, "error", err)
		return nil, fmt.Errorf("invalid post ID format: %w", err)
	}

	query := `
	SELECT DISTINCT u.session_id, u.avatar_id, u.avatar_url, u.display_name, u.created_at, u.expires_at
	FROM users u
	JOIN (
		SELECT user_session_id FROM post WHERE id = $1
		UNION
		SELECT user_session_id FROM comment WHERE post_id = $1
	) participants ON u.session_id = participants.user_session_id
	`

	rows, err := r.db.QueryContext(ctx, query, postIDInt)
	if err != nil {
		r.logger.Error("Failed to get users by post ID", "postID", postID, "error", err)
		return nil, fmt.Errorf("failed to get users by post ID: %w", err)
	}
	defer rows.Close()

	var users []domain.User
	for rows.Next() {
		var user domain.User
		if err := rows.Scan(
			&user.SessionID,
			&user.AvatarID,
			&user.AvatarURL,
			&user.DisplayName,
			&user.CreatedAt,
			&user.ExpiresAt,
		); err != nil {
			r.logger.Error("Failed to scan user row", "error", err)
			return nil, fmt.Errorf("failed to scan user row: %w", err)
		}
		users = append(users, user)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating user rows: %w", err)
	}

	return users, nil
}

func (r *repo) GetAvatarUsage(ctx context.Context) (map[int]int, error) {
	query := `
	SELECT avatar_id, COUNT(*)
	FROM users
	GROUP BY avatar_id
`

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		r.logger.Error("Failed to get avatar usage", "error", err)
		return nil, fmt.Errorf("failed to get avatar usage: %w", err)
	}
	defer rows.Close()

	avatarUsage := make(map[int]int)
	for rows.Next() {
		var avatarID int
		var count int
		if err := rows.Scan(&avatarID, &count); err != nil {
			r.logger.Error("Failed to scan avatar usage row", "error", err)
			return nil, fmt.Errorf("failed to scan avatar usage row: %w", err)
		}
		avatarUsage[avatarID] = count
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating avatar usage rows: %w", err)
	}

	return avatarUsage, nil
}
