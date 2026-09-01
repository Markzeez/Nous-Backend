package models

import "time"

// BookingCreateRequest is submitted by a patient to request a booking with a professional
type BookingCreateRequest struct {
	ProfessionalID string   `json:"professional_id"`
	Type           string   `json:"type"`
	ScheduledAt    string   `json:"scheduled_at,omitempty"`
	Notes          string   `json:"notes,omitempty"`
	Address        string   `json:"address,omitempty"`
	Latitude       *float64 `json:"latitude,omitempty"`
	Longitude      *float64 `json:"longitude,omitempty"`
}

// Booking represents an appointment/service request between a patient and a
// medical professional, optionally linked to a chat room.
type Booking struct {
	ID             string    `json:"id" bson:"_id"`
	PatientID      string    `json:"patient_id" bson:"patient_id"`
	ProfessionalID string    `json:"professional_id" bson:"professional_id"`
	RoomID         *string   `json:"room_id,omitempty" bson:"room_id,omitempty"`
	Type           string    `json:"type" bson:"type"`
	Status         string    `json:"status" bson:"status"`
	ScheduledAt    *string   `json:"scheduled_at,omitempty" bson:"scheduled_at,omitempty"`
	Notes          *string   `json:"notes,omitempty" bson:"notes,omitempty"`
	Address        *string   `json:"address,omitempty" bson:"address,omitempty"`
	Latitude       *float64  `json:"latitude,omitempty" bson:"latitude,omitempty"`
	Longitude      *float64  `json:"longitude,omitempty" bson:"longitude,omitempty"`
	CreatedAt      time.Time `json:"created_at" bson:"created_at"`
	UpdatedAt      time.Time `json:"updated_at" bson:"updated_at"`

	// Populated for responses
	Patient      *User     `json:"patient,omitempty" bson:"-"`
	Professional *User     `json:"professional,omitempty" bson:"-"`
	Room         *ChatRoom `json:"room,omitempty" bson:"-"`
}

// BookingUpdateRequest is submitted (typically by the professional) to change a booking's status
type BookingUpdateRequest struct {
	BookingID string `json:"booking_id"`
	Status    string `json:"status"`
}

type BookingListResponse struct {
	Data  []*Booking `json:"data"`
	Total int64      `json:"total"`
	Page  int        `json:"page"`
	Limit int        `json:"limit"`
}