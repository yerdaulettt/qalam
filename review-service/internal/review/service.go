package review

import (
	"context"
)

type reviewRepository interface {
	GetReviews(ctx context.Context, bookId, cursor, limit int) ([]Review, error)
	GetMyReviews(ctx context.Context, userId int) ([]UserReview, error)
	GetUserReviews(ctx context.Context, username string, cursor, limit int) ([]UserReview, error)
	AddReview(ctx context.Context, content string, userId, bookId int) error
	ReviewLike(ctx context.Context, reviewId, userId int, liked bool) error
	UpdateReview(ctx context.Context, content string, id, userId int) error
	DeleteReview(ctx context.Context, reviewId, userId int) error
	DeleteBookId(ctx context.Context, bookId int) error
	UpdateBook(ctx context.Context, bookId int, name string) error
	AddBook(ctx context.Context, bookId int, name string) error
	ReportReview(ctx context.Context, reviewId int, problem string) error
}

type ReviewService struct {
	repo reviewRepository
}

func NewReviewService(r reviewRepository) *ReviewService {
	return &ReviewService{repo: r}
}

func (s *ReviewService) GetReviews(ctx context.Context, bookId int, cursor, limit int) (ReviewList, error) {
	if limit < 5 {
		limit = 5
	} else if limit > 20 {
		limit = 20
	}

	reviews, err := s.repo.GetReviews(ctx, bookId, cursor, limit+1)
	if err != nil {
		return ReviewList{}, err
	}

	var r ReviewList
	if len(reviews) == limit+1 {
		r.Reviews = reviews[:limit]
		r.NextCursor = reviews[limit].Id
	} else {
		r.Reviews = reviews
	}

	return r, nil
}

func (s *ReviewService) GetMyReviews(ctx context.Context, userId int) ([]UserReview, error) {
	r, err := s.repo.GetMyReviews(ctx, userId)
	if err != nil {
		return nil, err
	}

	return r, nil
}

func (s *ReviewService) GetUserReviews(ctx context.Context, username string, cursor, limit int) (UserReviews, error) {
	if limit < 5 {
		limit = 5
	} else if limit > 20 {
		limit = 20
	}

	reviews, err := s.repo.GetUserReviews(ctx, username, cursor, limit+1)
	if err != nil {
		return UserReviews{}, err
	}

	var r UserReviews
	if len(reviews) == limit+1 {
		r.Reviews = reviews[:limit]
		r.NextCursor = reviews[limit].Id
	} else {
		r.Reviews = reviews
	}

	return r, nil
}

func (s *ReviewService) AddReview(ctx context.Context, content string, userId, bookId int) error {
	if content == "" || userId == 0 || bookId == 0 {
		return ErrEmpty
	}

	if err := s.repo.AddReview(ctx, content, userId, bookId); err != nil {
		return err
	}

	return nil
}

func (s *ReviewService) ReviewLike(ctx context.Context, reviewId, userId int, liked bool) error {
	err := s.repo.ReviewLike(ctx, reviewId, userId, liked)
	if err != nil {
		return err
	}

	return nil
}

func (s *ReviewService) UpdateReview(ctx context.Context, content string, id, userId int) error {
	if content == "" {
		return ErrEmpty
	}

	err := s.repo.UpdateReview(ctx, content, id, userId)
	if err != nil {
		return err
	}

	return nil
}

func (s *ReviewService) DeleteReview(ctx context.Context, reviewId, userId int) error {
	err := s.repo.DeleteReview(ctx, reviewId, userId)
	if err != nil {
		return err
	}

	return nil
}

func (s *ReviewService) DeleteBookId(ctx context.Context, bookId int) error {
	if err := s.repo.DeleteBookId(ctx, bookId); err != nil {
		return err
	}

	return nil
}

func (s *ReviewService) UpdateBook(ctx context.Context, bookId int, name string) error {
	if err := s.repo.UpdateBook(ctx, bookId, name); err != nil {
		return err
	}

	return nil
}

func (s *ReviewService) AddBook(ctx context.Context, bookId int, name string) error {
	if err := s.repo.AddBook(ctx, bookId, name); err != nil {
		return err
	}

	return nil
}

func (s *ReviewService) ReportReview(ctx context.Context, reviewId int, problem string) error {
	if problem == "" {
		return ErrEmpty
	}

	if err := s.repo.ReportReview(ctx, reviewId, problem); err != nil {
		return err
	}

	return nil
}
