package book_test

import (
	"errors"
	"testing"

	"book-service/internal/book"
	"book-service/internal/fake"
)

func TestGetBook(t *testing.T) {
	repo := fake.NewBookRepo()
	service := book.NewBookService(repo)

	repo.Books[1] = book.Book{Id: 1}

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

			g, _ := service.GetGenres(t.Context())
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
			repo.Books[tt.book.Id] = tt.book

			err := service.AddRating(t.Context(), tt.id, tt.userId, tt.rating)
			if !errors.Is(err, tt.err) {
				t.Errorf("Error %v, correct %v", err, tt.err)
			}

			if err != nil {
				t.Skip()
			}

			b := repo.Books[tt.id]

			count := tt.book.RatingCount + 1
			if b.RatingCount != count {
				t.Errorf("Error %v, correct %v", b.RatingCount, count)
			}

			if b.Rating != tt.correct {
				t.Errorf("Error %v, correct %v", b.Rating, tt.correct)
			}
		})
	}
}
