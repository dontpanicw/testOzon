package postgres

import (
	"context"
	"regexp"
	"testing"
	"time"

	"test_Ozon/backend/internal/domain"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/assert"
)

func newTestStorage(t *testing.T) (*Storage, sqlmock.Sqlmock, func()) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create sqlmock: %v", err)
	}
	return &Storage{db: db}, mock, func() { db.Close() }
}

func TestCreatePost(t *testing.T) {
	storage, mock, closeFn := newTestStorage(t)
	defer closeFn()
	ctx := context.Background()

	post := &domain.Post{
		AuthorID:      "user1",
		Title:         "Test Post",
		Body:          "Body",
		AllowComments: true,
		CommentsCount: 0,
	}

	mock.ExpectExec(regexp.QuoteMeta(`INSERT INTO posts(author_id, title, body, allow_comments, comments_count) VALUES ($1, $2, $3, $4, $5) `)).
		WithArgs(post.AuthorID, post.Title, post.Body, post.AllowComments, post.CommentsCount).
		WillReturnResult(sqlmock.NewResult(1, 1))

	err := storage.CreatePost(ctx, post)
	assert.NoError(t, err)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestGetAllPosts(t *testing.T) {
	storage, mock, closeFn := newTestStorage(t)
	defer closeFn()
	ctx := context.Background()

	rows := sqlmock.NewRows([]string{"id", "author_id", "title", "body", "allow_comments", "comments_count", "created_at"}).
		AddRow("1", "user1", "Title1", "Body1", true, 2, time.Now()).
		AddRow("2", "user2", "Title2", "Body2", false, 0, time.Now())

	mock.ExpectQuery(regexp.QuoteMeta(`SELECT id, author_id, title, body, allow_comments, comments_count, created_at FROM posts`)).
		WillReturnRows(rows)

	posts, err := storage.GetAllPosts(ctx)
	assert.NoError(t, err)
	assert.Len(t, posts, 2)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestGetPostWithComments(t *testing.T) {
	storage, mock, closeFn := newTestStorage(t)
	defer closeFn()
	ctx := context.Background()

	postID := "1"
	postRow := sqlmock.NewRows([]string{"id", "author_id", "title", "body", "allow_comments", "comments_count", "created_at"}).
		AddRow(postID, "user1", "Title1", "Body1", true, 2, time.Now())
	mock.ExpectQuery(regexp.QuoteMeta(`SELECT id, author_id, title, body, allow_comments, comments_count, created_at
                  FROM posts
                  WHERE id = $1`)).
		WithArgs(postID).
		WillReturnRows(postRow)

	commentsRows := sqlmock.NewRows([]string{"id", "post_id", "parent_id", "body", "author_id", "created_at"}).
		AddRow("c1", postID, nil, "Comment1", "user2", time.Now())
	mock.ExpectQuery(regexp.QuoteMeta(`SELECT id, post_id, parent_id, body, author_id, created_at
                      FROM comments
                      WHERE post_id = $1
                      ORDER BY created_at ASC`)).
		WithArgs(postID).
		WillReturnRows(commentsRows)

	post, comments, err := storage.GetPostWithComments(ctx, postID)
	assert.NoError(t, err)
	assert.Equal(t, postID, post.ID)
	assert.Len(t, comments, 1)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestAddComment(t *testing.T) {
	storage, mock, closeFn := newTestStorage(t)
	defer closeFn()
	ctx := context.Background()

	comment := &domain.Comment{
		ID:        "c1",
		PostID:    "p1",
		AuthorID:  "user2",
		Body:      "Comment body",
		CreatedAt: time.Now(),
	}

	mock.ExpectBegin()
	mock.ExpectExec(regexp.QuoteMeta(`INSERT INTO comments (id, post_id, author_id, body, created_at) 
	          VALUES ($1, $2, $3, $4, $5)`)).
		WithArgs(comment.ID, comment.PostID, comment.AuthorID, comment.Body, comment.CreatedAt).
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectExec(regexp.QuoteMeta(`UPDATE posts SET comments_count = comments_count + 1 WHERE id = $1`)).
		WithArgs(comment.PostID).
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectCommit()

	err := storage.AddComment(ctx, comment)
	assert.NoError(t, err)
	assert.NoError(t, mock.ExpectationsWereMet())
}
