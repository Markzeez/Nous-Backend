package models

import (
	"time"

	"github.com/google/uuid"
)
// ========== MEDICAL RECORDS (NOTES / REPORTS) ==========

// RecordType represents the kind of clinical note or report


type RecordType string

const (
	RecordConsultationNote RecordType = "CONSULTATION_NOTE"
	RecordDiagnosis        RecordType = "DIAGNOSIS"
	RecordProgressNote     RecordType = "PROGRESS_NOTE"
	RecordDischargeSummary RecordType = "DISCHARGE_SUMMARY"
	RecordReferral         RecordType = "REFERRAL"
	RecordGeneral          RecordType = "GENERAL"
)

// RecordStatus represents whether a note is still being drafted or finalized
type RecordStatus string

const (
	RecordStatusDraft     RecordStatus = "DRAFT"
	RecordStatusFinalized RecordStatus = "FINALIZED"
)

// MedicalRecord represents a clinical note or report written by any
// medical practitioner (doctor, nurse, lab scientist, pharmacist) about a patient.
// Practitioners can selectively share a record with other practitioners
// (e.g. a doctor sharing a referral note with a specialist).
type MedicalRecord struct {
	ID         string       `json:"id" bson:"_id"`
	PatientID  string       `json:"patient_id" bson:"patient_id"`
	AuthorID   string       `json:"author_id" bson:"author_id"`
	AuthorName string       `json:"author_name" bson:"author_name"`
	AuthorRole string       `json:"author_role" bson:"author_role"`
	Type       RecordType   `json:"type" bson:"type"`
	Title      string       `json:"title" bson:"title"`
	Content    string       `json:"content" bson:"content"`
	Diagnosis  string       `json:"diagnosis,omitempty" bson:"diagnosis,omitempty"`
	BookingID  string       `json:"booking_id,omitempty" bson:"booking_id,omitempty"`
	Status     RecordStatus `json:"status" bson:"status"`
	// SharedWith holds user IDs of other practitioners who have been
	// explicitly granted access to this record, beyond the author.
	SharedWith []string  `json:"shared_with" bson:"shared_with"`
	CreatedAt  time.Time `json:"created_at" bson:"created_at"`
	UpdatedAt  time.Time `json:"updated_at" bson:"updated_at"`

	// Populated for responses
	Patient *User `json:"patient,omitempty" bson:"-"`
	Author  *User `json:"author,omitempty" bson:"-"`
}

// NewMedicalRecord creates a new medical record/report
func NewMedicalRecord(patientID, authorID, authorName, authorRole string, recordType RecordType) *MedicalRecord {
	now := time.Now()
	return &MedicalRecord{
		ID:         uuid.New().String(),
		PatientID:  patientID,
		AuthorID:   authorID,
		AuthorName: authorName,
		AuthorRole: authorRole,
		Type:       recordType,
		Status:     RecordStatusDraft,
		SharedWith: []string{},
		CreatedAt:  now,
		UpdatedAt:  now,
	}
}

// CanView returns true if the given user (id/role) is allowed to view this record:
// the author, the patient it belongs to, an explicitly shared practitioner, or an admin.
func (m *MedicalRecord) CanView(userID, role string) bool {
	if role == string(RoleAdmin) {
		return true
	}
	if userID == m.PatientID || userID == m.AuthorID {
		return true
	}
	for _, id := range m.SharedWith {
		if id == userID {
			return true
		}
	}
	return false
}

type MedicalRecordCreateRequest struct {
	PatientID string `json:"patient_id"`
	Type      string `json:"type"`
	Title     string `json:"title"`
	Content   string `json:"content"`
	Diagnosis string `json:"diagnosis,omitempty"`
	BookingID string `json:"booking_id,omitempty"`
	Status    string `json:"status,omitempty"` // DRAFT (default) or FINALIZED
}

type MedicalRecordUpdateRequest struct {
	Title     string `json:"title,omitempty"`
	Content   string `json:"content,omitempty"`
	Diagnosis string `json:"diagnosis,omitempty"`
	Status    string `json:"status,omitempty"`
}

// MedicalRecordShareRequest shares a record with another practitioner by user ID
type MedicalRecordShareRequest struct {
	UserID string `json:"user_id"`
}

type MedicalRecordListQuery struct {
	PatientID string
	AuthorID  string
	Type      string
	Status    string
	Page      int
	Limit     int
	SortBy    string
	SortOrder string
}

type MedicalRecordListResponse struct {
	Data  []*MedicalRecord `json:"data"`
	Total int64            `json:"total"`
	Page  int              `json:"page"`
	Limit int              `json:"limit"`
}

// ========== LAB ORDERS (LAB SCIENTIST <-> DOCTOR FLOW) ==========

