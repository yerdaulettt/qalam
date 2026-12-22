package book_test

import (
	"errors"
	"testing"

	"book-service/internal/book"
	"book-service/internal/fake"
)

func TestGetBooks(t *testing.T) {
	repo := fake.NewBookRepo()
	service := book.NewBookService(repo)

	var books []book.Book
	for i := range 30 {
		books = append(books, book.Book{Id: i + 1})
	}

	tests := []struct {
		cursor       int
		limit        int
		nextCursor   int
		correctLimit int
		books        []book.Book
	}{
		{limit: 0, correctLimit: 5, nextCursor: 6, books: books},
		{limit: 4, correctLimit: 5, nextCursor: 6, books: books},
		{cursor: 6, limit: 0, correctLimit: 5, nextCursor: 11, books: books},
		{cursor: 27, limit: 10, correctLimit: 4, nextCursor: 0, books: books},
		{limit: 100, correctLimit: 20, nextCursor: 21, books: books},
	}

	for _, tt := range tests {
		t.Run("", func(t *testing.T) {
			repo.Books = tt.books

			b, err := service.GetBooks(t.Context(), book.BookFilter{}, tt.cursor, tt.limit)
			if err != nil {
				t.Fatal(err)
			}

			if len(b.Books) != tt.correctLimit {
				t.Errorf("Error %v, correct %v", len(b.Books), tt.correctLimit)
			}

			if b.NextCursor != tt.nextCursor {
				t.Errorf("Error %v, correct %v", b.NextCursor, tt.nextCursor)
			}
		})
	}
}

func TestGetBook(t *testing.T) {
	repo := fake.NewBookRepo()
	service := book.NewBookService(repo)

	repo.Books = []book.Book{{Id: 1}}

	tests := []struct {
		id  int
		err error
	}{
		{id: 10, err: book.ErrNotFound},
		{id: 1, err: nil},
	}

	for _, tt := range tests {
		t.Run("", func(t *testing.T) {
			b, err := service.GetBook(t.Context(), tt.id)
			if !errors.Is(err, tt.err) {
				t.Fatalf("Error %v, correct %v", err, tt.err)
			}

			if err == nil && b.Id != tt.id {
				t.Errorf("Error %v, correct %v", b.Id, tt.id)
			}
		})
	}
}

func TestGetGenres(t *testing.T) {
	repo := fake.NewBookRepo()
	service := book.NewBookService(repo)

	tests := []struct {
		genres []book.Genre
	}{
		{genres: []book.Genre{{Id: 1, Name: "G1"}, {Id: 2, Name: "G2"}}},
		{genres: []book.Genre{}},
	}

	for _, tt := range tests {
		t.Run("", func(t *testing.T) {
			repo.Genres = tt.genres

			g, err := service.GetGenres(t.Context())
			if err != nil {
				t.Error(err)
			}

			if len(g) != len(tt.genres) {
				t.Errorf("Error %v, correct %v", g, tt.genres)
			}
		})
	}

}

func TestAddRating(t *testing.T) {
	repo := fake.NewBookRepo()
	service := book.NewBookService(repo)

	tests := []struct {
		book    book.Book
		id      int
		userId  int
		rating  int
		correct int
		err     error
	}{
		{id: 1, userId: 2, rating: 20, err: book.ErrRating},
		{id: 1, userId: 2, rating: 0, err: book.ErrRating},
		{id: 1, userId: 2, rating: 10, err: book.ErrNotFound},
		{book: book.Book{Id: 2, Rating: 10, RatingCount: 3}, id: 2, userId: 2, rating: 6, correct: 9, err: nil},
		{book: book.Book{Id: 2, Rating: 6, RatingCount: 5}, id: 2, userId: 2, rating: 8, correct: 6, err: nil},
	}

	for _, tt := range tests {
		t.Run("", func(t *testing.T) {
			repo.Books = []book.Book{tt.book}

			err := service.AddRating(t.Context(), tt.id, tt.userId, tt.rating)
			if !errors.Is(err, tt.err) {
				t.Errorf("Error %v, correct %v", err, tt.err)
			}

			if err != nil {
				t.Skip()
			}
		})
	}
}

func TestDeleteRating(t *testing.T) {
	repo := fake.NewBookRepo()
	service := book.NewBookService(repo)

	repo.Books = []book.Book{{Id: 1, RatingCount: 6}}

	tests := []struct {
		bookId int
		userId int
		rating int
		err    error
	}{
		{bookId: 1, userId: 1, rating: 5, err: nil},
		{bookId: 2, userId: 1, err: book.ErrNotFound},
	}

	for _, tt := range tests {
		t.Run("", func(t *testing.T) {
			err := service.DeleteRating(t.Context(), tt.bookId, tt.userId)
			if !errors.Is(err, tt.err) {
				t.Errorf("Error %v, correct %v", err, tt.err)
			}
		})
	}
}
