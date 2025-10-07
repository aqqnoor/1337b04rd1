package cache

import (
	"context"
	"errors"

	"1337b04rd/internal/core/domain"
)

type repo struct {
	users []domain.User
}

func NewUserRepo(users []domain.User) *repo {
	return &repo{
		users: users,
	}
}

func (r *repo) Create(ctx context.Context, user domain.User) (domain.User, error) {
	r.users = append(r.users, user)

	return user, nil
}

func (r *repo) GetBySessionID(ctx context.Context, sessionID string) (domain.User, error) {
	for _, u := range r.users {
		if u.SessionID == sessionID {
			return u, nil
		}
	}

	return domain.User{}, errors.New("user with this session id does not exist")
}

func (r *repo) Update(ctx context.Context, user domain.User) error {
	return nil
}

func (r *repo) Delete(ctx context.Context, sessionID string) error {
	return nil
}

func (r *repo) CleanupExpired(ctx context.Context) error {
	return nil
}

func (r *repo) GetUsersByPostID(ctx context.Context, postID string) ([]domain.User, error) {
	var users []domain.User

	return users, nil
}

func (r *repo) GetAvatarUsage(ctx context.Context) (map[int]int, error) {
	avatarUsage := make(map[int]int)

	return avatarUsage, nil
}
