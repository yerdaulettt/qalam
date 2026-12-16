package postgres

import (
	"context"
	"fmt"
	"strings"

	"book-service/internal/admin"
	"book-service/internal/book"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type adminRepo struct {
	db *pgxpool.Pool
}

func NewAdminRepo(db *pgxpool.Pool) *adminRepo {
	return &adminRepo{db: db}
}

func (r *adminRepo) AddGenre(ctx context.Context, name string) error {
	_, err := r.db.Exec(ctx, "insert into genres (name) values ($1)", name)
	if err != nil {
		return err
	}

	return nil
}

func (r *adminRepo) UpdateGenre(ctx context.Context, genreId int, name string) error {
	query := "update genres set name = $1 where id = $2"

	res, err := r.db.Exec(ctx, query, name, genreId)
	if err != nil {
		return err
	}

	if res.RowsAffected() == 0 {
		return book.ErrNotFound
	}

	return nil
}

func (r *adminRepo) DeleteGenre(ctx context.Context, genreId int) error {
	query := "delete from genres where id = $1"

	res, err := r.db.Exec(ctx, query, genreId)
	if err != nil {
		return err
	}

	if res.RowsAffected() == 0 {
		return book.ErrNotFound
	}

	return nil
}

func (r *adminRepo) AddBook(ctx context.Context, b admin.NewBook, eventType string, event admin.BookEvent) error {
	t, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer t.Rollback(ctx)

	query := "insert into books (name, description, author_id) values ($1, $2, $3) returning id"
	var bookId int

	err = t.QueryRow(ctx, query, b.Name, b.Description, b.AuthorId).Scan(&bookId)
	if err != nil {
		if err, ok := err.(*pgconn.PgError); ok && err.Code == "23503" {
			return fmt.Errorf("Author %d %w", b.AuthorId, book.ErrNotFound)
		}

		return err
	}

	if len(b.Genres) > 0 {
		var sb strings.Builder
		sb.WriteString("insert into book_genres (book_id, genre_id) values ($1, $2)")

		params := []any{bookId, b.Genres[0]}

		for i, id := range b.Genres[1:] {
			params = append(params, id)
			fmt.Fprintf(&sb, ", ($1, $%d)", i+3)
		}

		_, err = t.Exec(ctx, sb.String(), params...)
		if err != nil {
			if err, ok := err.(*pgconn.PgError); ok && err.Code == "23503" {
				return fmt.Errorf("Genre %w", book.ErrNotFound)
			}

			return err
		}
	}

	event.BookId = bookId
	_, err = t.Exec(ctx, "insert into outbox (event_type, event) values ($1, $2)", eventType, event)
	if err != nil {
		return err
	}

	err = t.Commit(ctx)
	if err != nil {
		return err
	}

	return nil
}

func (r *adminRepo) UpdateBook(ctx context.Context, b admin.BookUpdate, eventType string, event admin.BookEvent) error {
	columns := []string{}
	params := []any{}

	if b.Name != "" {
		columns = append(columns, "name")
		params = append(params, b.Name)
	}

	if b.Description != "" {
		columns = append(columns, "description")
		params = append(params, b.Description)
	}

	if b.AuthorId != 0 {
		columns = append(columns, "author_id")
		params = append(params, b.AuthorId)
	}

	params = append(params, b.Id)
	query := updateHelper("books", columns)

	t, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer t.Rollback(ctx)

	res, err := t.Exec(ctx, query, params...)
	if err != nil {
		return err
	}

	if res.RowsAffected() == 0 {
		return book.ErrNotFound
	}

	_, err = t.Exec(ctx, "insert into outbox (event_type, event) values ($1, $2)", eventType, event)
	if err != nil {
		return err
	}

	err = t.Commit(ctx)
	if err != nil {
		return err
	}

	return nil
}

func (r *adminRepo) DeleteBook(ctx context.Context, id int, eventType string, event admin.BookDeleted) error {
	t, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer t.Rollback(ctx)

	res, err := t.Exec(ctx, "delete from books where id = $1", id)
	if err != nil {
		return err
	}

	if res.RowsAffected() == 0 {
		return book.ErrNotFound
	}

	_, err = t.Exec(ctx, "insert into outbox (event_type, event) values ($1, $2)", eventType, event)
	if err != nil {
		return err
	}

	err = t.Commit(ctx)
	if err != nil {
		return err
	}

	return nil
}

func (r *adminRepo) AddAuthor(ctx context.Context, newAuthor admin.NewAuthor) error {
	_, err := r.db.Exec(ctx, "insert into authors (name, surname, about) values ($1, $2, $3)", newAuthor.Name, newAuthor.Surname, newAuthor.About)
	if err != nil {
		return err
	}

	return nil
}

func (r *adminRepo) UpdateAuthor(ctx context.Context, authorId int, newAuthor admin.NewAuthor) error {
	columns := []string{}
	params := []any{}

	if newAuthor.Name != "" {
		columns = append(columns, "name")
		params = append(params, newAuthor.Name)
	}

	if newAuthor.Surname != "" {
		columns = append(columns, "surname")
		params = append(params, newAuthor.Surname)
	}

	if newAuthor.About != "" {
		columns = append(columns, "about")
		params = append(params, newAuthor.About)
	}

	params = append(params, authorId)
	query := updateHelper("authors", columns)

	res, err := r.db.Exec(ctx, query, params...)
	if err != nil {
		return err
	}

	if res.RowsAffected() == 0 {
		return book.ErrNotFound
	}

	return nil
}

func (r *adminRepo) DeleteAuthor(ctx context.Context, id int, eventType string, event admin.AuthorDeleted) error {
	t, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer t.Rollback(ctx)

	res, err := t.Exec(ctx, "delete from authors where id = $1", id)
	if err != nil {
		return err
	}

	if res.RowsAffected() == 0 {
		return book.ErrNotFound
	}

	_, err = t.Exec(ctx, "insert into outbox (event_type, event) values ($1, $2)", eventType, event)
	if err != nil {
		return err
	}

	err = t.Commit(ctx)
	if err != nil {
		return err
	}

	return nil
}
