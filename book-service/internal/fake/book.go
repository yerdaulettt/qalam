package fake

import (
	"context"

	"book-service/internal/book"
)

type bookRepo struct {
	Books  map[int]book.Book
	Genres []book.Genre
	Err    error
}

func NewBookRepo() *bookRepo {
	return &bookRepo{Books: make(map[int]book.Book)}
}

func (r *bookRepo) GetBooks(ctx context.Context, filters []book.Filter, cursor, limit int) ([]book.Book, error) {
	return nil, nil
}

func (r *bookRepo) GetBook(ctx context.Context, id int) (book.BookDetails, error) {
	if r.Err != nil {
		return book.BookDetails{}, r.Err
	}

	b, ok := r.Books[id]
	if !ok {
		return book.BookDetails{}, book.ErrNotFound
	}

	return book.BookDetails{Book: b, Description: ".."}, nil
}

func (r *bookRepo) GetGenres(ctx context.Context) ([]book.Genre, error) {
	return r.Genres, nil
}

func (r *bookRepo) AddRating(ctx context.Context, bookId, userId, rating int) error {
	b, ok := r.Books[bookId]
	if !ok {
		return book.ErrNotFound
	}

	b.Rating = (b.Rating*b.RatingCount + rating) / (b.RatingCount + 1)
	b.RatingCount++

	r.Books[bookId] = b

	return nil
}

func (r *bookRepo) DeleteRating(ctx context.Context, bookId, userId int) error {
	return nil
}
