package fake

import (
	"context"

	"book-service/internal/admin"
	"book-service/internal/book"
)

type adminRepo struct {
	Id      int
	Genres  map[int]book.Genre
	Books   map[int]book.BookDetails
	Authors map[int]book.Author
	Err     error
}

func NewAdminRepo() *adminRepo {
	return &adminRepo{Genres: make(map[int]book.Genre), Books: make(map[int]book.BookDetails), Authors: make(map[int]book.Author)}
}

func (r *adminRepo) AddGenre(ctx context.Context, name string) error {
	if r.Err != nil {
		return r.Err
	}

	r.Id++
	r.Genres[r.Id] = book.Genre{Id: r.Id, Name: name}

	return nil
}

func (r *adminRepo) UpdateGenre(ctx context.Context, id int, name string) error {
	if r.Err != nil {
		return r.Err
	}

	g, ok := r.Genres[id]
	if !ok {
		return book.ErrNotFound
	}

	g.Name = name
	r.Genres[id] = g

	return nil
}

func (r *adminRepo) DeleteGenre(ctx context.Context, id int) error {
	if r.Err != nil {
		return r.Err
	}

	_, ok := r.Genres[id]
	if !ok {
		return book.ErrNotFound
	}

	delete(r.Genres, id)

	return nil
}

func (r *adminRepo) AddBook(ctx context.Context, b admin.NewBook, eventType string, event admin.BookEvent) error {
	if r.Err != nil {
		return r.Err
	}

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

func (r *adminRepo) UpdateBook(ctx context.Context, b admin.BookUpdate, eventType string, event admin.BookEvent) error {
	if r.Err != nil {
		return r.Err
	}

	bb, ok := r.Books[b.Id]
	if !ok {
		return book.ErrNotFound
	}

	if b.Name != "" {
		bb.Name = b.Name
	}

	if b.Description != "" {
		bb.Description = b.Description
	}

	if b.AuthorId != 0 {
		bb.AuthorId = b.AuthorId
	}

	r.Books[b.Id] = bb

	return nil
}

func (r *adminRepo) DeleteBook(ctx context.Context, id int, eventType string, event admin.BookDeleted) error {
	if r.Err != nil {
		return r.Err
	}

	_, ok := r.Books[id]
	if !ok {
		return book.ErrNotFound
	}

	delete(r.Books, id)

	return nil
}

func (r *adminRepo) AddAuthor(ctx context.Context, name, surname, about string) error {
	if r.Err != nil {
		return r.Err
	}

	r.Id++
	r.Authors[r.Id] = book.Author{Id: r.Id, Name: name, Surname: surname, About: about}

	return nil
}

func (r *adminRepo) UpdateAuthor(ctx context.Context, id int, name, surname, about string) error {
	if r.Err != nil {
		return r.Err
	}

	a, ok := r.Authors[id]
	if !ok {
		return book.ErrNotFound
	}

	if name != "" {
		a.Name = name
	}

	if surname != "" {
		a.Surname = surname
	}

	if about != "" {
		a.About = about
	}

	r.Authors[id] = a

	return nil
}

func (r *adminRepo) DeleteAuthor(ctx context.Context, id int, eventType string, event admin.AuthorDeleted) error {
	if r.Err != nil {
		return r.Err
	}

	_, ok := r.Authors[id]
	if !ok {
		return book.ErrNotFound
	}

	delete(r.Authors, id)

	return nil
}
