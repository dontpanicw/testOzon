package inmemory

import (
	"context"
	"sync"
	"test_Ozon/backend/internal/domain"
	"time"
)

type Storage struct {
	mu       sync.RWMutex
	posts    map[string]*domain.Post
	comments map[string][]*domain.Comment // postID -> comments
}

func NewMemoryStorage() *Storage {
	return &Storage{
		posts:    make(map[string]*domain.Post),
		comments: make(map[string][]*domain.Comment),
	}
}

func (s *Storage) CreatePost(ctx context.Context, post *domain.Post) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if post.ID == "" {
		post.ID = generateID()
	}
	post.CreatedAt = time.Now()
	s.posts[post.ID] = post
	return nil
}

func (s *Storage) GetAllPosts(ctx context.Context) ([]*domain.Post, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	result := make([]*domain.Post, 0, len(s.posts))
	for _, p := range s.posts {
		result = append(result, p)
	}
	return result, nil
}

func (s *Storage) GetPostWithComments(ctx context.Context, postID string) (*domain.Post, []*domain.Comment, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	post, ok := s.posts[postID]
	if !ok {
		return nil, nil, nil
	}
	comments := s.comments[postID]
	// строим дерево комментариев
	commentsByParent := make(map[string][]*domain.Comment)
	for _, c := range comments {
		parentID := ""
		if c.ParentID != nil {
			parentID = *c.ParentID
		}
		commentsByParent[parentID] = append(commentsByParent[parentID], c)
	}
	var buildTree func(parentID string) []*domain.Comment
	buildTree = func(parentID string) []*domain.Comment {
		var result []*domain.Comment
		for _, c := range commentsByParent[parentID] {
			c.Replies = buildTree(c.ID)
			result = append(result, c)
		}
		return result
	}
	tree := buildTree("")
	return post, tree, nil
}

func (s *Storage) AddComment(ctx context.Context, comment *domain.Comment) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if comment.ID == "" {
		comment.ID = generateID()
	}
	comment.CreatedAt = time.Now()
	s.comments[comment.PostID] = append(s.comments[comment.PostID], comment)
	if post, ok := s.posts[comment.PostID]; ok {
		post.CommentsCount++
	}
	return nil
}

// generateID - простая генерация уникального id (можно заменить на uuid)
func generateID() string {
	return time.Now().Format("20060102150405.000000000")
}
