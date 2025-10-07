package postgres

import (
	"context"
	"database/sql"
	"fmt"

	"1337b04rd/internal/core/domain"
)

type PostRepo struct {
	db *sql.DB
}

func NewpostRepo(db *sql.DB) *PostRepo {
	return &PostRepo{
		db: db,
	}
}

func (r *PostRepo) Create(ctx context.Context, post domain.Post) (domain.Post, error) {
	query := `
	INSERT INTO post (title, content, image_url, user_session_id, created_at, is_archived, archived_at)
	VALUES ($1, $2, $3, $4, $5, $6, $7)
	RETURNING id`

	err := r.db.QueryRowContext(
		ctx,
		query,
		post.Title,
		post.Content,
		post.ImageURL,
		post.UserSessionID,
		post.CreatedAt,
		post.IsArchived,
		post.ArchivedAt,
	).Scan(&post.ID)
	if err != nil {
		return domain.Post{}, fmt.Errorf("failed to insert post data: %w", err)
	}

	return post, nil
}

func (r *PostRepo) GetByID(ctx context.Context, postID int) (domain.Post, error) {
	rows := r.db.QueryRowContext(ctx,
		`SELECT id, title, content, image_url, user_session_id, created_at, is_archived, archived_at
	FROM post
	WHERE id = $1`, postID)

	var post domain.Post
	err := rows.Scan(
		&post.ID, &post.Title, &post.Content, &post.ImageURL, &post.UserSessionID, &post.CreatedAt, &post.IsArchived, &post.ArchivedAt)
	if err != nil {
		return domain.Post{}, err
	}

	return post, nil
}

func (r *PostRepo) GetActive(ctx context.Context) ([]domain.Post, error) {
	query := `
	SELECT id, title, content, image_url, user_session_id, created_at, is_archived, archived_at
	FROM post
	WHERE is_archived = false
	ORDER BY created_at DESC`

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var posts []domain.Post
	for rows.Next() {
		var p domain.Post
		if err := rows.Scan(
			&p.ID, &p.Title, &p.Content, &p.ImageURL, &p.UserSessionID, &p.CreatedAt, &p.IsArchived, &p.ArchivedAt,
		); err != nil {
			return nil, err
		}
		posts = append(posts, p)
	}
	return posts, nil
}

func (r *PostRepo) GetArchived(ctx context.Context) ([]domain.Post, error) {
	query := `
	SELECT id, title, content, image_url, user_session_id, created_at, is_archived, archived_at
	FROM post
	WHERE is_archived = true
	ORDER BY created_at DESC`

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var posts []domain.Post
	for rows.Next() {
		var p domain.Post
		if err := rows.Scan(
			&p.ID, &p.Title, &p.Content, &p.ImageURL, &p.UserSessionID, &p.CreatedAt, &p.IsArchived, &p.ArchivedAt,
		); err != nil {
			return nil, err
		}
		posts = append(posts, p)
	}
	return posts, nil
}

func (r *PostRepo) DeleteByID(ctx context.Context, postID string) error {
	return nil
}

func (r *PostRepo) ArchivePost(ctx context.Context, postID string) error {
	return nil
}

func (r *PostRepo) GetExpiredPosts(ctx context.Context) ([]domain.Post, error) {
	return []domain.Post{}, nil
}

func (r *PostRepo) Update(ctx context.Context, post domain.Post) (domain.Post, error) {
	query := `UPDATE post SET title = $1, content = $2, image_url = $3, is_archived = $4, archived_at = $5 WHERE id = $6 RETURNING id, title, content, image_url, user_session_id, created_at, is_archived, archived_at`

	var updatedPost domain.Post
	err := r.db.QueryRowContext(ctx, query, post.Title, post.Content, post.ImageURL, post.IsArchived, post.ArchivedAt, post.ID).Scan(
		&updatedPost.ID, &updatedPost.Title, &updatedPost.Content, &updatedPost.ImageURL, &updatedPost.UserSessionID, &updatedPost.CreatedAt, &updatedPost.IsArchived, &updatedPost.ArchivedAt)
	if err != nil {
		return domain.Post{}, err
	}

	return updatedPost, nil
}
