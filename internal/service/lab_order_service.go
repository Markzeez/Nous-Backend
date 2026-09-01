package service

import (
	"context"
	"errors"
	"time"

	"medcon/internal/models"
	"medcon/internal/repository"

	"go.mongodb.org/mongo-driver/bson"
)

type LabOrderService struct {
	labRepo  *repository.LabOrderRepository
	userRepo *repository.UserRepository
}

func NewLabOrderService(labRepo *repository.LabOrderRepository, userRepo *repository.UserRepository) *LabOrderService {
	return &LabOrderService{
		labRepo:  labRepo,
		userRepo: userRepo,
	}
}

func (s *LabOrderService) populate(ctx context.Context, o *models.LabOrder) {
	if patient, err := s.userRepo.GetByID(ctx, o.PatientID); err == nil && patient != nil {
		o.Patient = sanitizeUser(patient)
	}
	if doctor, err := s.userRepo.GetByID(ctx, o.DoctorID); err == nil && doctor != nil {
		o.Doctor = sanitizeUser(doctor)
	}
	if o.LabScientistID != "" {
		if labSci, err := s.userRepo.GetByID(ctx, o.LabScientistID); err == nil && labSci != nil {
			o.LabScientist = sanitizeUser(labSci)
		}
	}
}

// CreateOrder is called by a doctor to request a lab test for a patient.
func (s *LabOrderService) CreateOrder(ctx context.Context, doctorID string, req *models.LabOrderCreateRequest) (*models.LabOrder, error) {
	if req.PatientID == "" {
		return nil, errors.New("patient ID is required")
	}
	if len(req.TestNames) == 0 {
		return nil, errors.New("at least one test name is required")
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
		return nil, errors.New("ordering doctor not found")
	}
	if doctor.Role != models.RoleDoctor && doctor.Role != models.RoleAdmin {
		return nil, errors.New("only doctors can order lab tests")
	}

	order := models.NewLabOrder(req.PatientID, doctorID, doctor.Name, req.TestNames, models.LabOrderPriority(req.Priority), req.ClinicalNotes)

	if err := s.labRepo.Create(ctx, order); err != nil {
		return nil, errors.New("failed to create lab order")
	}

	order.Patient = sanitizeUser(patient)
	order.Doctor = sanitizeUser(doctor)
	return order, nil
}

// GetOrder returns an order if the requester is the ordering doctor, the
// assigned lab scientist, the patient it belongs to, or an admin.
func (s *LabOrderService) GetOrder(ctx context.Context, id, requesterID, requesterRole string) (*models.LabOrder, error) {
	order, err := s.labRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if order == nil {
		return nil, errors.New("lab order not found")
	}
	if !s.canView(order, requesterID, requesterRole) {
		return nil, errors.New("forbidden")
	}
	s.populate(ctx, order)
	return order, nil
}

func (s *LabOrderService) canView(order *models.LabOrder, requesterID, requesterRole string) bool {
	if requesterRole == string(models.RoleAdmin) {
		return true
	}
	return requesterID == order.PatientID || requesterID == order.DoctorID || requesterID == order.LabScientistID
}

// ClaimOrder lets an available lab scientist pick up a REQUESTED order and
// begin processing it.
func (s *LabOrderService) ClaimOrder(ctx context.Context, id, labScientistID string) (*models.LabOrder, error) {
	order, err := s.labRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if order == nil {
		return nil, errors.New("lab order not found")
	}
	if order.Status != models.LabOrderRequested {
		return nil, errors.New("only requested orders can be claimed")
	}

	labSci, err := s.userRepo.GetByID(ctx, labScientistID)
	if err != nil {
		return nil, err
	}
	if labSci == nil {
		return nil, errors.New("lab scientist not found")
	}
	if labSci.Role != models.RoleLabScientist && labSci.Role != models.RoleAdmin {
		return nil, errors.New("only lab scientists can claim lab orders")
	}

	updates := bson.M{
		"lab_scientist_id":   labScientistID,
		"lab_scientist_name": labSci.Name,
		"status":             models.LabOrderInProgress,
	}
	if err := s.labRepo.Update(ctx, id, updates); err != nil {
		return nil, errors.New("failed to claim lab order")
	}

	return s.GetOrder(ctx, id, labScientistID, string(labSci.Role))
}

