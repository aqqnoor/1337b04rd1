package cache

import (
	"context"
	"time"

	"1337b04rd/internal/core/domain"
)

type CommentRepo struct {
	comments []domain.Comment
}

func NewCommentRepo(comments []domain.Comment) *CommentRepo {
	return &CommentRepo{
		comments: comments,
	}
}

func (r *CommentRepo) Create(ctx context.Context, comment domain.Comment) (domain.Comment, error) {
	comment.ID = len(r.comments)
	r.comments = append(r.comments, comment)

	return comment, nil
}

func (r *CommentRepo) GetByPostID(ctx context.Context, postID int) ([]domain.Comment, error) {
	var comments []domain.Comment

	for _, comment := range r.comments {
		if comment.PostID == postID {
			comments = append(comments, comment)
		}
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
