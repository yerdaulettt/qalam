package fake

import (
	"context"

	"book-service/internal/book"
)

type bookRepo struct {
	Books  []book.Book
	Genres []book.Genre
	Err    error
}

func NewBookRepo() *bookRepo {
	return &bookRepo{}
}

func (r *bookRepo) GetBooks(ctx context.Context, filter book.BookFilter, cursor, limit int) ([]book.Book, error) {
	var books []book.Book

	for _, b := range r.Books {
		if b.Id >= cursor {
			books = append(books, b)
		}

		if len(books) == limit {
			break
		}
	}

	return books, nil
}

func (r *bookRepo) GetBook(ctx context.Context, id int) (book.BookDetails, error) {
	if r.Err != nil {
		return book.BookDetails{}, r.Err
	}

	for _, b := range r.Books {
		if b.Id == id {
			return book.BookDetails{Book: b, Description: ".."}, nil
		}
	}

	return book.BookDetails{}, book.ErrNotFound
}

func (r *bookRepo) GetGenres(ctx context.Context) ([]book.Genre, error) {
	if r.Err != nil {
		return nil, r.Err
	}

	return r.Genres, nil
}

func (r *bookRepo) AddRating(ctx context.Context, bookId, userId, rating int) error {
	for _, b := range r.Books {
		if b.Id == bookId {
			b.Rating = (b.Rating*b.RatingCount + rating) / (b.RatingCount + 1)
			b.RatingCount++

			return nil
		}
	}

	return book.ErrNotFound
}

func (r *bookRepo) DeleteRating(ctx context.Context, bookId, userId int) error {
	for _, b := range r.Books {
		if b.Id == bookId {
			b.Rating--

			return nil
		}
	}

	return book.ErrNotFound
}
