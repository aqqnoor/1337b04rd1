package services

import (
	"context"

	"1337b04rd/internal/core/domain"
	"1337b04rd/internal/core/ports"
)

type CommentService struct {
	commentRepo ports.CommentRepo
}

func NewCommentService(commentRepo ports.CommentRepo) *CommentService {
	return &CommentService{
		commentRepo: commentRepo,
	}
}

func (s *CommentService) CreateComment(ctx context.Context, comment domain.Comment) (domain.Comment, error) {
	return s.commentRepo.Create(ctx, comment)
}

func (s *CommentService) GetCommentsByPostID(ctx context.Context, postID int) ([]domain.Comment, error) {
	return s.commentRepo.GetByPostID(ctx, postID)
}