// SubmitResult is called by the assigned lab scientist to complete the order.
// Completing the order marks it shared with the ordering doctor (and, by
// extension, visible to the patient) at that moment.
func (s *LabOrderService) SubmitResult(ctx context.Context, id, labScientistID string, req *models.LabOrderResultRequest) (*models.LabOrder, error) {
	order, err := s.labRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if order == nil {
		return nil, errors.New("lab order not found")
	}
	if order.LabScientistID != labScientistID {
		return nil, errors.New("only the assigned lab scientist can submit results for this order")
	}
	if order.Status != models.LabOrderInProgress {
		return nil, errors.New("order must be in progress to submit a result")
	}
	if req.ResultSummary == "" && len(req.ResultItems) == 0 {
		return nil, errors.New("a result summary or result items are required")
	}

	now := time.Now()
	updates := bson.M{
		"result_summary":        req.ResultSummary,
		"result_items":          req.ResultItems,
		"result_file_url":       req.ResultFileURL,
		"status":                models.LabOrderCompleted,
		"completed_at":          now,
		"shared_with_doctor_at": now, // auto-share the result with the ordering doctor
	}
	if err := s.labRepo.Update(ctx, id, updates); err != nil {
		return nil, errors.New("failed to submit lab result")
	}

	return s.GetOrder(ctx, id, labScientistID, string(models.RoleLabScientist))
}

// CancelOrder lets the ordering doctor (or an admin) cancel a pending order.
func (s *LabOrderService) CancelOrder(ctx context.Context, id, requesterID, requesterRole string) (*models.LabOrder, error) {
	order, err := s.labRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if order == nil {
		return nil, errors.New("lab order not found")
	}
	if order.DoctorID != requesterID && requesterRole != string(models.RoleAdmin) {
		return nil, errors.New("forbidden")
	}
	if order.Status == models.LabOrderCompleted {
		return nil, errors.New("a completed order cannot be cancelled")
	}

	if err := s.labRepo.Update(ctx, id, bson.M{"status": models.LabOrderCancelled}); err != nil {
		return nil, errors.New("failed to cancel lab order")
	}

	return s.GetOrder(ctx, id, requesterID, requesterRole)
}

// ListOrders returns lab orders visible to the requester: their own orders
// for patients, orders they placed for doctors, orders assigned to them for
// lab scientists, and everything for admins.
func (s *LabOrderService) ListOrders(ctx context.Context, requesterID, requesterRole string, query *models.LabOrderListQuery) (*models.LabOrderListResponse, error) {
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
		if query.LabScientistID != "" {
			filter["lab_scientist_id"] = query.LabScientistID
		}
	case string(models.RolePatient):
		filter["patient_id"] = requesterID
	case string(models.RoleDoctor):
		filter["doctor_id"] = requesterID
	case string(models.RoleLabScientist):
		if query.Status == string(models.LabOrderRequested) || query.Status == "" {
			// Unclaimed queue: any lab scientist may see REQUESTED orders,
			// plus the ones already assigned to them.
			filter["$or"] = []bson.M{
				{"status": models.LabOrderRequested},
				{"lab_scientist_id": requesterID},
			}
		} else {
			filter["lab_scientist_id"] = requesterID
		}
	default:
		filter["patient_id"] = requesterID
	}

	orders, total, err := s.labRepo.List(ctx, filter, query.Page, query.Limit, query.SortBy, query.SortOrder)
	if err != nil {
		return nil, err
	}

	for _, o := range orders {
		s.populate(ctx, o)
	}

	return &models.LabOrderListResponse{
		Data:  orders,
		Total: total,
		Page:  query.Page,
		Limit: query.Limit,
	}, nil
}