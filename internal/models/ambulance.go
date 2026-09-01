package models

import "time"

// AmbulanceRequest is submitted by a patient to request an ambulance
type AmbulanceRequest struct {
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
	Severity  string  `json:"severity"`
	Address   string  `json:"address,omitempty"`
	Notes     string  `json:"notes,omitempty"`
}

// AmbulanceDispatch represents an emergency ambulance dispatch
type AmbulanceDispatch struct {
	ID               string     `json:"id" bson:"_id"`
	PatientID        string     `json:"patient_id" bson:"patient_id"`
	Latitude         float64    `json:"latitude" bson:"latitude"`
	Longitude        float64    `json:"longitude" bson:"longitude"`
	Severity         string     `json:"severity" bson:"severity"`
	Address          *string    `json:"address,omitempty" bson:"address,omitempty"`
	Notes            *string    `json:"notes,omitempty" bson:"notes,omitempty"`
	Status           string     `json:"status" bson:"status"`
	EstimatedArrival *string    `json:"estimated_arrival,omitempty" bson:"estimated_arrival,omitempty"`
	DispatchedAt     time.Time  `json:"dispatched_at" bson:"dispatched_at"`
	CompletedAt      *time.Time `json:"completed_at,omitempty" bson:"completed_at,omitempty"`

	// Populated for responses
	Patient *User `json:"patient,omitempty" bson:"-"`
}

type AmbulanceDispatchListResponse struct {
	Data  []*AmbulanceDispatch `json:"data"`
	Total int64                `json:"total"`
	Page  int                  `json:"page"`
	Limit int                  `json:"limit"`
}