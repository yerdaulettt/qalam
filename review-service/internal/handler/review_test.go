package handler

import (
	"context"
	"database/sql"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"review-service/internal/fake"
	"review-service/internal/review"
)

func TestAddReview(t *testing.T) {
	repo := fake.NewFakeReview()
	reviewH := newReviewHandler(review.NewReviewService(repo))

	tests := []struct {
		bookId string
		body   string
		code   int
	}{
		{bookId: "1", body: "", code: http.StatusBadRequest},
		{bookId: "1", body: `{"content": ""}`, code: http.StatusBadRequest},
		{bookId: "a", body: `{"content": "a"}`, code: http.StatusBadRequest},
		{bookId: "1", body: `{"content": "a"}`, code: http.StatusCreated},
	}

	for _, tt := range tests {
		t.Run("", func(t *testing.T) {
			r := httptest.NewRequest("POST", "/", strings.NewReader(tt.body))
			r.SetPathValue("id", tt.bookId)

			rr := httptest.NewRecorder()
			reviewH.AddReview(rr, r.WithContext(context.WithValue(t.Context(), "userId", 1)))

			if rr.Code != tt.code {
				t.Errorf("Error %v, correct %v", rr.Code, tt.code)
			}
		})
	}
}

func TestUpdateReview(t *testing.T) {
	repo := fake.NewFakeReview()
	reviewH := newReviewHandler(review.NewReviewService(repo))

	repo.Reviews[1] = review.Review{Id: 1, UserId: 1}
	repo.Reviews[2] = review.Review{Id: 2, UserId: 3}

	tests := []struct {
		id   string
		body string
		code int
	}{
		{id: "1", body: "", code: http.StatusBadRequest},
		{id: "1", body: `{"content": ""}`, code: http.StatusBadRequest},
		{id: "a", body: `{"content": "a"}`, code: http.StatusBadRequest},
		{id: "1", body: `{"content": "a"}`, code: http.StatusOK},
		{id: "2", body: `{"content": "a"}`, code: http.StatusNotFound},
		{id: "3", body: `{"content": "a"}`, code: http.StatusNotFound},
	}

	for _, tt := range tests {
		t.Run("", func(t *testing.T) {
			r := httptest.NewRequest("PATCH", "/", strings.NewReader(tt.body))
			r.SetPathValue("id", tt.id)

			rr := httptest.NewRecorder()
			reviewH.UpdateReview(rr, r.WithContext(context.WithValue(t.Context(), "userId", 1)))

			if rr.Code != tt.code {
				t.Errorf("Error %v, correct %v", rr.Code, tt.code)
			}
		})
	}
}

func TestDeleteReview(t *testing.T) {
	repo := fake.NewFakeReview()
	reviewH := newReviewHandler(review.NewReviewService(repo))

	repo.Reviews[1] = review.Review{Id: 1, UserId: 1}
	repo.Reviews[2] = review.Review{Id: 2, UserId: 3}

	tests := []struct {
		id   string
		code int
	}{
		{id: "1", code: http.StatusOK},
		{id: "1", code: http.StatusNotFound},
		{id: "2", code: http.StatusNotFound},
		{id: "3", code: http.StatusNotFound},
	}

	for _, tt := range tests {
		t.Run("", func(t *testing.T) {
			r := httptest.NewRequest("DELETE", "/", nil)
			r.SetPathValue("id", tt.id)

			rr := httptest.NewRecorder()
			reviewH.DeleteReview(rr, r.WithContext(context.WithValue(t.Context(), "userId", 1)))

			if rr.Code != tt.code {
				t.Errorf("Error %v, correct %v", rr.Code, tt.code)
			}
		})
	}
}

func TestReportReview(t *testing.T) {
	repo := fake.NewFakeReview()
	reviewH := newReviewHandler(review.NewReviewService(repo))

	repo.Reviews[1] = review.Review{}

	tests := []struct {
		reviewId string
		body     string
		repoErr  error
		code     int
	}{
		{reviewId: "1", body: "", code: http.StatusBadRequest},
		{reviewId: "1", body: `{"problem": ""}`, code: http.StatusBadRequest},
		{reviewId: "1", body: `{"problem": "a"}`, code: http.StatusCreated},
		{reviewId: "a", body: `{"problem": "a"}`, code: http.StatusBadRequest},
		{reviewId: "2", body: `{"problem": "a"}`, code: http.StatusNotFound},
		{reviewId: "2", body: `{"problem": "a"}`, repoErr: sql.ErrConnDone, code: http.StatusInternalServerError},
	}

	for _, tt := range tests {
		t.Run("", func(t *testing.T) {
			repo.Err = tt.repoErr

			r := httptest.NewRequest("POST", "/", strings.NewReader(tt.body))
			r.SetPathValue("id", tt.reviewId)

			rr := httptest.NewRecorder()
			reviewH.ReportReview(rr, r)

			if rr.Code != tt.code {
				t.Errorf("Error %v, correct %v", rr.Code, tt.code)
			}
		})
	}
}
