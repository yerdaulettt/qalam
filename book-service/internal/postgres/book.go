package postgres

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"book-service/internal/book"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type bookRepo struct {
	db *pgxpool.Pool
}

func NewBookRepo(db *pgxpool.Pool) *bookRepo {
	return &bookRepo{db: db}
}

func (r *bookRepo) GetBooks(ctx context.Context, f book.BookFilter, cursor, limit int) ([]book.Book, error) {
	q := `
	with book_details as (
		select b.id, b.name, b.author_id, coalesce(avg(br.rating)::int, 0) as rating, count(br.rating), jsonb_agg_strict(to_jsonb(g)) as genre from
		(books as b left join book_genres as bg on b.id = bg.book_id)
		left join genres as g on bg.genre_id = g.id
		left join book_ratings as br on b.id = br.book_id group by b.id)

	select bd.id, bd.name, a.id, a.name, a.surname, bd.rating, bd.count, bd.genre from book_details as bd join authors as a on bd.author_id = a.id
	`

	filters := []string{}
	params := []any{}

	if f.AuthorId != 0 {
		filters = append(filters, fmt.Sprintf("a.id = $%d", len(params)+1))
		params = append(params, f.AuthorId)
	}

	filters = append(filters, fmt.Sprintf("bd.id >= $%d", len(params)+1))
	params = append(params, cursor)

	var b strings.Builder
	b.WriteString(q)
	fmt.Fprintf(&b, "where %s limit $%d", strings.Join(filters, " and "), len(params)+1)
	params = append(params, limit)

	var books []book.Book

	rows, err := r.db.Query(ctx, b.String(), params...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var b book.Book

		err := rows.Scan(&b.Id, &b.Name, &b.AuthorId, &b.AuthorName, &b.AuthorSurname, &b.Rating, &b.RatingCount, &b.Genres)
		if err != nil {
			return nil, err
		}

		books = append(books, b)
	}

	return books, nil
}

func (r *bookRepo) GetBook(ctx context.Context, id int) (book.BookDetails, error) {
	query := `
	with book_details as (
		select b.id, b.name, b.description, b.author_id, coalesce(avg(br.rating)::int, 0) as rating, count(br), jsonb_agg_strict(to_jsonb(g)) as genre
		from (books as b left join book_genres as bg on b.id = bg.book_id)
		left join genres as g on bg.genre_id = g.id
		left join book_ratings as br on b.id = br.book_id where b.id = $1 group by b.id
	)
	
	select bd.id, bd.name, bd.description, a.id as author_id, a.name, a.surname, bd.rating, bd.count, bd.genre from
	book_details as bd join authors as a on bd.author_id = a.id
	`

	var b book.BookDetails
	row := r.db.QueryRow(ctx, query, id)

	err := row.Scan(&b.Id, &b.Name, &b.Description, &b.AuthorId, &b.AuthorName, &b.AuthorSurname, &b.Rating, &b.RatingCount, &b.Genres)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return book.BookDetails{}, book.ErrNotFound
		}

		return book.BookDetails{}, err
	}

	return b, nil
}

func (r *bookRepo) GetGenres(ctx context.Context) ([]book.Genre, error) {
	query := `select g.id, g.name, count(bg) from genres as g left join book_genres as bg on g.id = bg.genre_id group by g.id`

	var genres []book.Genre
	rows, err := r.db.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var g book.Genre

		if err := rows.Scan(&g.Id, &g.Name, &g.TotalBooks); err != nil {
			return nil, err
		}

		genres = append(genres, g)
	}

	return genres, nil
}

func (r *bookRepo) AddRating(ctx context.Context, bookId, userId, rating int) error {
	query := `insert into book_ratings (book_id, user_id, rating) values ($1, $2, $3)
	on conflict (book_id, user_id) do update set rating = $3
	`

	_, err := r.db.Exec(ctx, query, bookId, userId, rating)
	if err != nil {
		if err, ok := err.(*pgconn.PgError); ok && err.Code == "23503" {
			return book.ErrNotFound
		}

		return err
	}

	return nil
}

func (r *bookRepo) DeleteRating(ctx context.Context, bookId, userId int) error {
	_, err := r.db.Exec(ctx, "delete from book_ratings where book_id = $1 and user_id = $2", bookId, userId)
	if err != nil {
		return err
	}

	return nil
}
