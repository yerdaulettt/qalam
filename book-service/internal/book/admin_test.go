package book_test

import (
	"errors"
	"testing"

	"book-service/internal/book"
	"book-service/internal/fake"
)

func TestAddGenre(t *testing.T) {
	repo := fake.NewAdminRepo()
	service := book.NewAdminService(repo)

	tests := []struct {
		name string
		err  error
	}{
		{name: "", err: book.ErrEmpty},
		{name: "Test 1", err: nil},
	}

	for _, tt := range tests {
		t.Run("", func(t *testing.T) {
			err := service.AddGenre(t.Context(), tt.name)
			if !errors.Is(err, tt.err) {
				t.Errorf("Error %v, correct %v", err, tt.err)
			}

			if tt.err != nil {
				t.Skip()
			}

			g := repo.Genres[repo.Id]
			if g.Name != tt.name {
				t.Errorf("Error %v, correct %v", g.Name, tt.name)
			}
		})
	}
}

func TestUpdateGenre(t *testing.T) {
	repo := fake.NewAdminRepo()
	service := book.NewAdminService(repo)

	repo.Genres[4] = book.Genre{Id: 4, Name: "Test"}

	tests := []struct {
		id   int
		name string
		err  error
	}{
		{id: 1, err: book.ErrEmpty},
		{id: 1, name: "Test", err: book.ErrNotFound},
		{id: 4, name: "", err: book.ErrEmpty},
		{id: 4, name: "Test 4", err: nil},
	}

	for _, tt := range tests {
		t.Run("", func(t *testing.T) {
			err := service.UpdateGenre(t.Context(), tt.id, tt.name)
			if !errors.Is(err, tt.err) {
				t.Errorf("Error %v, correct %v", err, tt.err)
			}

			if tt.err != nil {
				t.Skip()
			}

			g := repo.Genres[tt.id]
			if g.Name != tt.name {
				t.Errorf("Error %v, correct %v", g.Name, tt.name)
			}
		})
	}
}

func TestDeleteGenre(t *testing.T) {
	repo := fake.NewAdminRepo()
	service := book.NewAdminService(repo)

	repo.Genres[2] = book.Genre{Id: 2, Name: "Test"}

	tests := []struct {
		id  int
		err error
	}{
		{id: 1, err: book.ErrNotFound},
		{id: 2, err: nil},
	}

	for _, tt := range tests {
		t.Run("", func(t *testing.T) {
			err := service.DeleteGenre(t.Context(), tt.id)
			if !errors.Is(err, tt.err) {
				t.Errorf("Error %v, correct %v", err, tt.err)
			}

			if tt.err != nil {
				t.Skip()
			}

			_, ok := repo.Genres[tt.id]
			if ok {
				t.Errorf("Genre delete error")
			}
		})
	}
}

func TestAddAuthor(t *testing.T) {
	repo := fake.NewAdminRepo()
	service := book.NewAdminService(repo)

	tests := []struct {
		author book.NewAuthor
		err    error
	}{
		{author: book.NewAuthor{}, err: book.ErrEmpty},
		{author: book.NewAuthor{Name: "Test"}, err: book.ErrEmpty},
		{author: book.NewAuthor{Surname: "Test"}, err: book.ErrEmpty},
		{author: book.NewAuthor{About: "Test"}, err: book.ErrEmpty},
		{author: book.NewAuthor{Name: "Test", Surname: "Test"}, err: book.ErrEmpty},
		{author: book.NewAuthor{Name: "Test", Surname: "Test", About: "Test"}, err: nil},
	}

	for _, tt := range tests {
		t.Run("", func(t *testing.T) {
			err := service.AddAuthor(t.Context(), tt.author)
			if !errors.Is(err, tt.err) {
				t.Errorf("Error %v, correct %v", err, tt.err)
			}

			if tt.err != nil {
				t.Skip()
			}

			a := repo.Authors[repo.Id]
			if a.Name != tt.author.Name || a.Surname != tt.author.Surname || a.About != tt.author.About {
				t.Errorf("Error %v, correct %v", a, tt.author)
			}
		})
	}
}
