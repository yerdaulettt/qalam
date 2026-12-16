package book

import "errors"

var (
	ErrNotFound = errors.New("not found")
	ErrFilter   = errors.New("Incorrect filter")
	ErrRating   = errors.New("Incorrect rating")
)

type Genre struct {
	Id         int    `json:"id"`
	Name       string `json:"name"`
	TotalBooks int    `json:"total_books"`
}

type Book struct {
	Id            int     `json:"id"`
	Name          string  `json:"name"`
	AuthorId      int     `json:"author_id"`
	AuthorName    string  `json:"author_name"`
	AuthorSurname string  `json:"author_surname"`
	Rating        int     `json:"rating"`
	RatingCount   int     `json:"rating_count"`
	Genres        []Genre `json:"genres"`
}

type BookList struct {
	Books      []Book `json:"books"`
	NextCursor int    `json:"next_cursor"`
}

type BookDetails struct {
	Book
	Description string `json:"description"`
}

type Author struct {
	Id      int    `json:"id"`
	Name    string `json:"name"`
	Surname string `json:"surname"`
	About   string `json:"about"`
}

type Filter struct {
	Column    string
	Operation string
	Value     string
}
