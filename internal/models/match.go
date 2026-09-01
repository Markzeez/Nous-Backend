package models

import "time"

// MatchingRequest is submitted by a patient to be matched with an available professional
type MatchingRequest struct {
	Specialty   string   `json:"specialty"`
	BookingType string   `json:"booking_type"`
	Urgency     string   `json:"urgency"`
	Description string   `json:"description"`
	Address     string   `json:"address,omitempty"`
	Latitude    *float64 `json:"latitude,omitempty"`
	Longitude   *float64 `json:"longitude,omitempty"`
}

// MatchRequest is the stored record of a patient-professional match attempt
type MatchRequest struct {
	ID            string    `json:"id" bson:"_id"`
	PatientID     string    `json:"patient_id" bson:"patient_id"`
	Specialty     string    `json:"specialty" bson:"specialty"`
	BookingType   string    `json:"booking_type" bson:"booking_type"`
	Urgency       string    `json:"urgency" bson:"urgency"`
	Description   *string   `json:"description,omitempty" bson:"description,omitempty"`
	Status        string    `json:"status" bson:"status"`
	AssignedProID string    `json:"assigned_pro_id,omitempty" bson:"assigned_pro_id,omitempty"`
	CreatedAt     time.Time `json:"created_at" bson:"created_at"`
	UpdatedAt     time.Time `json:"updated_at" bson:"updated_at"`

	// Populated for responses
	Patient     *User `json:"patient,omitempty" bson:"-"`
	AssignedPro *User `json:"assigned_pro,omitempty" bson:"-"`
}

type MatchRequestListResponse struct {
	Data  []*MatchRequest `json:"data"`
	Total int64           `json:"total"`
	Page  int             `json:"page"`
	Limit int             `json:"limit"`
}