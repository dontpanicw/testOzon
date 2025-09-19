package inmemory

import (
	"context"
	"testing"

	"test_Ozon/backend/internal/domain"

	"github.com/stretchr/testify/assert"
)

func TestCreateAndGetAllPosts(t *testing.T) {
	t.Parallel()
	storage := NewMemoryStorage()
	ctx := context.Background()

	post := &domain.Post{
		AuthorID:      "user1",
		Title:         "Test Post",
		Body:          "Hello, world!",
		AllowComments: true,
	}
	err := storage.CreatePost(ctx, post)
	assert.NoError(t, err)
	assert.NotEmpty(t, post.ID)

	posts, err := storage.GetAllPosts(ctx)
	assert.NoError(t, err)
	assert.Len(t, posts, 1)
	assert.Equal(t, post.Title, posts[0].Title)
}

func TestAddCommentAndGetPostWithComments(t *testing.T) {
	t.Parallel()
	storage := NewMemoryStorage()
	ctx := context.Background()

	post := &domain.Post{
		AuthorID:      "user2",
		Title:         "Post for comments",
		Body:          "Body",
		AllowComments: true,
	}
	_ = storage.CreatePost(ctx, post)

	comment := &domain.Comment{
		PostID:   post.ID,
		AuthorID: "user3",
		Body:     "First comment",
	}
	err := storage.AddComment(ctx, comment)
	assert.NoError(t, err)
	assert.NotEmpty(t, comment.ID)

	// Проверяем, что увеличился счётчик
	posts, _ := storage.GetAllPosts(ctx)
	assert.Equal(t, 1, posts[0].CommentsCount)

	// Получаем дерево комментариев
	gotPost, comments, err := storage.GetPostWithComments(ctx, post.ID)
	assert.NoError(t, err)
	assert.Equal(t, post.ID, gotPost.ID)
	assert.Len(t, comments, 1)
	assert.Equal(t, comment.Body, comments[0].Body)
}

func TestNestedComments(t *testing.T) {
	t.Parallel()
	storage := NewMemoryStorage()
	ctx := context.Background()

	post := &domain.Post{
		AuthorID:      "user4",
		Title:         "Nested comments",
		Body:          "Body",
		AllowComments: true,
	}
	_ = storage.CreatePost(ctx, post)

	parentComment := &domain.Comment{
		PostID:   post.ID,
		AuthorID: "user5",
		Body:     "Parent comment",
	}
	_ = storage.AddComment(ctx, parentComment)

	childComment := &domain.Comment{
		PostID:   post.ID,
		AuthorID: "user6",
		Body:     "Child comment",
		ParentID: &parentComment.ID,
	}
	_ = storage.AddComment(ctx, childComment)

	_, comments, err := storage.GetPostWithComments(ctx, post.ID)
	assert.NoError(t, err)
	assert.Len(t, comments, 1)
	assert.Equal(t, parentComment.Body, comments[0].Body)
	assert.Len(t, comments[0].Replies, 1)
	assert.Equal(t, childComment.Body, comments[0].Replies[0].Body)
}

func TestGetPostWithComments_NotFound(t *testing.T) {
	t.Parallel()
	storage := NewMemoryStorage()
	ctx := context.Background()
	post, comments, err := storage.GetPostWithComments(ctx, "nonexistent")
	assert.NoError(t, err)
	assert.Nil(t, post)
	assert.Nil(t, comments)
}
