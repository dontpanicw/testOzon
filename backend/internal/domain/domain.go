package domain

import "time"

type User struct {
	ID        string    `json:"id" 			db:"id"`
	Username  string    `json:"username" 	db:"username"`
	CreatedAt time.Time `json:"created_at" 	db:"created_at"`
}

type Post struct {
	ID            string    `json:"id" db:"id"`
	AuthorID      string    `json:"author_id" db:"author_id"`
	Title         string    `json:"title" db:"title"`
	Body          string    `json:"body" db:"body"`
	AllowComments bool      `json:"allow_comments" db:"allow_comments"`
	CommentsCount int       `json:"comments_count" db:"comments_count"`
	CreatedAt     time.Time `json:"created_at" db:"created_at"`
}

type Comment struct {
	ID        string    `json:"id" 				db:"id"`
	PostID    string    `json:"post_id" 		db:"post_id"`
	AuthorID  string    `json:"author_id" 		db:"author_id"`
	ParentID  *string   `json:"parent_id,omitempty" db:"parent_id"`
	Body      string    `json:"body" 			db:"body"`
	CreatedAt time.Time `json:"created_at" 		db:"created_at"`
	Replies   []*Comment
}
