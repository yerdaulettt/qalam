package handler

import (
	"encoding/json"
	"net/http"
	"strconv"

	"review-service/internal/review"
)

type reviewHandler struct {
	service *review.ReviewService
}

func newReviewHandler(s *review.ReviewService) *reviewHandler {
	return &reviewHandler{service: s}
}

func (h *reviewHandler) GetReviews(w http.ResponseWriter, r *http.Request) {
	bookId, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		httpError(w, errNumber)
		return
	}

	query := r.URL.Query()

	cursor, err := strconv.Atoi(query.Get("cursor"))
	if err != nil && query.Has("cursor") {
		httpError(w, errNumber)
		return
	}

	limit, err := strconv.Atoi(query.Get("limit"))
	if err != nil && query.Has("limit") {
		httpError(w, errNumber)
		return
	}

	reviews, err := h.service.GetReviews(r.Context(), bookId, cursor, limit)
	if err != nil {
		httpError(w, err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	err = json.NewEncoder(w).Encode(reviews)
	if err != nil {
		httpError(w, err)
	}
}

func (h *reviewHandler) GetUserReviews(w http.ResponseWriter, r *http.Request) {
	username := r.PathValue("username")

	query := r.URL.Query()

	cursor, err := strconv.Atoi(query.Get("cursor"))
	if err != nil && query.Has("cursor") {
		httpError(w, errNumber)
		return
	}

	limit, err := strconv.Atoi(query.Get("limit"))
	if err != nil && query.Has("limit") {
		httpError(w, errNumber)
		return
	}

	reviews, err := h.service.GetUserReviews(r.Context(), username, cursor, limit)
	if err != nil {
		httpError(w, err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	err = json.NewEncoder(w).Encode(reviews)
	if err != nil {
		httpError(w, err)
	}
}

func (h *reviewHandler) GetMyReviews(w http.ResponseWriter, r *http.Request) {
	userId, ok := r.Context().Value("userId").(int)
	if !ok {
		httpError(w, errUserId)
		return
	}

	reviews, err := h.service.GetMyReviews(r.Context(), userId)
	if err != nil {
		httpError(w, err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	err = json.NewEncoder(w).Encode(reviews)
	if err != nil {
		httpError(w, err)
	}
}

func (h *reviewHandler) AddReview(w http.ResponseWriter, r *http.Request) {
	bookId, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		httpError(w, errNumber)
		return
	}

	userId, ok := r.Context().Value("userId").(int)
	if !ok {
		httpError(w, errUserId)
		return
	}

	var newReview struct {
		Content string `json:"content"`
	}

	err = json.NewDecoder(r.Body).Decode(&newReview)
	if err != nil {
		httpError(w, errJson)
		return
	}

	err = h.service.AddReview(r.Context(), newReview.Content, userId, bookId)
	if err != nil {
		httpError(w, err)
		return
	}

	w.WriteHeader(http.StatusCreated)
}

func (h *reviewHandler) ReviewLike(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		httpError(w, errNumber)
		return
	}

	userId, ok := r.Context().Value("userId").(int)
	if !ok {
		httpError(w, errUserId)
		return
	}

	liked, err := strconv.ParseBool(r.URL.Query().Get("liked"))
	if err != nil {
		liked = true
	}

	err = h.service.ReviewLike(r.Context(), id, userId, liked)
	if err != nil {
		httpError(w, err)
		return
	}
}

func (h *reviewHandler) UpdateReview(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		httpError(w, errNumber)
		return
	}

	userId, ok := r.Context().Value("userId").(int)
	if !ok {
		httpError(w, errUserId)
		return
	}

	var newReview struct {
		Content string `json:"content"`
	}

	err = json.NewDecoder(r.Body).Decode(&newReview)
	if err != nil {
		httpError(w, errJson)
		return
	}

	err = h.service.UpdateReview(r.Context(), newReview.Content, id, userId)
	if err != nil {
		httpError(w, err)
		return
	}
}

func (h *reviewHandler) DeleteReview(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		httpError(w, errNumber)
		return
	}

	userId, ok := r.Context().Value("userId").(int)
	if !ok {
		httpError(w, errUserId)
		return
	}

	err = h.service.DeleteReview(r.Context(), id, userId)
	if err != nil {
		httpError(w, err)
		return
	}
}

func (h *reviewHandler) ReportReview(w http.ResponseWriter, r *http.Request) {
	reviewId, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		httpError(w, errNumber)
		return
	}

	var report struct {
		Problem string `json:"problem"`
	}

	err = json.NewDecoder(r.Body).Decode(&report)
	if err != nil {
		httpError(w, errJson)
		return
	}

	err = h.service.ReportReview(r.Context(), reviewId, report.Problem)
	if err != nil {
		httpError(w, err)
		return
	}

	w.WriteHeader(http.StatusCreated)
}
