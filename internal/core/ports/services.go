package ports

import (
	"context"

	"1337b04rd/internal/core/domain"
)

type UserService interface {
	CreateUser(ctx context.Context) (domain.User, error)
	GetUser(ctx context.Context, sessionID string) (domain.User, error)
	UpdateCustomName(ctx context.Context, sessionID string, customName string) error
	RefreshSession(ctx context.Context, sessionID string) error
	GetUserAvatarForPost(ctx context.Context, sessionID string, postID string) (domain.User, error)
	GetRickAndMortyAvatar(ctx context.Context) (domain.Avatar, error)
}

type PostService interface {
	Create(ctx context.Context, post domain.Post) (domain.Post, error)
	GetPostByID(ctx context.Context, postID int) (domain.Post, error)
	GetActive(ctx context.Context) ([]domain.Post, error)
	GetArchived(ctx context.Context) ([]domain.Post, error)
}

type CommentService interface {
	CreateComment(ctx context.Context, comment domain.Comment) (domain.Comment, error)
	GetCommentsByPostID(ctx context.Context, postID int) ([]domain.Comment, error)
}

type ImageStorage interface {
	UploadPost(ctx context.Context, objectKey string, data []byte, contentType string) (string, error)
	UploadComment(ctx context.Context, objectKey string, data []byte, contentType string) (string, error)
}