// LabOrderStatus represents the lifecycle of a lab test order
type LabOrderStatus string

const (
	LabOrderRequested  LabOrderStatus = "REQUESTED"   // doctor placed the order
	LabOrderInProgress LabOrderStatus = "IN_PROGRESS" // a lab scientist claimed it
	LabOrderCompleted  LabOrderStatus = "COMPLETED"   // result submitted & shared with doctor
	LabOrderCancelled  LabOrderStatus = "CANCELLED"
)

// LabOrderPriority represents how urgently a test should be run
type LabOrderPriority string

const (
	LabPriorityRoutine LabOrderPriority = "ROUTINE"
	LabPriorityUrgent  LabOrderPriority = "URGENT"
	LabPriorityStat    LabOrderPriority = "STAT"
)

// LabResultFlag flags a result value relative to its reference range
type LabResultFlag string

const (
	LabFlagNormal   LabResultFlag = "NORMAL"
	LabFlagLow      LabResultFlag = "LOW"
	LabFlagHigh     LabResultFlag = "HIGH"
	LabFlagCritical LabResultFlag = "CRITICAL"
)

// LabResultItem is a single structured measurement within a lab result
type LabResultItem struct {
	Name           string        `json:"name" bson:"name"`
	Value          string        `json:"value" bson:"value"`
	Unit           string        `json:"unit,omitempty" bson:"unit,omitempty"`
	ReferenceRange string        `json:"reference_range,omitempty" bson:"reference_range,omitempty"`
	Flag           LabResultFlag `json:"flag,omitempty" bson:"flag,omitempty"`
}

// LabOrder represents a lab test ordered by a doctor and fulfilled by a lab
// scientist. The result is routed back to the ordering doctor (and is visible
// to the patient) once the lab scientist submits it.
type LabOrder struct {
	ID               string           `json:"id" bson:"_id"`
	PatientID        string           `json:"patient_id" bson:"patient_id"`
	DoctorID         string           `json:"doctor_id" bson:"doctor_id"`
	DoctorName       string           `json:"doctor_name" bson:"doctor_name"`
	LabScientistID   string           `json:"lab_scientist_id,omitempty" bson:"lab_scientist_id,omitempty"`
	LabScientistName string           `json:"lab_scientist_name,omitempty" bson:"lab_scientist_name,omitempty"`
	TestNames        []string         `json:"test_names" bson:"test_names"`
	Priority         LabOrderPriority `json:"priority" bson:"priority"`
	ClinicalNotes    string           `json:"clinical_notes,omitempty" bson:"clinical_notes,omitempty"`
	Status           LabOrderStatus   `json:"status" bson:"status"`

	ResultSummary      string          `json:"result_summary,omitempty" bson:"result_summary,omitempty"`
	ResultItems        []LabResultItem `json:"result_items,omitempty" bson:"result_items,omitempty"`
	ResultFileURL      string          `json:"result_file_url,omitempty" bson:"result_file_url,omitempty"`
	SharedWithDoctorAt *time.Time      `json:"shared_with_doctor_at,omitempty" bson:"shared_with_doctor_at,omitempty"`

	RequestedAt time.Time  `json:"requested_at" bson:"requested_at"`
	CompletedAt *time.Time `json:"completed_at,omitempty" bson:"completed_at,omitempty"`
	CreatedAt   time.Time  `json:"created_at" bson:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at" bson:"updated_at"`

	// Populated for responses
	Patient      *User `json:"patient,omitempty" bson:"-"`
	Doctor       *User `json:"doctor,omitempty" bson:"-"`
	LabScientist *User `json:"lab_scientist,omitempty" bson:"-"`
}

// NewLabOrder creates a new lab order placed by a doctor
func NewLabOrder(patientID, doctorID, doctorName string, testNames []string, priority LabOrderPriority, clinicalNotes string) *LabOrder {
	now := time.Now()
	if priority == "" {
		priority = LabPriorityRoutine
	}
	return &LabOrder{
		ID:            uuid.New().String(),
		PatientID:     patientID,
		DoctorID:      doctorID,
		DoctorName:    doctorName,
		TestNames:     testNames,
		Priority:      priority,
		ClinicalNotes: clinicalNotes,
		Status:        LabOrderRequested,
		RequestedAt:   now,
		CreatedAt:     now,
		UpdatedAt:     now,
	}
}

type LabOrderCreateRequest struct {
	PatientID     string   `json:"patient_id"`
	TestNames     []string `json:"test_names"`
	Priority      string   `json:"priority,omitempty"`
	ClinicalNotes string   `json:"clinical_notes,omitempty"`
}

// LabOrderResultRequest is submitted by the lab scientist to complete an order.
// Completing an order automatically shares the result with the ordering doctor.
type LabOrderResultRequest struct {
	ResultSummary string          `json:"result_summary"`
	ResultItems   []LabResultItem `json:"result_items,omitempty"`
	ResultFileURL string          `json:"result_file_url,omitempty"`
}

