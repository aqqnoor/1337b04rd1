package ports

import (
	"context"
	"time"

	"1337b04rd/internal/core/domain"
)

type UserRepo interface {
	Create(ctx context.Context, user domain.User) (domain.User, error)
	GetBySessionID(ctx context.Context, sessionID string) (domain.User, error)
	Update(ctx context.Context, user domain.User) error
	Delete(ctx context.Context, sessionID string) error
	CleanupExpired(ctx context.Context) error
	GetUsersByPostID(ctx context.Context, postID string) ([]domain.User, error)
	GetAvatarUsage(ctx context.Context) (map[int]int, error)
}

type CommentRepo interface {
	Create(ctx context.Context, comment domain.Comment) (domain.Comment, error)
	GetByPostID(ctx context.Context, postID int) ([]domain.Comment, error)
	GetByID(ctx context.Context, commentID string) (domain.Comment, error)
	DeleteByID(ctx context.Context, commentID string) error
	DeleteByPostID(ctx context.Context, postID string) error
	GetLatestCommentTime(ctx context.Context, postID string) (time.Time, error)
}

type PostRepo interface {
	Create(ctx context.Context, post domain.Post) (domain.Post, error)
	GetByID(ctx context.Context, postID int) (domain.Post, error)
	GetActive(ctx context.Context) ([]domain.Post, error)
	GetArchived(ctx context.Context) ([]domain.Post, error)
	DeleteByID(ctx context.Context, postID string) error
	ArchivePost(ctx context.Context, postID string) error
	GetExpiredPosts(ctx context.Context) ([]domain.Post, error)
	Update(ctx context.Context, post domain.Post) (domain.Post, error)
}
