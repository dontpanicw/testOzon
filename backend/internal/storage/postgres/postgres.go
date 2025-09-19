package postgres

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"test_Ozon/backend/internal/domain"
	"time"
)

type Storage struct {
	db *sql.DB
}

func (ps *Storage) GetDb() *sql.DB {
	return ps.db
}

func NewPostgresStorage(connStr string) (*Storage, error) {
	db, err := sql.Open("postgres", connStr)
	if err != nil {
		return nil, err
	}
	defer func() {
		if err != nil {
			db.Close()
		}
	}()
	db.SetMaxOpenConns(8)
	db.SetMaxIdleConns(4)
	db.SetConnMaxLifetime(time.Hour)
	err = db.Ping()
	if err != nil {
		return nil, err
	}
	return &Storage{db: db}, nil
}

func (ps *Storage) CreatePost(ctx context.Context, post *domain.Post) error {
	query := `INSERT INTO posts(author_id, title, body, allow_comments, comments_count) VALUES ($1, $2, $3, $4, $5) `
	cmdTag, err := ps.db.ExecContext(ctx, query, post.AuthorID, post.Title, post.Body, post.AllowComments, post.CommentsCount)
	if err != nil {
		return fmt.Errorf("failed to insert post: %w", err)
	}
	rowsAffected, err := cmdTag.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}
	if rowsAffected == 0 {
		return fmt.Errorf("no rows affected")
	}
	return nil

}

func (ps *Storage) GetAllPosts(ctx context.Context) ([]*domain.Post, error) {
	var posts []*domain.Post
	query := `SELECT id, author_id, title, body, allow_comments, comments_count, created_at FROM posts`
	rows, err := ps.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to query all tasks: %w", err)
	}

	defer rows.Close()

	for rows.Next() {
		var post domain.Post
		err = rows.Scan(&post.ID, &post.AuthorID, &post.Title, &post.Body, &post.AllowComments, &post.CommentsCount, &post.CreatedAt)
		if err != nil {
			return nil, fmt.Errorf("failed to scan task: %w", err)
		}
		posts = append(posts, &post)
	}
	log.Printf("Retrieved tasks: %+v", posts)
	return posts, nil

}

func (ps *Storage) GetPostWithComments(ctx context.Context, postID string) (*domain.Post, []*domain.Comment, error) {
	var post domain.Post
	queryPost := `SELECT id, author_id, title, body, allow_comments, comments_count, created_at
                  FROM posts
                  WHERE id = $1`
	err := ps.db.QueryRowContext(ctx, queryPost, postID).Scan(
		&post.ID,
		&post.AuthorID,
		&post.Title,
		&post.Body,
		&post.AllowComments,
		&post.CommentsCount,
		&post.CreatedAt,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil, fmt.Errorf("post not found")
		}
		return nil, nil, fmt.Errorf("failed to get post: %w", err)
	}

	// 2. Получаем все комментарии к посту
	queryComments := `SELECT id, post_id, parent_id, body, author_id, created_at
                      FROM comments
                      WHERE post_id = $1
                      ORDER BY created_at ASC`
	rows, err := ps.db.QueryContext(ctx, queryComments, postID)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to query comments: %w", err)
	}
	defer rows.Close()

	var comments []*domain.Comment
	for rows.Next() {
		var c domain.Comment
		err := rows.Scan(&c.ID, &c.PostID, &c.ParentID, &c.Body, &c.AuthorID, &c.CreatedAt)
		if err != nil {
			return nil, nil, fmt.Errorf("failed to scan comment: %w", err)
		}
		comments = append(comments, &c)
	}

	// 3. Строим дерево комментариев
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

	return &post, tree, nil

}
func (ps *Storage) AddComment(ctx context.Context, comment *domain.Comment) error {
	tx, err := ps.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("failed to begin tx: %w", err)
	}
	defer tx.Rollback()

	// Вставляем комментарий
	query := `INSERT INTO comments (id, post_id, author_id, body, created_at) 
	          VALUES ($1, $2, $3, $4, $5)`
	_, err = tx.ExecContext(ctx, query,
		comment.ID,
		comment.PostID,
		comment.AuthorID,
		comment.Body,
		comment.CreatedAt,
	)
	if err != nil {
		return fmt.Errorf("failed to insert comment: %w", err)
	}

	// Увеличиваем счётчик комментариев
	updateQuery := `UPDATE posts SET comments_count = comments_count + 1 WHERE id = $1`
	_, err = tx.ExecContext(ctx, updateQuery, comment.PostID)
	if err != nil {
		return fmt.Errorf("failed to update comments_count: %w", err)
	}

	// Коммитим транзакцию
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("failed to commit tx: %w", err)
	}

	return nil
}
