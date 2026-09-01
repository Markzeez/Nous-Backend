package models

import (
	"time"

	"github.com/google/uuid"
)

// ChatRoom represents a private messaging thread between a patient and a
// medical professional.
type ChatRoom struct {
	ID               string    `json:"id" bson:"_id"`
	PatientID        string    `json:"patient_id" bson:"patient_id"`
	PatientName      string    `json:"patient_name,omitempty" bson:"patient_name,omitempty"`
	ProfessionalID   string    `json:"professional_id" bson:"professional_id"`
	ProfessionalName string    `json:"professional_name,omitempty" bson:"professional_name,omitempty"`
	LastMessage      string    `json:"last_message,omitempty" bson:"last_message,omitempty"`
	LastMessageAt    *time.Time `json:"last_message_at,omitempty" bson:"last_message_at,omitempty"`
	IsActive         bool      `json:"is_active" bson:"is_active"`
	CreatedAt        time.Time `json:"created_at" bson:"created_at"`
	UpdatedAt        time.Time `json:"updated_at" bson:"updated_at"`

	// Populated for responses
	Patient      *User `json:"patient,omitempty" bson:"-"`
	Professional *User `json:"professional,omitempty" bson:"-"`
}

// NewChatRoom creates a new chat room between a patient and a professional
func NewChatRoom(patientID, professionalID string) *ChatRoom {
	now := time.Now()
	return &ChatRoom{
		ID:             uuid.New().String(),
		PatientID:      patientID,
		ProfessionalID: professionalID,
		IsActive:       true,
		CreatedAt:      now,
		UpdatedAt:      now,
	}
}