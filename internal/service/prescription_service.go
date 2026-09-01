package service

import (
	"context"
	"errors"
	"time"

	"medcon/internal/models"
	"medcon/internal/repository"

	"go.mongodb.org/mongo-driver/bson"
)

type PrescriptionService struct {
	rxRepo   *repository.PrescriptionRepository
	userRepo *repository.UserRepository
}

func NewPrescriptionService(rxRepo *repository.PrescriptionRepository, userRepo *repository.UserRepository) *PrescriptionService {
	return &PrescriptionService{
		rxRepo:   rxRepo,
		userRepo: userRepo,
	}
}

func (s *PrescriptionService) populate(ctx context.Context, p *models.Prescription) {
	if patient, err := s.userRepo.GetByID(ctx, p.PatientID); err == nil && patient != nil {
		p.Patient = sanitizeUser(patient)
	}
	if doctor, err := s.userRepo.GetByID(ctx, p.DoctorID); err == nil && doctor != nil {
		p.Doctor = sanitizeUser(doctor)
	}
	if p.PharmacistID != "" {
		if pharmacist, err := s.userRepo.GetByID(ctx, p.PharmacistID); err == nil && pharmacist != nil {
			p.Pharmacist = sanitizeUser(pharmacist)
		}
	}
}

// CreatePrescription is called by a doctor to issue a prescription for a patient.
func (s *PrescriptionService) CreatePrescription(ctx context.Context, doctorID string, req *models.PrescriptionCreateRequest) (*models.Prescription, error) {
	if req.PatientID == "" {
		return nil, errors.New("patient ID is required")
	}
	if len(req.Medications) == 0 {
		return nil, errors.New("at least one medication is required")
	}
	for _, med := range req.Medications {
		if med.DrugName == "" {
			return nil, errors.New("each medication requires a drug name")
		}
	}

	patient, err := s.userRepo.GetByID(ctx, req.PatientID)
	if err != nil {
		return nil, err
	}
	if patient == nil {
		return nil, errors.New("patient not found")
	}

	doctor, err := s.userRepo.GetByID(ctx, doctorID)
	if err != nil {
		return nil, err
	}
	if doctor == nil {
		return nil, errors.New("prescribing doctor not found")
	}
	if doctor.Role != models.RoleDoctor && doctor.Role != models.RoleAdmin {
		return nil, errors.New("only doctors can issue prescriptions")
	}

	rx := models.NewPrescription(req.PatientID, doctorID, doctor.Name, req.Medications, req.Diagnosis, req.Notes)

	if err := s.rxRepo.Create(ctx, rx); err != nil {
		return nil, errors.New("failed to create prescription")
	}

	rx.Patient = sanitizeUser(patient)
	rx.Doctor = sanitizeUser(doctor)
	return rx, nil
}

// GetPrescription returns a prescription if the requester is the prescribing
// doctor, the assigned pharmacist, the patient it belongs to, or an admin.
func (s *PrescriptionService) GetPrescription(ctx context.Context, id, requesterID, requesterRole string) (*models.Prescription, error) {
	rx, err := s.rxRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if rx == nil {
		return nil, errors.New("prescription not found")
	}
	if !s.canView(rx, requesterID, requesterRole) {
		return nil, errors.New("forbidden")
	}
	s.populate(ctx, rx)
	return rx, nil
}

func (s *PrescriptionService) canView(rx *models.Prescription, requesterID, requesterRole string) bool {
	if requesterRole == string(models.RoleAdmin) {
		return true
	}
	return requesterID == rx.PatientID || requesterID == rx.DoctorID || requesterID == rx.PharmacistID
}

// ClaimPrescription lets a pharmacist pick up a PENDING prescription to fill.
func (s *PrescriptionService) ClaimPrescription(ctx context.Context, id, pharmacistID string) (*models.Prescription, error) {
	rx, err := s.rxRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if rx == nil {
		return nil, errors.New("prescription not found")
	}
	if rx.Status != models.PrescriptionPending {
		return nil, errors.New("only pending prescriptions can be claimed")
	}

	pharmacist, err := s.userRepo.GetByID(ctx, pharmacistID)
	if err != nil {
		return nil, err
	}
	if pharmacist == nil {
		return nil, errors.New("pharmacist not found")
	}
	if pharmacist.Role != models.RolePharmacist && pharmacist.Role != models.RoleAdmin {
		return nil, errors.New("only pharmacists can claim prescriptions")
	}

	updates := bson.M{
		"pharmacist_id":   pharmacistID,
		"pharmacist_name": pharmacist.Name,
		"status":          models.PrescriptionProcessing,
	}
	if err := s.rxRepo.Update(ctx, id, updates); err != nil {
		return nil, errors.New("failed to claim prescription")
	}

	return s.GetPrescription(ctx, id, pharmacistID, string(pharmacist.Role))
}

