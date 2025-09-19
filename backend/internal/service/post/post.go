package post

import (
	"context"
	"test_Ozon/backend/internal/domain"
	"test_Ozon/backend/internal/storage"
)

type Service struct {
	storage storage.Storage
}

func NewPostService(storage storage.Storage) *Service {
	return &Service{storage: storage}
}

func (s *Service) CreatePost(ctx context.Context, post *domain.Post) error {
	post.CommentsCount = 0
	return s.storage.CreatePost(ctx, post)
}

func (s *Service) GetAllPosts(ctx context.Context) ([]*domain.Post, error) {
	return s.storage.GetAllPosts(ctx)
}

func (s *Service) GetPostWithComments(ctx context.Context, postID string) (*domain.Post, []*domain.Comment, error) {
	return s.storage.GetPostWithComments(ctx, postID)
}

func (s *Service) AddComment(ctx context.Context, comment *domain.Comment) error {
	return s.storage.AddComment(ctx, comment)
}
