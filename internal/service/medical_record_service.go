package service

import (
	"context"
	"errors"

	"medcon/internal/models"
	"medcon/internal/repository"

	"go.mongodb.org/mongo-driver/bson"
)

type MedicalRecordService struct {
	recordRepo *repository.MedicalRecordRepository
	userRepo   *repository.UserRepository
}

func NewMedicalRecordService(recordRepo *repository.MedicalRecordRepository, userRepo *repository.UserRepository) *MedicalRecordService {
	return &MedicalRecordService{
		recordRepo: recordRepo,
		userRepo:   userRepo,
	}
}

func sanitizeUser(u *models.User) *models.User {
	if u == nil {
		return nil
	}
	u.PasswordHash = ""
	return u
}

func (s *MedicalRecordService) populate(ctx context.Context, r *models.MedicalRecord) {
	if patient, err := s.userRepo.GetByID(ctx, r.PatientID); err == nil && patient != nil {
		r.Patient = sanitizeUser(patient)
	}
	if author, err := s.userRepo.GetByID(ctx, r.AuthorID); err == nil && author != nil {
		r.Author = sanitizeUser(author)
	}
}

func (s *MedicalRecordService) CreateRecord(ctx context.Context, authorID string, req *models.MedicalRecordCreateRequest) (*models.MedicalRecord, error) {
	patient, err := s.userRepo.GetByID(ctx, req.PatientID)
	if err != nil {
		return nil, err
	}
	if patient == nil {
		return nil, errors.New("patient not found")
	}

	author, err := s.userRepo.GetByID(ctx, authorID)
	if err != nil {
		return nil, err
	}
	if author == nil {
		return nil, errors.New("author not found")
	}

	recordType := models.RecordType(req.Type)
	if recordType == "" {
		recordType = models.RecordGeneral
	}

	record := models.NewMedicalRecord(req.PatientID, authorID, author.Name, string(author.Role), recordType)
	record.Title = req.Title
	record.Content = req.Content
	record.Diagnosis = req.Diagnosis
	record.BookingID = req.BookingID
	if req.Status == string(models.RecordStatusFinalized) {
		record.Status = models.RecordStatusFinalized
	}

	if err := s.recordRepo.Create(ctx, record); err != nil {
		return nil, errors.New("failed to create medical record")
	}

	record.Patient = sanitizeUser(patient)
	record.Author = sanitizeUser(author)
	return record, nil
}

// GetRecord returns a record if the requesting user is permitted to see it
// (author, patient, an explicitly shared practitioner, or an admin).
func (s *MedicalRecordService) GetRecord(ctx context.Context, id, requesterID, requesterRole string) (*models.MedicalRecord, error) {
	record, err := s.recordRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if record == nil {
		return nil, errors.New("medical record not found")
	}
	if !record.CanView(requesterID, requesterRole) {
		return nil, errors.New("forbidden")
	}
	s.populate(ctx, record)
	return record, nil
}

func (s *MedicalRecordService) UpdateRecord(ctx context.Context, id, requesterID, requesterRole string, req *models.MedicalRecordUpdateRequest) (*models.MedicalRecord, error) {
	record, err := s.recordRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if record == nil {
		return nil, errors.New("medical record not found")
	}
	// Only the author or an admin can edit a note.
	if record.AuthorID != requesterID && requesterRole != string(models.RoleAdmin) {
		return nil, errors.New("forbidden")
	}

	updates := bson.M{}
	if req.Title != "" {
		updates["title"] = req.Title
	}
	if req.Content != "" {
		updates["content"] = req.Content
	}
	if req.Diagnosis != "" {
		updates["diagnosis"] = req.Diagnosis
	}
	if req.Status != "" {
		updates["status"] = req.Status
	}

	if len(updates) > 0 {
		if err := s.recordRepo.Update(ctx, id, updates); err != nil {
			return nil, errors.New("failed to update medical record")
		}
	}

	return s.GetRecord(ctx, id, requesterID, requesterRole)
}

func (s *MedicalRecordService) DeleteRecord(ctx context.Context, id, requesterID, requesterRole string) error {
	record, err := s.recordRepo.GetByID(ctx, id)
	if err != nil {
		return err
	}
	if record == nil {
		return errors.New("medical record not found")
	}
	if record.AuthorID != requesterID && requesterRole != string(models.RoleAdmin) {
		return errors.New("forbidden")
	}
	return s.recordRepo.Delete(ctx, id)
}

// ShareRecord grants another practitioner (by user ID) access to this record.
// Only the original author or an admin can share it further.
func (s *MedicalRecordService) ShareRecord(ctx context.Context, id, requesterID, requesterRole, targetUserID string) (*models.MedicalRecord, error) {
	record, err := s.recordRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if record == nil {
		return nil, errors.New("medical record not found")
	}
	if record.AuthorID != requesterID && requesterRole != string(models.RoleAdmin) {
		return nil, errors.New("forbidden")
	}

	target, err := s.userRepo.GetByID(ctx, targetUserID)
	if err != nil {
		return nil, err
	}
	if target == nil {
		return nil, errors.New("target user not found")
	}
	if target.Role == models.RolePatient {
		return nil, errors.New("records can only be shared with other practitioners")
	}

	if err := s.recordRepo.AddSharedUser(ctx, id, targetUserID); err != nil {
		return nil, errors.New("failed to share medical record")
	}

	return s.GetRecord(ctx, id, requesterID, requesterRole)
}

// ListRecords lists records visible to the requester. Patients only ever see
// their own records; practitioners can filter by patient/author/type, and
// only records they authored, are shared with, or (for admins) any record
// are returned.
func (s *MedicalRecordService) ListRecords(ctx context.Context, requesterID, requesterRole string, query *models.MedicalRecordListQuery) (*models.MedicalRecordListResponse, error) {
	if query.Page <= 0 {
		query.Page = 1
	}
	if query.Limit <= 0 || query.Limit > 100 {
		query.Limit = 20
	}

	filter := bson.M{}
	if query.PatientID != "" {
		filter["patient_id"] = query.PatientID
	}
	if query.AuthorID != "" {
		filter["author_id"] = query.AuthorID
	}
	if query.Type != "" {
		filter["type"] = query.Type
	}
	if query.Status != "" {
		filter["status"] = query.Status
	}

	switch requesterRole {
	case string(models.RoleAdmin):
		// no additional restriction
	case string(models.RolePatient):
		// Patients can only ever see their own records, regardless of what
		// patient_id they pass in.
		filter["patient_id"] = requesterID
	default:
		// Practitioners can only see records they authored or that were
		// explicitly shared with them - combined with any other filters
		// (e.g. patient_id, type) via $and so scoping by patient never
		// bypasses the access check.
		access := bson.M{"$or": []bson.M{
			{"author_id": requesterID},
			{"shared_with": requesterID},
		}}
		if len(filter) > 0 {
			existing := bson.M{}
			for k, v := range filter {
				existing[k] = v
			}
			filter = bson.M{"$and": []bson.M{existing, access}}
		} else {
			filter = access
		}
	}

	records, total, err := s.recordRepo.List(ctx, filter, query.Page, query.Limit, query.SortBy, query.SortOrder)
	if err != nil {
		return nil, err
	}

	for _, r := range records {
		s.populate(ctx, r)
	}

	return &models.MedicalRecordListResponse{
		Data:  records,
		Total: total,
		Page:  query.Page,
		Limit: query.Limit,
	}, nil
}