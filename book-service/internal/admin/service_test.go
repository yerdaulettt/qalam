package admin_test

import (
	"errors"
	"testing"

	"book-service/internal/admin"
	"book-service/internal/book"
	"book-service/internal/fake"
)

func TestAddGenre(t *testing.T) {
	repo := fake.NewAdminRepo()
	service := admin.NewAdminService(repo)

	tests := []struct {
		name string
		err  error
	}{
		{name: "", err: admin.ErrEmpty},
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
	service := admin.NewAdminService(repo)

	repo.Genres[4] = book.Genre{Id: 4, Name: "Test"}

	tests := []struct {
		id   int
		name string
		err  error
	}{
		{id: 1, err: admin.ErrEmpty},
		{id: 1, name: "Test", err: book.ErrNotFound},
		{id: 4, name: "", err: admin.ErrEmpty},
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
	service := admin.NewAdminService(repo)

	repo.Genres[2] = book.Genre{Id: 2, Name: "Test"}

	tests := []struct {
		id  int
		err error
	}{
		{id: 1, err: book.ErrNotFound},
		{id: 2, err: nil},
		{id: 2, err: book.ErrNotFound},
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

func TestAddBook(t *testing.T) {
	repo := fake.NewAdminRepo()
	service := admin.NewAdminService(repo)

	repo.Genres[1] = book.Genre{Id: 1, Name: "G1"}
	repo.Genres[2] = book.Genre{Id: 2, Name: "G2"}
	repo.Genres[3] = book.Genre{Id: 3, Name: "G3"}

	repo.Authors[1] = book.Author{Id: 1}

	tests := []struct {
		newBook admin.NewBook
		err     error
	}{
		{newBook: admin.NewBook{}, err: admin.ErrEmpty},
		{newBook: admin.NewBook{Name: "Test"}, err: admin.ErrEmpty},
		{newBook: admin.NewBook{Description: "Test"}, err: admin.ErrEmpty},
		{newBook: admin.NewBook{AuthorId: 1}, err: admin.ErrEmpty},
		{newBook: admin.NewBook{Genres: []int{1, 2}}, err: admin.ErrEmpty},
		{newBook: admin.NewBook{Name: "Test", Description: "..", AuthorId: 1}, err: admin.ErrEmpty},
		{newBook: admin.NewBook{Name: "Test", Description: "..", AuthorId: 10, Genres: []int{1, 2}}, err: book.ErrNotFound},
		{newBook: admin.NewBook{Name: "Test", Description: "..", AuthorId: 1, Genres: []int{4, 6}}, err: book.ErrNotFound},
		{newBook: admin.NewBook{Name: "Test", Description: "..", AuthorId: 1, Genres: []int{2, 4}}, err: book.ErrNotFound},
		{newBook: admin.NewBook{Name: "Test", Description: "..", AuthorId: 1, Genres: []int{1, 2}}, err: nil},
	}

	for _, tt := range tests {
		t.Run("", func(t *testing.T) {
			err := service.AddBook(t.Context(), tt.newBook)
			if !errors.Is(err, tt.err) {
				t.Errorf("Error %v, correct %v", err, tt.err)
			}

			if tt.err != nil {
				t.Skip()
			}

			b := repo.Books[repo.Id]
			if b.Name != tt.newBook.Name || b.AuthorId != tt.newBook.AuthorId || len(b.Genres) != len(tt.newBook.Genres) {
				t.Errorf("Error %v, correct %v", b, tt.newBook)
			}
		})
	}
}

func TestDeleteBook(t *testing.T) {
	repo := fake.NewAdminRepo()
	service := admin.NewAdminService(repo)

	repo.Books[1] = book.BookDetails{}

	tests := []struct {
		id  int
		err error
	}{
		{id: 3, err: book.ErrNotFound},
		{id: 1, err: nil},
		{id: 1, err: book.ErrNotFound},
	}

	for _, tt := range tests {
		t.Run("", func(t *testing.T) {
			err := service.DeleteBook(t.Context(), tt.id)
			if !errors.Is(err, tt.err) {
				t.Errorf("Error %v, correct %v", err, tt.err)
			}

			if tt.err != nil {
				t.Skip()
			}

			_, ok := repo.Books[tt.id]
			if ok {
				t.Errorf("Book delete error")
			}
		})
	}
}

func TestAddAuthor(t *testing.T) {
	repo := fake.NewAdminRepo()
	service := admin.NewAdminService(repo)

	tests := []struct {
		author admin.NewAuthor
		err    error
	}{
		{author: admin.NewAuthor{}, err: admin.ErrEmpty},
		{author: admin.NewAuthor{Name: "Test"}, err: admin.ErrEmpty},
		{author: admin.NewAuthor{Surname: "Test"}, err: admin.ErrEmpty},
		{author: admin.NewAuthor{About: "Test"}, err: admin.ErrEmpty},
		{author: admin.NewAuthor{Name: "Test", Surname: "Test"}, err: admin.ErrEmpty},
		{author: admin.NewAuthor{Name: "Test", Surname: "Test", About: "Test"}, err: nil},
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
