package models

import (
	"time"

	"github.com/google/uuid"
)

// Comment represents a comment/reply on a community post
type Comment struct {
	ID         string    `json:"id" bson:"_id"`
	PostID     string    `json:"post_id" bson:"post_id"`
	AuthorID   string    `json:"author_id" bson:"author_id"`
	Content    string    `json:"content" bson:"content"`
	IsAccepted bool      `json:"is_accepted" bson:"is_accepted"`
	CreatedAt  time.Time `json:"created_at" bson:"created_at"`
	UpdatedAt  time.Time `json:"updated_at" bson:"updated_at"`

	// Populated for responses
	Author *User `json:"author,omitempty" bson:"-"`
}

// NewComment creates a new comment on a post
func NewComment(postID, authorID, content string) *Comment {
	now := time.Now()
	return &Comment{
		ID:        uuid.New().String(),
		PostID:    postID,
		AuthorID:  authorID,
		Content:   content,
		CreatedAt: now,
		UpdatedAt: now,
	}
}

type CreateCommentRequest struct {
	Content string `json:"content"`
}

type CommentListResponse struct {
	Data  []*Comment `json:"data"`
	Total int64      `json:"total"`
	Page  int        `json:"page"`
	Limit int        `json:"limit"`
}