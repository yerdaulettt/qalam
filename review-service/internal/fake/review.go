package fake

import (
	"context"

	"review-service/internal/review"
)

type fakeReview struct {
	Reviews []review.Review
	Reports []string
	Err     error
}

func NewFakeReview() *fakeReview {
	return &fakeReview{}
}

func (f *fakeReview) GetReviews(ctx context.Context, bookId, cursor, limit int) ([]review.Review, error) {
	return nil, nil
}

func (f *fakeReview) GetMyReviews(ctx context.Context, userId int) ([]review.UserReview, error) {
	return nil, nil
}

func (f *fakeReview) GetUserReviews(ctx context.Context, username string, cursor, limit int) ([]review.UserReview, error) {
	return nil, nil
}

func (f *fakeReview) AddReview(ctx context.Context, content string, userId, bookId int) error {
	f.Reviews = append(f.Reviews, review.Review{Id: len(f.Reviews) + 1, Content: content, UserId: userId, BookId: bookId})

	return nil
}

func (f *fakeReview) ReviewLike(ctx context.Context, reviewId, userId int, liked bool) error {
	for i, r := range f.Reviews {
		if r.Id == reviewId {
			if liked {
				f.Reviews[i].Likes++
			}
			return nil
		}
	}

	return review.ErrNotFound
}

func (f *fakeReview) UpdateReview(ctx context.Context, content string, id, userId int) error {
	for i, r := range f.Reviews {
		if r.Id == id && r.UserId == userId {
			f.Reviews[i].Content = content
			return nil
		}
	}

	return review.ErrNotFound
}

func (f *fakeReview) DeleteReview(ctx context.Context, id, userId int) error {
	for i, r := range f.Reviews {
		if r.Id == id && r.UserId == userId {
			f.Reviews[i] = review.Review{}
			return nil
		}
	}

	return review.ErrNotFound
}

func (f *fakeReview) DeleteBookId(ctx context.Context, bookId int) error {
	return nil
}

func (f *fakeReview) UpdateBook(ctx context.Context, bookId int, name string) error {
	return nil
}

func (f *fakeReview) AddBook(ctx context.Context, bookId int, name string) error {
	return nil
}

func (f *fakeReview) ReportReview(ctx context.Context, reviewId int, problem string) error {
	if f.Err != nil {
		return f.Err
	}

	for _, r := range f.Reviews {
		if r.Id == reviewId {
			f.Reports = append(f.Reports, problem)
			return nil
		}
	}

	return review.ErrNotFound
}
