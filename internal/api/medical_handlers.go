package api

import (
	"encoding/json"
	"net/http"
	"strconv"

	"medcon/internal/auth"
	"medcon/internal/models"
)

// ── Medical Records (Notes / Reports) ──

func (h *Handler) CreateMedicalRecord(w http.ResponseWriter, r *http.Request) {
	claims := auth.GetUser(r)
	if claims == nil {
		auth.ErrorJSON(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	var req models.MedicalRecordCreateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		auth.ErrorJSON(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	if req.PatientID == "" || req.Title == "" {
		auth.ErrorJSON(w, http.StatusBadRequest, "patient_id and title are required")
		return
	}

	record, err := h.MedicalRecordService.CreateRecord(r.Context(), claims.UserID(), &req)
	if err != nil {
		auth.ErrorJSON(w, http.StatusBadRequest, err.Error())
		return
	}

	auth.JSON(w, http.StatusCreated, record)
}

func (h *Handler) ListMedicalRecords(w http.ResponseWriter, r *http.Request) {
	claims := auth.GetUser(r)
	if claims == nil {
		auth.ErrorJSON(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	page := 1
	limit := 20
	if p := r.URL.Query().Get("page"); p != "" {
		if parsed, err := strconv.Atoi(p); err == nil && parsed > 0 {
			page = parsed
		}
	}
	if l := r.URL.Query().Get("limit"); l != "" {
		if parsed, err := strconv.Atoi(l); err == nil && parsed > 0 && parsed <= 100 {
			limit = parsed
		}
	}

	query := &models.MedicalRecordListQuery{
		PatientID: r.URL.Query().Get("patient_id"),
		AuthorID:  r.URL.Query().Get("author_id"),
		Type:      r.URL.Query().Get("type"),
		Status:    r.URL.Query().Get("status"),
		Page:      page,
		Limit:     limit,
		SortBy:    r.URL.Query().Get("sort_by"),
		SortOrder: r.URL.Query().Get("sort_order"),
	}
	if query.SortOrder == "" {
		query.SortOrder = "desc"
	}

	resp, err := h.MedicalRecordService.ListRecords(r.Context(), claims.UserID(), claims.AppRole(), query)
	if err != nil {
		auth.ErrorJSON(w, http.StatusInternalServerError, "Failed to list medical records")
		return
	}

	auth.JSON(w, http.StatusOK, resp)
}

func (h *Handler) GetMedicalRecord(w http.ResponseWriter, r *http.Request) {
	claims := auth.GetUser(r)
	if claims == nil {
		auth.ErrorJSON(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	id := r.PathValue("id")
	if id == "" {
		auth.ErrorJSON(w, http.StatusBadRequest, "Medical record ID is required")
		return
	}

	record, err := h.MedicalRecordService.GetRecord(r.Context(), id, claims.UserID(), claims.AppRole())
	if err != nil {
		if err.Error() == "forbidden" {
			auth.ErrorJSON(w, http.StatusForbidden, "You do not have access to this medical record")
			return
		}
		auth.ErrorJSON(w, http.StatusNotFound, err.Error())
		return
	}

	auth.JSON(w, http.StatusOK, record)
}

func (h *Handler) UpdateMedicalRecord(w http.ResponseWriter, r *http.Request) {
	claims := auth.GetUser(r)
	if claims == nil {
		auth.ErrorJSON(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	id := r.PathValue("id")
	if id == "" {
		auth.ErrorJSON(w, http.StatusBadRequest, "Medical record ID is required")
		return
	}

	var req models.MedicalRecordUpdateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		auth.ErrorJSON(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	record, err := h.MedicalRecordService.UpdateRecord(r.Context(), id, claims.UserID(), claims.AppRole(), &req)
	if err != nil {
		if err.Error() == "forbidden" {
			auth.ErrorJSON(w, http.StatusForbidden, "Only the author can edit this medical record")
			return
		}
		auth.ErrorJSON(w, http.StatusBadRequest, err.Error())
		return
	}

	auth.JSON(w, http.StatusOK, record)
}

func (h *Handler) DeleteMedicalRecord(w http.ResponseWriter, r *http.Request) {
	claims := auth.GetUser(r)
	if claims == nil {
		auth.ErrorJSON(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	id := r.PathValue("id")
	if id == "" {
		auth.ErrorJSON(w, http.StatusBadRequest, "Medical record ID is required")
		return
	}

	if err := h.MedicalRecordService.DeleteRecord(r.Context(), id, claims.UserID(), claims.AppRole()); err != nil {
		if err.Error() == "forbidden" {
			auth.ErrorJSON(w, http.StatusForbidden, "Only the author can delete this medical record")
			return
		}
		auth.ErrorJSON(w, http.StatusBadRequest, err.Error())
		return
	}

	auth.JSON(w, http.StatusOK, map[string]string{"message": "Medical record deleted"})
}

func (h *Handler) ShareMedicalRecord(w http.ResponseWriter, r *http.Request) {
	claims := auth.GetUser(r)
	if claims == nil {
		auth.ErrorJSON(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	id := r.PathValue("id")
	if id == "" {
		auth.ErrorJSON(w, http.StatusBadRequest, "Medical record ID is required")
		return
	}

	var req models.MedicalRecordShareRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		auth.ErrorJSON(w, http.StatusBadRequest, "Invalid request body")
		return
	}
	if req.UserID == "" {
		auth.ErrorJSON(w, http.StatusBadRequest, "user_id is required")
		return
	}

	record, err := h.MedicalRecordService.ShareRecord(r.Context(), id, claims.UserID(), claims.AppRole(), req.UserID)
	if err != nil {
		if err.Error() == "forbidden" {
			auth.ErrorJSON(w, http.StatusForbidden, "Only the author can share this medical record")
			return
		}
		auth.ErrorJSON(w, http.StatusBadRequest, err.Error())
		return
	}

	auth.JSON(w, http.StatusOK, record)
}