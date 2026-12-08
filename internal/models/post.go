package models

import (
	"time"

	"github.com/google/uuid"
)

// PostCategory categorizes a community post
type PostCategory string

const (
	PostCategoryGeneral       PostCategory = "GENERAL"
	PostCategoryDrugRequest   PostCategory = "DRUG_REQUEST"
	PostCategoryMedicalAdvice PostCategory = "MEDICAL_ADVICE"
	PostCategoryAnnouncement  PostCategory = "ANNOUNCEMENT"
	PostCategoryMedication    PostCategory = "MEDICATION"
	PostCategorySymptom       PostCategory = "SYMPTOM"
	PostCategoryMentalHealth  PostCategory = "MENTAL_HEALTH"
	PostCategoryOther         PostCategory = "OTHER"
)

// PostStatus represents whether a community question has been answered
type PostStatus string

const (
	PostStatusOpen     PostStatus = "OPEN"
	PostStatusAnswered PostStatus = "ANSWERED"
	PostStatusClosed   PostStatus = "CLOSED"
)

// Post represents a community/forum post
type Post struct {
	ID         string       `json:"id" bson:"_id"`
	AuthorID   string       `json:"author_id" bson:"author_id"`
	Title      string       `json:"title" bson:"title"`
	Content    string       `json:"content" bson:"content"`
	Category   PostCategory `json:"category" bson:"category"`
	Tags       []string     `json:"tags" bson:"tags"`
	DrugName   *string      `json:"drug_name,omitempty" bson:"drug_name,omitempty"`
	Status     PostStatus   `json:"status" bson:"status"`
	ViewCount  int64        `json:"view_count" bson:"view_count"`
	ReplyCount int64        `json:"reply_count" bson:"reply_count"`
	CreatedAt  time.Time    `json:"created_at" bson:"created_at"`
	UpdatedAt  time.Time    `json:"updated_at" bson:"updated_at"`

	// Populated for responses
	Author *User `json:"author,omitempty" bson:"-"`
}

// NewPost creates a new community post
func NewPost(authorID, title, content string, category PostCategory, tags []string, drugName *string) *Post {
	now := time.Now()
	if tags == nil {
		tags = []string{}
	}
	return &Post{
		ID:        uuid.New().String(),
		AuthorID:  authorID,
		Title:     title,
		Content:   content,
		Category:  category,
		Tags:      tags,
		DrugName:  drugName,
		Status:    PostStatusOpen,
		CreatedAt: now,
		UpdatedAt: now,
	}
}

type CreatePostRequest struct {
	Title    string   `json:"title"`
	Content  string   `json:"content"`
	Category string   `json:"category"`
	Tags     []string `json:"tags,omitempty"`
	DrugName string   `json:"drug_name,omitempty"`
}

type UpdatePostRequest struct {
	Title    string   `json:"title,omitempty"`
	Content  string   `json:"content,omitempty"`
	Category string   `json:"category,omitempty"`
	Tags     []string `json:"tags,omitempty"`
	DrugName string   `json:"drug_name,omitempty"`
}

type PostListQuery struct {
	Category  string
	Status    string
	AuthorID  string
	Search    string
	Page      int
	Limit     int
	SortBy    string
	SortOrder string
}

type PostListResponse struct {
	Data  []*Post `json:"data"`
	Total int64   `json:"total"`
	Page  int     `json:"page"`
	Limit int     `json:"limit"`
}
