package cache

import (
	"context"
	"errors"

	"1337b04rd/internal/core/domain"
)

type PostRepo struct {
	posts []domain.Post
}

func NewpostRepo(posts []domain.Post) *PostRepo {
	return &PostRepo{
		posts: posts,
	}
}

func (r *PostRepo) Create(ctx context.Context, post domain.Post) (domain.Post, error) {
	post.ID = len(r.posts)
	r.posts = append(r.posts, post)

	return post, nil
}

func (r *PostRepo) GetByID(ctx context.Context, postID int) (domain.Post, error) {
	for _, p := range r.posts {
		if p.ID == postID {
			return p, nil
		}
	}

	return domain.Post{}, errors.New("post with this id does not exist")
}

func (r *PostRepo) GetActive(ctx context.Context) ([]domain.Post, error) {
	var posts []domain.Post

	for _, p := range r.posts {
		if !p.IsArchived {
			posts = append(posts, p)
		}
	}

	return posts, nil
}

func (r *PostRepo) GetArchived(ctx context.Context) ([]domain.Post, error) {
	var posts []domain.Post

	for _, p := range r.posts {
		if p.IsArchived {
			posts = append(posts, p)
		}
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
	return domain.Post{}, nil
}
