package handler

import (
	"encoding/json"
	"net/http"
	"strconv"

	"review-service/internal/admin"
)

type adminHandler struct {
	service *admin.AdminService
}

func newAdminHandler(s *admin.AdminService) *adminHandler {
	return &adminHandler{service: s}
}

func (h *adminHandler) GetAllReviews(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	reviews, err := h.service.GetAllReviews(r.Context())
	if err != nil {
		httpError(w, err)
		return
	}

	err = json.NewEncoder(w).Encode(reviews)
	if err != nil {
		httpError(w, err)
		return
	}
}

func (h *adminHandler) DeleteReview(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	reviewId, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		httpError(w, errNumber)
		return
	}

	err = h.service.DeleteReview(r.Context(), reviewId)
	if err != nil {
		httpError(w, err)
		return
	}
}

func (h *adminHandler) GetReports(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	reports, err := h.service.GetReports(r.Context())
	if err != nil {
		httpError(w, err)
		return
	}

	err = json.NewEncoder(w).Encode(&reports)
	if err != nil {
		httpError(w, err)
		return
	}
}

func (h *adminHandler) DeleteFakeReports(w http.ResponseWriter, r *http.Request) {
	reviewId, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		httpError(w, errNumber)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	err = h.service.DeleteFakeReports(r.Context(), reviewId)
	if err != nil {
		httpError(w, err)
		return
	}
}
