package graphql

import (
	"context"
	"errors"
	"testing"
	"time"

	"test_Ozon/backend/internal/domain"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

type mockService struct{ mock.Mock }

func (m *mockService) CreatePost(ctx context.Context, post *domain.Post) error {
	args := m.Called(ctx, post)
	return args.Error(0)
}
func (m *mockService) GetAllPosts(ctx context.Context) ([]*domain.Post, error) {
	args := m.Called(ctx)
	return args.Get(0).([]*domain.Post), args.Error(1)
}
func (m *mockService) GetPostWithComments(ctx context.Context, postID string) (*domain.Post, []*domain.Comment, error) {
	args := m.Called(ctx, postID)
	return args.Get(0).(*domain.Post), args.Get(1).([]*domain.Comment), args.Error(2)
}
func (m *mockService) AddComment(ctx context.Context, comment *domain.Comment) error {
	args := m.Called(ctx, comment)
	return args.Error(0)
}

type mockPubSub struct{ mock.Mock }

func (m *mockPubSub) Subscribe(postID string) (<-chan *domain.Comment, func()) {
	args := m.Called(postID)
	return args.Get(0).(<-chan *domain.Comment), args.Get(1).(func())
}
func (m *mockPubSub) Publish(postID string, comment *domain.Comment) {
	m.Called(postID, comment)
}

// --- Тесты ---
func TestMutationResolver_CreatePost(t *testing.T) {
	ms := new(mockService)
	r := &mutationResolver{&Resolver{Service: ms}}
	ctx := context.Background()
	input := CreatePostInput{
		AuthorID:      "user1",
		Title:         "title",
		Body:          "body",
		AllowComments: ptrBool(true),
	}
	ms.On("CreatePost", ctx, mock.AnythingOfType("*domain.Post")).Return(nil)
	post, err := r.CreatePost(ctx, input)
	assert.NoError(t, err)
	assert.Equal(t, input.Title, post.Title)
	ms.AssertExpectations(t)

	// Ошибка
	errTest := errors.New("fail")
	ms2 := new(mockService)
	r2 := &mutationResolver{&Resolver{Service: ms2}}
	ms2.On("CreatePost", ctx, mock.AnythingOfType("*domain.Post")).Return(errTest)
	_, err = r2.CreatePost(ctx, input)
	assert.ErrorIs(t, err, errTest)
}

func TestMutationResolver_CreateComment(t *testing.T) {
	ms := new(mockService)
	mp := new(mockPubSub)
	r := &mutationResolver{&Resolver{Service: ms, PubSub: mp}}
	ctx := context.Background()
	input := CreateCommentInput{
		PostID:   "p1",
		AuthorID: "a1",
		Body:     "body",
	}
	ms.On("AddComment", ctx, mock.AnythingOfType("*domain.Comment")).Return(nil)
	mp.On("Publish", input.PostID, mock.AnythingOfType("*domain.Comment")).Return()
	comment, err := r.CreateComment(ctx, input)
	assert.NoError(t, err)
	assert.Equal(t, input.Body, comment.Body)
	ms.AssertExpectations(t)
	mp.AssertExpectations(t)

	// Ошибка
	errTest := errors.New("fail")
	ms2 := new(mockService)
	r2 := &mutationResolver{&Resolver{Service: ms2, PubSub: mp}}
	ms2.On("AddComment", ctx, mock.AnythingOfType("*domain.Comment")).Return(errTest)
	_, err = r2.CreateComment(ctx, input)
	assert.ErrorIs(t, err, errTest)
}

func TestQueryResolver_Posts(t *testing.T) {
	ms := new(mockService)
	r := &queryResolver{&Resolver{Service: ms}}
	ctx := context.Background()
	posts := []*domain.Post{{ID: "1", Title: "t1"}, {ID: "2", Title: "t2"}}
	ms.On("GetAllPosts", ctx).Return(posts, nil)
	conn, err := r.Posts(ctx, nil, nil)
	assert.NoError(t, err)
	assert.Len(t, conn.Edges, 2)
	ms.AssertExpectations(t)

	// Ошибка
	errTest := errors.New("fail")
	ms2 := new(mockService)
	r2 := &queryResolver{&Resolver{Service: ms2}}
	ms2.On("GetAllPosts", ctx).Return(nil, errTest)
	_, err = r2.Posts(ctx, nil, nil)
	assert.ErrorIs(t, err, errTest)
}

func TestQueryResolver_Post(t *testing.T) {
	ms := new(mockService)
	r := &queryResolver{&Resolver{Service: ms}}
	ctx := context.Background()
	post := &domain.Post{ID: "1", Title: "t1"}
	ms.On("GetPostWithComments", ctx, "1").Return(post, []*domain.Comment{}, nil)
	got, err := r.Post(ctx, "1")
	assert.NoError(t, err)
	assert.Equal(t, post.ID, got.ID)
	ms.AssertExpectations(t)

	// Ошибка
	errTest := errors.New("fail")
	ms2 := new(mockService)
	r2 := &queryResolver{&Resolver{Service: ms2}}
	ms2.On("GetPostWithComments", ctx, "1").Return(nil, nil, errTest)
	_, err = r2.Post(ctx, "1")
	assert.ErrorIs(t, err, errTest)
}

func TestPostResolver_Comments(t *testing.T) {
	ms := new(mockService)
	r := &postResolver{&Resolver{Service: ms}}
	ctx := context.Background()
	post := &domain.Post{ID: "1"}
	comments := []*domain.Comment{{ID: "c1", Body: "b1"}}
	ms.On("GetPostWithComments", ctx, post.ID).Return(post, comments, nil)
	conn, err := r.Comments(ctx, post, nil, nil)
	assert.NoError(t, err)
	assert.Len(t, conn.Edges, 1)
	ms.AssertExpectations(t)

	// Ошибка
	errTest := errors.New("fail")
	ms2 := new(mockService)
	r2 := &postResolver{&Resolver{Service: ms2}}
	ms2.On("GetPostWithComments", ctx, post.ID).Return(nil, nil, errTest)
	_, err = r2.Comments(ctx, post, nil, nil)
	assert.ErrorIs(t, err, errTest)
}

func TestSubscriptionResolver_CommentAdded(t *testing.T) {
	mp := new(mockPubSub)
	r := &subscriptionResolver{&Resolver{PubSub: mp}}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	ch := make(chan *domain.Comment, 1)
	mp.On("Subscribe", "p1").Return((<-chan *domain.Comment)(ch), func() {})
	commentCh, err := r.CommentAdded(ctx, "p1")
	assert.NoError(t, err)
	ch <- &domain.Comment{ID: "c1"}
	select {
	case c := <-commentCh:
		assert.Equal(t, "c1", c.ID)
	case <-time.After(time.Second):
		t.Fatal("timeout")
	}
	mp.AssertExpectations(t)
}

func ptrBool(b bool) *bool { return &b }