type LabOrderListQuery struct {
	PatientID      string
	DoctorID       string
	LabScientistID string
	Status         string
	Page           int
	Limit          int
	SortBy         string
	SortOrder      string
}

type LabOrderListResponse struct {
	Data  []*LabOrder `json:"data"`
	Total int64       `json:"total"`
	Page  int         `json:"page"`
	Limit int         `json:"limit"`
}

// ========== PRESCRIPTIONS (DOCTOR -> PHARMACY FLOW) ==========

// PrescriptionStatus represents the lifecycle of a prescription
type PrescriptionStatus string

const (
	PrescriptionPending    PrescriptionStatus = "PENDING"    // doctor issued, awaiting a pharmacy
	PrescriptionProcessing PrescriptionStatus = "PROCESSING" // a pharmacist claimed it
	PrescriptionDispensed  PrescriptionStatus = "DISPENSED"
	PrescriptionCancelled  PrescriptionStatus = "CANCELLED"
)

// PrescriptionItem is a single medication line on a prescription
type PrescriptionItem struct {
	DrugName     string `json:"drug_name" bson:"drug_name"`
	Dosage       string `json:"dosage,omitempty" bson:"dosage,omitempty"`
	Frequency    string `json:"frequency,omitempty" bson:"frequency,omitempty"`
	Duration     string `json:"duration,omitempty" bson:"duration,omitempty"`
	Quantity     string `json:"quantity,omitempty" bson:"quantity,omitempty"`
	Instructions string `json:"instructions,omitempty" bson:"instructions,omitempty"`
}

// Prescription represents a prescription issued by a doctor which is routed
// to a pharmacy/pharmacist for fulfilment (dispensing).
type Prescription struct {
	ID             string             `json:"id" bson:"_id"`
	PatientID      string             `json:"patient_id" bson:"patient_id"`
	DoctorID       string             `json:"doctor_id" bson:"doctor_id"`
	DoctorName     string             `json:"doctor_name" bson:"doctor_name"`
	PharmacistID   string             `json:"pharmacist_id,omitempty" bson:"pharmacist_id,omitempty"`
	PharmacistName string             `json:"pharmacist_name,omitempty" bson:"pharmacist_name,omitempty"`
	Medications    []PrescriptionItem `json:"medications" bson:"medications"`
	Diagnosis      string             `json:"diagnosis,omitempty" bson:"diagnosis,omitempty"`
	Notes          string             `json:"notes,omitempty" bson:"notes,omitempty"`
	Status         PrescriptionStatus `json:"status" bson:"status"`
	DispensedAt    *time.Time         `json:"dispensed_at,omitempty" bson:"dispensed_at,omitempty"`
	DispenseNotes  string             `json:"dispense_notes,omitempty" bson:"dispense_notes,omitempty"`
	CreatedAt      time.Time          `json:"created_at" bson:"created_at"`
	UpdatedAt      time.Time          `json:"updated_at" bson:"updated_at"`

	// Populated for responses
	Patient    *User `json:"patient,omitempty" bson:"-"`
	Doctor     *User `json:"doctor,omitempty" bson:"-"`
	Pharmacist *User `json:"pharmacist,omitempty" bson:"-"`
}

// NewPrescription creates a new prescription issued by a doctor
func NewPrescription(patientID, doctorID, doctorName string, medications []PrescriptionItem, diagnosis, notes string) *Prescription {
	now := time.Now()
	return &Prescription{
		ID:          uuid.New().String(),
		PatientID:   patientID,
		DoctorID:    doctorID,
		DoctorName:  doctorName,
		Medications: medications,
		Diagnosis:   diagnosis,
		Notes:       notes,
		Status:      PrescriptionPending,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
}

type PrescriptionCreateRequest struct {
	PatientID   string             `json:"patient_id"`
	Medications []PrescriptionItem `json:"medications"`
	Diagnosis   string             `json:"diagnosis,omitempty"`
	Notes       string             `json:"notes,omitempty"`
}

// PrescriptionDispenseRequest is submitted by the pharmacist to mark a
// prescription fulfilled.
type PrescriptionDispenseRequest struct {
	DispenseNotes string `json:"dispense_notes,omitempty"`
}

type PrescriptionListQuery struct {
	PatientID    string
	DoctorID     string
	PharmacistID string
	Status       string
	Page         int
	Limit        int
	SortBy       string
	SortOrder    string
}

type PrescriptionListResponse struct {
	Data  []*Prescription `json:"data"`
	Total int64           `json:"total"`
	Page  int             `json:"page"`
	Limit int             `json:"limit"`
}