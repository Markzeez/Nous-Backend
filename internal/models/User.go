package models

import (
	"time"

	"github.com/google/uuid"
)

// Role represents a user's role in the system
type Role string

const (
	RoleAdmin        Role = "ADMIN"
	RoleDoctor       Role = "DOCTOR"
	RolePatient      Role = "PATIENT"
	RoleNurse        Role = "NURSE"
	RolePharmacist   Role = "PHARMACIST"
	RoleLabScientist Role = "LAB_SCIENTIST"
)

// User represents any account in the system (patient or practitioner)
type User struct {
	ID            string    `json:"id" bson:"_id"`
	Name          string    `json:"name" bson:"name"`
	Email         string    `json:"email" bson:"email"`
	PasswordHash  string    `json:"password_hash,omitempty" bson:"password_hash"`
	Role          Role      `json:"role" bson:"role"`
	IsVerified    bool      `json:"is_verified" bson:"is_verified"`
	IsAvailable   bool      `json:"is_available" bson:"is_available"`
	Specialty     *string   `json:"specialty,omitempty" bson:"specialty,omitempty"`
	LicenseNumber string    `json:"license_number,omitempty" bson:"license_number,omitempty"`
	Latitude      *float64  `json:"latitude,omitempty" bson:"latitude,omitempty"`
	Longitude     *float64  `json:"longitude,omitempty" bson:"longitude,omitempty"`
	CreatedAt     time.Time `json:"created_at" bson:"created_at"`
	UpdatedAt     time.Time `json:"updated_at" bson:"updated_at"`
}

// NewUser creates a new user account
func NewUser(name, email, passwordHash string, role Role) *User {
	now := time.Now()
	return &User{
		ID:           uuid.New().String(),
		Name:         name,
		Email:        email,
		PasswordHash: passwordHash,
		Role:         role,
		CreatedAt:    now,
		UpdatedAt:    now,
	}
}