package fake

import (
	"context"

	"book-service/internal/book"
)

type adminRepo struct {
	Id      int
	Genres  map[int]book.Genre
	Books   map[int]book.BookDetails
	Authors map[int]book.Author
}

func NewAdminRepo() *adminRepo {
	return &adminRepo{Genres: make(map[int]book.Genre), Books: make(map[int]book.BookDetails), Authors: make(map[int]book.Author)}
}

func (r *adminRepo) AddGenre(ctx context.Context, name string) error {
	r.Id++
	r.Genres[r.Id] = book.Genre{Id: r.Id, Name: name}

	return nil
}

func (r *adminRepo) UpdateGenre(ctx context.Context, genreId int, name string) error {
	g, ok := r.Genres[genreId]
	if !ok {
		return book.ErrNotFound
	}

	g.Name = name
	r.Genres[genreId] = g

	return nil
}

func (r *adminRepo) DeleteGenre(ctx context.Context, genreId int) error {
	_, ok := r.Genres[genreId]
	if !ok {
		return book.ErrNotFound
	}

	delete(r.Genres, genreId)

	return nil
}

func (r *adminRepo) AddBook(ctx context.Context, event string, b book.NewBook) error {
	_, ok := r.Authors[b.AuthorId]
	if !ok {
		return book.ErrNotFound
	}

	var genres []book.Genre
	for _, i := range b.Genres {
		g, ok := r.Genres[i]
		if !ok {
			return book.ErrNotFound
		}

		genres = append(genres, g)
	}

	r.Id++
	r.Books[r.Id] = book.BookDetails{Book: book.Book{Name: b.Name, AuthorId: b.AuthorId, Genres: genres}, Description: b.Description}

	return nil
}

func (r *adminRepo) UpdateBook(ctx context.Context, event string, newBook book.BookUpdate) error {
	return nil
}

func (r *adminRepo) DeleteBook(ctx context.Context, event string, bookId int) error {
	_, ok := r.Books[bookId]
	if !ok {
		return book.ErrNotFound
	}

	delete(r.Books, bookId)

	return nil
}

func (r *adminRepo) AddAuthor(ctx context.Context, newAuthor book.NewAuthor) error {
	r.Id++
	r.Authors[r.Id] = book.Author{Id: r.Id, Name: newAuthor.Name, Surname: newAuthor.Surname, About: newAuthor.About}

	return nil
}

func (r *adminRepo) UpdateAuthor(ctx context.Context, authorId int, newAuthor book.NewAuthor) error {
	return nil
}
