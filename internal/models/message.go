package models

import (
	"time"

	"github.com/google/uuid"
)

// Message represents a single chat message within a room (ChatRoom).
type Message struct {
	ID         string    `json:"id" bson:"_id"`
	RoomID     string    `json:"room_id" bson:"room_id"`
	SenderID   string    `json:"sender_id" bson:"sender_id"`
	SenderName string    `json:"sender_name,omitempty" bson:"sender_name,omitempty"`
	Content    string    `json:"content" bson:"content"`
	IsRead     bool      `json:"is_read" bson:"is_read"`
	CreatedAt  time.Time `json:"created_at" bson:"created_at"`

	// Populated for responses
	Sender *User `json:"sender,omitempty" bson:"-"`
}

// NewMessage creates a new chat message
func NewMessage(roomID, senderID, senderName, content string) *Message {
	return &Message{
		ID:         uuid.New().String(),
		RoomID:     roomID,
		SenderID:   senderID,
		SenderName: senderName,
		Content:    content,
		IsRead:     false,
		CreatedAt:  time.Now(),
	}
}

type MessageCreateRequest struct {
	Content string `json:"content"`
}

type MessageListResponse struct {
	Data  []*Message `json:"data"`
	Total int64      `json:"total"`
	Page  int        `json:"page"`
	Limit int        `json:"limit"`
}