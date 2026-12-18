package httphandler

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
	w.Header().Set("Content-Type", "application/json")

	bookId, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		errorResponse(w, errNumber)
		return
	}

	query := r.URL.Query()

	cursor, err := strconv.Atoi(query.Get("cursor"))
	if err != nil && query.Has("cursor") {
		errorResponse(w, errNumber)
		return
	}

	limit, err := strconv.Atoi(query.Get("limit"))
	if err != nil && query.Has("limit") {
		errorResponse(w, errNumber)
		return
	}

	reviews, err := h.service.GetReviews(r.Context(), bookId, cursor, limit)
	if err != nil {
		errorResponse(w, err)
		return
	}

	err = json.NewEncoder(w).Encode(reviews)
	if err != nil {
		errorResponse(w, err)
	}
}

func (h *reviewHandler) GetUserReviews(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	username := r.PathValue("username")

	query := r.URL.Query()

	cursor, err := strconv.Atoi(query.Get("cursor"))
	if err != nil && query.Has("cursor") {
		errorResponse(w, errNumber)
		return
	}

	limit, err := strconv.Atoi(query.Get("limit"))
	if err != nil && query.Has("limit") {
		errorResponse(w, errNumber)
		return
	}

	reviews, err := h.service.GetUserReviews(r.Context(), username, cursor, limit)
	if err != nil {
		errorResponse(w, err)
		return
	}

	err = json.NewEncoder(w).Encode(reviews)
	if err != nil {
		errorResponse(w, err)
	}
}

func (h *reviewHandler) GetMyReviews(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	userId, ok := r.Context().Value("userId").(int)
	if !ok {
		errorResponse(w, errUserId)
		return
	}

	reviews, err := h.service.GetMyReviews(r.Context(), userId)
	if err != nil {
		errorResponse(w, err)
		return
	}

	err = json.NewEncoder(w).Encode(reviews)
	if err != nil {
		errorResponse(w, err)
	}
}

func (h *reviewHandler) AddReview(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	bookId, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		errorResponse(w, errNumber)
		return
	}

	userId, ok := r.Context().Value("userId").(int)
	if !ok {
		errorResponse(w, errUserId)
		return
	}

	var newReview struct {
		Content string `json:"content"`
	}

	err = json.NewDecoder(r.Body).Decode(&newReview)
	if err != nil {
		errorResponse(w, err)
		return
	}

	err = h.service.AddReview(r.Context(), newReview.Content, userId, bookId)
	if err != nil {
		errorResponse(w, err)
		return
	}

	w.WriteHeader(http.StatusCreated)
}

func (h *reviewHandler) ReviewLike(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	reviewId, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		errorResponse(w, errNumber)
		return
	}

	userId, ok := r.Context().Value("userId").(int)
	if !ok {
		errorResponse(w, errUserId)
		return
	}

	liked, err := strconv.ParseBool(r.URL.Query().Get("liked"))
	if err != nil {
		liked = true
	}

	err = h.service.ReviewLike(r.Context(), reviewId, userId, liked)
	if err != nil {
		errorResponse(w, err)
		return
	}

	w.Write([]byte(`{"message": "ok"}`))
}

func (h *reviewHandler) UpdateReview(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	reviewId, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		errorResponse(w, errNumber)
		return
	}

	userId, ok := r.Context().Value("userId").(int)
	if !ok {
		errorResponse(w, errUserId)
		return
	}

	var newReview struct {
		Content string `json:"content"`
	}

	err = json.NewDecoder(r.Body).Decode(&newReview)
	if err != nil {
		errorResponse(w, err)
		return
	}

	err = h.service.UpdateReview(r.Context(), newReview.Content, reviewId, userId)
	if err != nil {
		errorResponse(w, err)
		return
	}
}

func (h *reviewHandler) DeleteReview(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	reviewId, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		errorResponse(w, errNumber)
		return
	}

	userId, ok := r.Context().Value("userId").(int)
	if !ok {
		errorResponse(w, errUserId)
		return
	}

	err = h.service.DeleteReview(r.Context(), reviewId, userId)
	if err != nil {
		errorResponse(w, err)
		return
	}
}

func (h *reviewHandler) ReportReview(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	reviewId, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		errorResponse(w, errNumber)
		return
	}

	var report struct {
		Problem string `json:"problem"`
	}

	err = json.NewDecoder(r.Body).Decode(&report)
	if err != nil {
		errorResponse(w, err)
		return
	}

	err = h.service.ReportReview(r.Context(), reviewId, report.Problem)
	if err != nil {
		errorResponse(w, err)
		return
	}

	w.WriteHeader(http.StatusCreated)
	w.Write([]byte(`{"message": "ok"}`))
}
