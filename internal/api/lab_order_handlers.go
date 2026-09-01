package api

import (
	"encoding/json"
	"net/http"
	"strconv"

	"medcon/internal/auth"
	"medcon/internal/models"
)

// ── Lab Orders (Doctor orders a test -> Lab Scientist fulfills -> result routes back to Doctor) ──

func (h *Handler) CreateLabOrder(w http.ResponseWriter, r *http.Request) {
	claims := auth.GetUser(r)
	if claims == nil {
		auth.ErrorJSON(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	var req models.LabOrderCreateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		auth.ErrorJSON(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	order, err := h.LabOrderService.CreateOrder(r.Context(), claims.UserID(), &req)
	if err != nil {
		auth.ErrorJSON(w, http.StatusBadRequest, err.Error())
		return
	}

	auth.JSON(w, http.StatusCreated, order)
}

func (h *Handler) GetLabOrder(w http.ResponseWriter, r *http.Request) {
	claims := auth.GetUser(r)
	if claims == nil {
		auth.ErrorJSON(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	id := r.PathValue("id")
	if id == "" {
		auth.ErrorJSON(w, http.StatusBadRequest, "Lab order ID is required")
		return
	}

	order, err := h.LabOrderService.GetOrder(r.Context(), id, claims.UserID(), claims.AppRole())
	if err != nil {
		if err.Error() == "forbidden" {
			auth.ErrorJSON(w, http.StatusForbidden, "You do not have access to this lab order")
			return
		}
		auth.ErrorJSON(w, http.StatusNotFound, err.Error())
		return
	}

	auth.JSON(w, http.StatusOK, order)
}

// ClaimLabOrder lets a lab scientist pick up a requested order to process.
func (h *Handler) ClaimLabOrder(w http.ResponseWriter, r *http.Request) {
	claims := auth.GetUser(r)
	if claims == nil {
		auth.ErrorJSON(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	id := r.PathValue("id")
	if id == "" {
		auth.ErrorJSON(w, http.StatusBadRequest, "Lab order ID is required")
		return
	}

	order, err := h.LabOrderService.ClaimOrder(r.Context(), id, claims.UserID())
	if err != nil {
		auth.ErrorJSON(w, http.StatusBadRequest, err.Error())
		return
	}

	auth.JSON(w, http.StatusOK, order)
}

// SubmitLabResult lets the assigned lab scientist submit the result, which
// automatically shares it with the ordering doctor.
func (h *Handler) SubmitLabResult(w http.ResponseWriter, r *http.Request) {
	claims := auth.GetUser(r)
	if claims == nil {
		auth.ErrorJSON(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	id := r.PathValue("id")
	if id == "" {
		auth.ErrorJSON(w, http.StatusBadRequest, "Lab order ID is required")
		return
	}

	var req models.LabOrderResultRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		auth.ErrorJSON(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	order, err := h.LabOrderService.SubmitResult(r.Context(), id, claims.UserID(), &req)
	if err != nil {
		auth.ErrorJSON(w, http.StatusBadRequest, err.Error())
		return
	}

	auth.JSON(w, http.StatusOK, order)
}

func (h *Handler) CancelLabOrder(w http.ResponseWriter, r *http.Request) {
	claims := auth.GetUser(r)
	if claims == nil {
		auth.ErrorJSON(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	id := r.PathValue("id")
	if id == "" {
		auth.ErrorJSON(w, http.StatusBadRequest, "Lab order ID is required")
		return
	}

	order, err := h.LabOrderService.CancelOrder(r.Context(), id, claims.UserID(), claims.AppRole())
	if err != nil {
		if err.Error() == "forbidden" {
			auth.ErrorJSON(w, http.StatusForbidden, "Only the ordering doctor can cancel this order")
			return
		}
		auth.ErrorJSON(w, http.StatusBadRequest, err.Error())
		return
	}

	auth.JSON(w, http.StatusOK, order)
}

func (h *Handler) ListLabOrders(w http.ResponseWriter, r *http.Request) {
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

	query := &models.LabOrderListQuery{
		PatientID:      r.URL.Query().Get("patient_id"),
		DoctorID:       r.URL.Query().Get("doctor_id"),
		LabScientistID: r.URL.Query().Get("lab_scientist_id"),
		Status:         r.URL.Query().Get("status"),
		Page:           page,
		Limit:          limit,
		SortBy:         r.URL.Query().Get("sort_by"),
		SortOrder:      r.URL.Query().Get("sort_order"),
	}
	if query.SortOrder == "" {
		query.SortOrder = "desc"
	}

	response, err := h.LabOrderService.ListOrders(r.Context(), claims.UserID(), claims.AppRole(), query)
	if err != nil {
		auth.ErrorJSON(w, http.StatusInternalServerError, "Failed to list lab orders")
		return
	}

	auth.JSON(w, http.StatusOK, response)
}