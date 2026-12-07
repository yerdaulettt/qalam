package book

import (
	"context"
)

type BookRepository interface {
	GetBooks(ctx context.Context, filters []Filter) ([]Book, error)
	GetBook(ctx context.Context, id int) (BookDetails, error)
	GetGenres(ctx context.Context) ([]Genre, error)
	AddRating(ctx context.Context, bookId, userId, rating int) error
}

type BookService struct {
	repo BookRepository
}

func NewBookService(r BookRepository) *BookService {
	return &BookService{repo: r}
}

func (s *BookService) GetBooks(ctx context.Context, filters []Filter) ([]Book, error) {
	columns := map[string]bool{
		"author_name":    true,
		"author_surname": true,
		"rating":         true,
	}

	for _, f := range filters {
		if !columns[f.Column] {
			return nil, ErrFilter
		}
	}

	books, err := s.repo.GetBooks(ctx, filters)
	if err != nil {
		return nil, err
	}

	return books, nil
}

func (s *BookService) GetBook(ctx context.Context, id int) (BookDetails, error) {
	b, err := s.repo.GetBook(ctx, id)
	if err != nil {
		return BookDetails{}, err
	}

	return b, nil
}

func (s *BookService) GetGenres(ctx context.Context) ([]Genre, error) {
	g, err := s.repo.GetGenres(ctx)
	if err != nil {
		return nil, err
	}

	return g, nil
}

func (s *BookService) AddRating(ctx context.Context, bookId, userId, rating int) error {
	if rating < 1 || rating > 10 {
		return ErrRating
	}

	err := s.repo.AddRating(ctx, bookId, userId, rating)
	if err != nil {
		return err
	}

	return nil
}
