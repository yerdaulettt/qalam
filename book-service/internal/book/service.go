package book

import (
	"context"
)

type bookRepository interface {
	GetBooks(ctx context.Context, filters []Filter, cursor, limit int) ([]Book, error)
	GetBook(ctx context.Context, id int) (BookDetails, error)
	GetGenres(ctx context.Context) ([]Genre, error)
	AddRating(ctx context.Context, bookId, userId, rating int) error
	DeleteRating(ctx context.Context, bookId, userId int) error
}

type BookService struct {
	repo bookRepository
}

func NewBookService(r bookRepository) *BookService {
	return &BookService{repo: r}
}

func (s *BookService) GetBooks(ctx context.Context, filters []Filter, cursor, limit int) (BookList, error) {
	columns := map[string]bool{
		"author_name":    true,
		"author_surname": true,
		"rating":         true,
	}

	for _, f := range filters {
		if !columns[f.Column] {
			return BookList{}, ErrFilter
		}
	}

	if limit < 1 || limit > 20 {
		limit = 20
	}

	books, err := s.repo.GetBooks(ctx, filters, cursor, limit+1)
	if err != nil {
		return BookList{}, err
	}

	var b BookList

	if len(books) == limit+1 {
		b.Books = books[:limit]
		b.NextCursor = books[limit].Id
	} else {
		b.Books = books
	}

	return b, nil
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

func (s *BookService) DeleteRating(ctx context.Context, bookId, userId int) error {
	if err := s.repo.DeleteRating(ctx, bookId, userId); err != nil {
		return err
	}

	return nil
}