// DispensePrescription is called by the assigned pharmacist to mark the
// medications as dispensed to the patient.
func (s *PrescriptionService) DispensePrescription(ctx context.Context, id, pharmacistID string, req *models.PrescriptionDispenseRequest) (*models.Prescription, error) {
	rx, err := s.rxRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if rx == nil {
		return nil, errors.New("prescription not found")
	}
	if rx.PharmacistID != pharmacistID {
		return nil, errors.New("only the assigned pharmacist can dispense this prescription")
	}
	if rx.Status != models.PrescriptionProcessing {
		return nil, errors.New("prescription must be in processing to be dispensed")
	}

	now := time.Now()
	updates := bson.M{
		"status":         models.PrescriptionDispensed,
		"dispensed_at":   now,
		"dispense_notes": req.DispenseNotes,
	}
	if err := s.rxRepo.Update(ctx, id, updates); err != nil {
		return nil, errors.New("failed to dispense prescription")
	}

	return s.GetPrescription(ctx, id, pharmacistID, string(models.RolePharmacist))
}

// CancelPrescription lets the prescribing doctor (or an admin) cancel a
// prescription that hasn't been dispensed yet.
func (s *PrescriptionService) CancelPrescription(ctx context.Context, id, requesterID, requesterRole string) (*models.Prescription, error) {
	rx, err := s.rxRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if rx == nil {
		return nil, errors.New("prescription not found")
	}
	if rx.DoctorID != requesterID && requesterRole != string(models.RoleAdmin) {
		return nil, errors.New("forbidden")
	}
	if rx.Status == models.PrescriptionDispensed {
		return nil, errors.New("a dispensed prescription cannot be cancelled")
	}

	if err := s.rxRepo.Update(ctx, id, bson.M{"status": models.PrescriptionCancelled}); err != nil {
		return nil, errors.New("failed to cancel prescription")
	}

	return s.GetPrescription(ctx, id, requesterID, requesterRole)
}

// ListPrescriptions returns prescriptions visible to the requester: their
// own for patients, ones they issued for doctors, ones assigned to them for
// pharmacists (plus the unclaimed queue), and everything for admins.
func (s *PrescriptionService) ListPrescriptions(ctx context.Context, requesterID, requesterRole string, query *models.PrescriptionListQuery) (*models.PrescriptionListResponse, error) {
	if query.Page <= 0 {
		query.Page = 1
	}
	if query.Limit <= 0 || query.Limit > 100 {
		query.Limit = 20
	}

	filter := bson.M{}
	if query.Status != "" {
		filter["status"] = query.Status
	}

	switch requesterRole {
	case string(models.RoleAdmin):
		if query.PatientID != "" {
			filter["patient_id"] = query.PatientID
		}
		if query.DoctorID != "" {
			filter["doctor_id"] = query.DoctorID
		}
		if query.PharmacistID != "" {
			filter["pharmacist_id"] = query.PharmacistID
		}
	case string(models.RolePatient):
		filter["patient_id"] = requesterID
	case string(models.RoleDoctor):
		filter["doctor_id"] = requesterID
	case string(models.RolePharmacist):
		if query.Status == string(models.PrescriptionPending) || query.Status == "" {
			// Unclaimed queue: any pharmacist may see PENDING prescriptions,
			// plus the ones already assigned to them.
			filter["$or"] = []bson.M{
				{"status": models.PrescriptionPending},
				{"pharmacist_id": requesterID},
			}
		} else {
			filter["pharmacist_id"] = requesterID
		}
	default:
		filter["patient_id"] = requesterID
	}

	prescriptions, total, err := s.rxRepo.List(ctx, filter, query.Page, query.Limit, query.SortBy, query.SortOrder)
	if err != nil {
		return nil, err
	}

	for _, p := range prescriptions {
		s.populate(ctx, p)
	}

	return &models.PrescriptionListResponse{
		Data:  prescriptions,
		Total: total,
		Page:  query.Page,
		Limit: query.Limit,
	}, nil
}