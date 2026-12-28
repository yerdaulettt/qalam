package review_test

import (
	"errors"
	"slices"
	"testing"

	"review-service/internal/fake"
	"review-service/internal/review"
)

func TestAddReview(t *testing.T) {
	repo := fake.NewFakeReview()
	service := review.NewReviewService(repo)

	tests := []struct {
		content string
		userId  int
		bookId  int
		err     error
	}{
		{content: "", err: review.ErrEmpty},
		{content: "Test", err: review.ErrEmpty},
		{content: "Test", bookId: 1, err: review.ErrEmpty},
		{content: "Test", userId: 1, err: review.ErrEmpty},
		{content: "", bookId: 1, userId: 1, err: review.ErrEmpty},
		{content: "Test", bookId: 1, userId: 1, err: nil},
	}

	for _, tt := range tests {
		t.Run("", func(t *testing.T) {
			err := service.AddReview(t.Context(), tt.content, tt.userId, tt.bookId)
			if !errors.Is(err, tt.err) {
				t.Fatalf("Error %v, correct %v", err, tt.err)
			}
		})
	}
}

func TestDeleteReview(t *testing.T) {
	repo := fake.NewFakeReview()
	service := review.NewReviewService(repo)

	repo.Reviews = []review.Review{{Id: 1, Content: "Test 1", UserId: 2, BookId: 3}, {Id: 2, Content: "Test 2", UserId: 4, BookId: 3}}

	tests := []struct {
		reviewId, userId int
		err              error
	}{
		{reviewId: 1, userId: 6, err: review.ErrNotFound},
		{reviewId: 5, userId: 1, err: review.ErrNotFound},
		{reviewId: 1, userId: 2},
	}

	for _, tt := range tests {
		t.Run("", func(t *testing.T) {
			err := service.DeleteReview(t.Context(), tt.reviewId, tt.userId)
			if !errors.Is(err, tt.err) {
				t.Fatalf("Error %v, correct %v", err, tt.err)
			}
		})
	}
}

func TestUpdateReview(t *testing.T) {
	repo := fake.NewFakeReview()
	service := review.NewReviewService(repo)

	repo.Reviews = []review.Review{{Id: 7, Content: "Test 7", UserId: 10, BookId: 3}, {Id: 8, Content: "Test 8", UserId: 14, BookId: 3}}

	tests := []struct {
		content string
		id      int
		userId  int
		err     error
	}{
		{err: review.ErrEmpty},
		{content: "..", id: 1, userId: 2, err: review.ErrNotFound},
		{content: "..", id: 7, userId: 2, err: review.ErrNotFound},
		{content: "..", id: 7, userId: 10, err: nil},
	}

	for _, tt := range tests {
		t.Run("", func(t *testing.T) {
			err := service.UpdateReview(t.Context(), tt.content, tt.id, tt.userId)
			if !errors.Is(err, tt.err) {
				t.Fatalf("Error %v, correct %v", err, tt.err)
			}
		})
	}
}

func TestReviewLike(t *testing.T) {
	repo := fake.NewFakeReview()
	service := review.NewReviewService(repo)

	repo.Reviews = []review.Review{{Id: 1}}

	tests := []struct {
		reviewId  int
		likeCount int
		liked     bool
		err       error
	}{
		{reviewId: 1, likeCount: 0, liked: false, err: nil},
		{reviewId: 1, likeCount: 1, liked: true, err: nil},
		{reviewId: 2, err: review.ErrNotFound},
	}

	for _, tt := range tests {
		t.Run("", func(t *testing.T) {
			err := service.ReviewLike(t.Context(), tt.reviewId, 1, tt.liked)
			if !errors.Is(err, tt.err) {
				t.Fatalf("Error %v, correct %v", err, tt.err)
			}

			if tt.err != nil {
				t.Skip()
			}

			likes := repo.Reviews[0].Likes
			if likes != tt.likeCount {
				t.Errorf("Error %v, correct %v", likes, tt.likeCount)
			}
		})
	}
}

func TestReportReview(t *testing.T) {
	repo := fake.NewFakeReview()
	service := review.NewReviewService(repo)

	repo.Reviews = []review.Review{{Id: 1}}

	tests := []struct {
		reviewId int
		problem  string
		err      error
	}{
		{reviewId: 1, problem: "", err: review.ErrEmpty},
		{reviewId: 1, problem: "a", err: nil},
		{reviewId: 2, problem: "a", err: review.ErrNotFound},
	}

	for _, tt := range tests {
		t.Run("", func(t *testing.T) {
			err := service.ReportReview(t.Context(), tt.reviewId, tt.problem)
			if !errors.Is(err, tt.err) {
				t.Fatalf("Error %v, correct %v", err, tt.err)
			}

			if tt.err != nil {
				t.Skip()
			}

			if !slices.Contains(repo.Reports, tt.problem) {
				t.Errorf("Error %v, correct %v", repo.Reports, tt.problem)
			}
		})
	}
}
