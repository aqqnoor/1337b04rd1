package postgres

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"time"

	"1337b04rd/internal/core/domain"
)

type CommentRepo struct {
	db *sql.DB
}

func NewCommentRepo(db *sql.DB) *CommentRepo {
	return &CommentRepo{
		db: db,
	}
}

func (r *CommentRepo) Create(ctx context.Context, comment domain.Comment) (domain.Comment, error) {
	query := `
	INSERT INTO comment (post_id, parent_comment_id, user_session_id, content, image_url, created_at, display_name, avatar_url)
	VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
	RETURNING id`

	err := r.db.QueryRowContext(
		ctx,
		query,
		comment.PostID,
		comment.ParentCommentID,
		comment.UserSessionID,
		comment.Content,
		comment.ImageURL,
		comment.CreatedAt,
		comment.DisplayName,
		comment.AvatarURL,
	).Scan(&comment.ID)
	if err != nil {
		return domain.Comment{}, fmt.Errorf("failed to insert comment data: %w", err)
	}

	return comment, nil
}

func (r *CommentRepo) GetByPostID(ctx context.Context, postID int) ([]domain.Comment, error) {
	log.Printf("Fetching comments for post ID: %d", postID)

	rows, err := r.db.QueryContext(ctx,
		`SELECT id, post_id, parent_comment_id, user_session_id, content, image_url, created_at, display_name, avatar_url
		FROM comment
		WHERE post_id = $1
		ORDER BY created_at ASC
		`, postID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var comments []domain.Comment
	for rows.Next() {
		var comment domain.Comment
		if err := rows.Scan(
			&comment.ID, &comment.PostID, &comment.ParentCommentID, &comment.UserSessionID, &comment.Content, &comment.ImageURL, &comment.CreatedAt, &comment.DisplayName, &comment.AvatarURL,
		); err != nil {
			return nil, err
		}
		comments = append(comments, comment)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return comments, nil
}

func (r *CommentRepo) GetByID(ctx context.Context, commentID string) (domain.Comment, error) {
	return domain.Comment{}, nil
}

func (r *CommentRepo) DeleteByID(ctx context.Context, commentID string) error {
	return nil
}

func (r *CommentRepo) DeleteByPostID(ctx context.Context, postID string) error {
	return nil
}

func (r *CommentRepo) GetLatestCommentTime(ctx context.Context, postID string) (time.Time, error) {
	return time.Time{}, nil
}
