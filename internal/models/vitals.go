package models

import (
	"time"

	"github.com/google/uuid"
)

// Vitals represents a set of patient vital sign readings taken at a point in time.
// Most fields are pointers so an omitted reading can be distinguished from a
// genuine zero value.
type Vitals struct {
	ID                     string    `json:"id" bson:"_id"`
	PatientID              string    `json:"patient_id" bson:"patient_id"`
	RecordedByUserID       string    `json:"recorded_by_user_id,omitempty" bson:"recorded_by_user_id,omitempty"`
	RecordedByName         string    `json:"recorded_by_name,omitempty" bson:"recorded_by_name,omitempty"`
	RecordedByRole         string    `json:"recorded_by_role,omitempty" bson:"recorded_by_role,omitempty"`
	Temperature            *float64  `json:"temperature,omitempty" bson:"temperature,omitempty"`
	BloodPressureSystolic  *int      `json:"blood_pressure_systolic,omitempty" bson:"blood_pressure_systolic,omitempty"`
	BloodPressureDiastolic *int      `json:"blood_pressure_diastolic,omitempty" bson:"blood_pressure_diastolic,omitempty"`
	HeartRate              *int      `json:"heart_rate,omitempty" bson:"heart_rate,omitempty"`
	RespiratoryRate        *int      `json:"respiratory_rate,omitempty" bson:"respiratory_rate,omitempty"`
	OxygenSaturation       *int      `json:"oxygen_saturation,omitempty" bson:"oxygen_saturation,omitempty"`
	Weight                 *float64  `json:"weight,omitempty" bson:"weight,omitempty"`
	Height                 *float64  `json:"height,omitempty" bson:"height,omitempty"`
	BMI                    *float64  `json:"bmi,omitempty" bson:"bmi,omitempty"`
	BloodGlucose           *float64  `json:"blood_glucose,omitempty" bson:"blood_glucose,omitempty"`
	BloodGlucoseUnit       string    `json:"blood_glucose_unit,omitempty" bson:"blood_glucose_unit,omitempty"`
	PainLevel              *int      `json:"pain_level,omitempty" bson:"pain_level,omitempty"`
	LevelOfConsciousness   string    `json:"level_of_consciousness,omitempty" bson:"level_of_consciousness,omitempty"`
	Notes                  string    `json:"notes,omitempty" bson:"notes,omitempty"`
	RecordedAt             time.Time `json:"recorded_at" bson:"recorded_at"`
	CreatedAt              time.Time `json:"created_at" bson:"created_at"`
	UpdatedAt              time.Time `json:"updated_at" bson:"updated_at"`

	// Populated for responses
	Patient *User `json:"patient,omitempty" bson:"-"`
}

// NewVitals creates a new vitals record shell for a patient
func NewVitals(patientID, recordedByUserID, recordedByName, recordedByRole string) *Vitals {
	now := time.Now()
	return &Vitals{
		ID:               uuid.New().String(),
		PatientID:        patientID,
		RecordedByUserID: recordedByUserID,
		RecordedByName:   recordedByName,
		RecordedByRole:   recordedByRole,
		RecordedAt:       now,
		CreatedAt:        now,
		UpdatedAt:        now,
	}
}

// CalculateBMI computes and sets BMI from Weight (kg) and Height (cm), if both are present.
func (v *Vitals) CalculateBMI() {
	if v.Weight != nil && v.Height != nil && *v.Height > 0 {
		heightM := *v.Height / 100.0
		bmi := *v.Weight / (heightM * heightM)
		v.BMI = &bmi
	}
}

type VitalsCreateRequest struct {
	PatientID              string     `json:"patient_id"`
	Temperature            *float64   `json:"temperature,omitempty"`
	BloodPressureSystolic  *int       `json:"blood_pressure_systolic,omitempty"`
	BloodPressureDiastolic *int       `json:"blood_pressure_diastolic,omitempty"`
	HeartRate              *int       `json:"heart_rate,omitempty"`
	RespiratoryRate        *int       `json:"respiratory_rate,omitempty"`
	OxygenSaturation       *int       `json:"oxygen_saturation,omitempty"`
	Weight                 *float64   `json:"weight,omitempty"`
	Height                 *float64   `json:"height,omitempty"`
	BloodGlucose           *float64   `json:"blood_glucose,omitempty"`
	BloodGlucoseUnit       string     `json:"blood_glucose_unit,omitempty"`
	PainLevel              *int       `json:"pain_level,omitempty"`
	LevelOfConsciousness   string     `json:"level_of_consciousness,omitempty"`
	Notes                  string     `json:"notes,omitempty"`
	RecordedAt             *time.Time `json:"recorded_at,omitempty"`
}

type VitalsUpdateRequest struct {
	Temperature            *float64 `json:"temperature,omitempty"`
	BloodPressureSystolic  *int     `json:"blood_pressure_systolic,omitempty"`
	BloodPressureDiastolic *int     `json:"blood_pressure_diastolic,omitempty"`
	HeartRate              *int     `json:"heart_rate,omitempty"`
	RespiratoryRate        *int     `json:"respiratory_rate,omitempty"`
	OxygenSaturation       *int     `json:"oxygen_saturation,omitempty"`
	Weight                 *float64 `json:"weight,omitempty"`
	Height                 *float64 `json:"height,omitempty"`
	BloodGlucose           *float64 `json:"blood_glucose,omitempty"`
	BloodGlucoseUnit       string   `json:"blood_glucose_unit,omitempty"`
	PainLevel              *int     `json:"pain_level,omitempty"`
	LevelOfConsciousness   string   `json:"level_of_consciousness,omitempty"`
	Notes                  string   `json:"notes,omitempty"`
}

type VitalsListQuery struct {
	PatientID string
	Page      int
	Limit     int
	SortBy    string
	SortOrder string
	DateFrom  *time.Time
	DateTo    *time.Time
}

type VitalsListResponse struct {
	Data  []*Vitals `json:"data"`
	Total int64     `json:"total"`
	Page  int       `json:"page"`
	Limit int       `json:"limit"`
}