package services

import (
	"context"
	"errors"
	"fmt"
	"log"
	"time"

	"1337b04rd/internal/core/domain"
	"1337b04rd/internal/core/ports"
)

type PostService struct {
	postRepo ports.PostRepo
}

func NewPostService(postRepo ports.PostRepo) *PostService {
	return &PostService{
		postRepo: postRepo,
	}
}

func (s *PostService) Create(ctx context.Context, post domain.Post) (domain.Post, error) {
	if post.Title == "" || post.Content == "" {
		return domain.Post{}, errors.New("title and content are required")
	}

	post.CreatedAt = time.Now().UTC()

	newPost, err := s.postRepo.Create(ctx, post)
	if err != nil {
		return domain.Post{}, fmt.Errorf("could not create post: %w", err)
	}

	return newPost, nil
}

func (s *PostService) GetPostByID(ctx context.Context, postID int) (domain.Post, error) {
	return s.postRepo.GetByID(ctx, postID)
}

func (s *PostService) GetActive(ctx context.Context) ([]domain.Post, error) {
	return s.postRepo.GetActive(ctx)
}

func (s *PostService) GetArchived(ctx context.Context) ([]domain.Post, error) {
	return s.postRepo.GetArchived(ctx)
}

func (s *PostService) StartArchiveWorker(ctx context.Context) {
	ticker := time.NewTicker(1 * time.Minute)

	go func() {
		for {
			select {
			case <-ticker.C:
				s.archiveOldPosts(ctx)
			case <-ctx.Done():
				ticker.Stop()
				return
			}
		}
	}()
}

func (s *PostService) archiveOldPosts(ctx context.Context) {
	posts, err := s.postRepo.GetActive(ctx)
	if err != nil {
		return
	}

	now := time.Now()

	for _, post := range posts {
		if post.IsArchived {
			continue
		}

		latest := post.CreatedAt
		for _, comment := range post.Comments {
			if comment.CreatedAt.After(latest) {
				latest = comment.CreatedAt
			}
		}

		noComments := len(post.Comments) == 0
		if (noComments && now.Sub(post.CreatedAt) >= 10*time.Minute) ||
			(!noComments && now.Sub(latest) >= 15*time.Minute) {
			post.IsArchived = true
			post.ArchivedAt = &now
			updatedPost, err := s.postRepo.Update(ctx, post)
			if err != nil {
				log.Println("failde to update post", err)
				return
			}

			log.Printf("Post %d archived successfully: %v", updatedPost.ID, updatedPost)
		}
	}
}
