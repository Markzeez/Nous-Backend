package api

import (
	"encoding/json"
	"net/http"
	"strconv"

	"medcon/internal/auth"
	"medcon/internal/models"
)

// ── Prescriptions (Doctor issues -> Pharmacist claims & dispenses) ──

func (h *Handler) CreatePrescription(w http.ResponseWriter, r *http.Request) {
	claims := auth.GetUser(r)
	if claims == nil {
		auth.ErrorJSON(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	var req models.PrescriptionCreateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		auth.ErrorJSON(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	rx, err := h.PrescriptionService.CreatePrescription(r.Context(), claims.UserID(), &req)
	if err != nil {
		auth.ErrorJSON(w, http.StatusBadRequest, err.Error())
		return
	}

	auth.JSON(w, http.StatusCreated, rx)
}

func (h *Handler) GetPrescription(w http.ResponseWriter, r *http.Request) {
	claims := auth.GetUser(r)
	if claims == nil {
		auth.ErrorJSON(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	id := r.PathValue("id")
	if id == "" {
		auth.ErrorJSON(w, http.StatusBadRequest, "Prescription ID is required")
		return
	}

	rx, err := h.PrescriptionService.GetPrescription(r.Context(), id, claims.UserID(), claims.AppRole())
	if err != nil {
		if err.Error() == "forbidden" {
			auth.ErrorJSON(w, http.StatusForbidden, "You do not have access to this prescription")
			return
		}
		auth.ErrorJSON(w, http.StatusNotFound, err.Error())
		return
	}

	auth.JSON(w, http.StatusOK, rx)
}

// ClaimPrescription lets a pharmacist pick up a pending prescription to fill.
func (h *Handler) ClaimPrescription(w http.ResponseWriter, r *http.Request) {
	claims := auth.GetUser(r)
	if claims == nil {
		auth.ErrorJSON(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	id := r.PathValue("id")
	if id == "" {
		auth.ErrorJSON(w, http.StatusBadRequest, "Prescription ID is required")
		return
	}

	rx, err := h.PrescriptionService.ClaimPrescription(r.Context(), id, claims.UserID())
	if err != nil {
		auth.ErrorJSON(w, http.StatusBadRequest, err.Error())
		return
	}

	auth.JSON(w, http.StatusOK, rx)
}

// DispensePrescription lets the assigned pharmacist mark the medication as dispensed.
func (h *Handler) DispensePrescription(w http.ResponseWriter, r *http.Request) {
	claims := auth.GetUser(r)
	if claims == nil {
		auth.ErrorJSON(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	id := r.PathValue("id")
	if id == "" {
		auth.ErrorJSON(w, http.StatusBadRequest, "Prescription ID is required")
		return
	}

	var req models.PrescriptionDispenseRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		auth.ErrorJSON(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	rx, err := h.PrescriptionService.DispensePrescription(r.Context(), id, claims.UserID(), &req)
	if err != nil {
		auth.ErrorJSON(w, http.StatusBadRequest, err.Error())
		return
	}

	auth.JSON(w, http.StatusOK, rx)
}

func (h *Handler) CancelPrescription(w http.ResponseWriter, r *http.Request) {
	claims := auth.GetUser(r)
	if claims == nil {
		auth.ErrorJSON(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	id := r.PathValue("id")
	if id == "" {
		auth.ErrorJSON(w, http.StatusBadRequest, "Prescription ID is required")
		return
	}

	rx, err := h.PrescriptionService.CancelPrescription(r.Context(), id, claims.UserID(), claims.AppRole())
	if err != nil {
		if err.Error() == "forbidden" {
			auth.ErrorJSON(w, http.StatusForbidden, "Only the prescribing doctor can cancel this prescription")
			return
		}
		auth.ErrorJSON(w, http.StatusBadRequest, err.Error())
		return
	}

	auth.JSON(w, http.StatusOK, rx)
}

func (h *Handler) ListPrescriptions(w http.ResponseWriter, r *http.Request) {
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

	query := &models.PrescriptionListQuery{
		PatientID:    r.URL.Query().Get("patient_id"),
		DoctorID:     r.URL.Query().Get("doctor_id"),
		PharmacistID: r.URL.Query().Get("pharmacist_id"),
		Status:       r.URL.Query().Get("status"),
		Page:         page,
		Limit:        limit,
		SortBy:       r.URL.Query().Get("sort_by"),
		SortOrder:    r.URL.Query().Get("sort_order"),
	}
	if query.SortOrder == "" {
		query.SortOrder = "desc"
	}

	response, err := h.PrescriptionService.ListPrescriptions(r.Context(), claims.UserID(), claims.AppRole(), query)
	if err != nil {
		auth.ErrorJSON(w, http.StatusInternalServerError, "Failed to list prescriptions")
		return
	}

	auth.JSON(w, http.StatusOK, response)
}