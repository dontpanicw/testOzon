package service

import (
	"context"
	"test_Ozon/backend/internal/domain"
)

type Service interface {
	CreatePost(ctx context.Context, post *domain.Post) error
	GetAllPosts(ctx context.Context) ([]*domain.Post, error)
	GetPostWithComments(ctx context.Context, postID string) (*domain.Post, []*domain.Comment, error)
	AddComment(ctx context.Context, comment *domain.Comment) error
}
